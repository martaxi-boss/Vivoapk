package jellyfin

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
)

// prepareAsked answers POST /Polyfin/Items/{itemId}/Prepare: an app asks
// for what opening a title's details prepares (see prepareTitle), without
// opening them, as an app that shows the title elsewhere and plays
// nothing itself does. A movie or an episode is prepared as itself, a
// series or a season as the episode its Play starts with (see
// episodeToPrepare). With DeviceId, the Jellyfin identifier of one of the
// user's devices, as /Sessions gives it, the play is also started early
// for that device, as if it had opened the title (see startEarly):
// without, nothing starts for a device.
//
// The preparation is queued as one (see preparations.add), listing the
// versions included (see prepareListedTitle), so its bounds hold: asked
// again while it waits or runs, nothing more is queued, but the device
// named last is the one whose play starts early. It answers 202
// once queued, or 204 with nothing to do: playback prepared ahead off, a
// series without an episode to play, a title whose first version is
// analyzed already, as its version lists kept tell without asking any
// addon, or a title prepared for the user lately; the play the device
// named still starts early for a title analyzed. It answers 404 for an
// item the user does not reach, 400 for one Polyfin does not prepare, and
// 403 for a device that is not the user's.
func (h *Handler) prepareAsked(w http.ResponseWriter, r *http.Request) {
	user, item, ok := h.userDataItem(w, r, bindErrors{})
	if !ok {
		return
	}
	if user.ID == (accounts.ID{}) {
		// A request made with an API key names no user.
		notFoundProblem(w)
		return
	}
	if !versioned(item.Kind) && item.Kind != library.KindRecording && item.Kind != library.KindSeries && item.Kind != library.KindSeason {
		badRequestProblem(w)
		return
	}
	var from *http.Request
	if name := query(r, "DeviceId"); name != "" {
		devices, err := h.Accounts.Devices(r.Context(), user.ID)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		i := slices.IndexFunc(devices, func(d accounts.Device) bool { return d.DeviceID == name })
		if i < 0 {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		from = h.asDevice(r, user, devices[i])
	}
	if user.ProviderIssuer==accounts.MegaOTTIssuer || !h.Accounts.Settings().PrepareAhead {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// The identifier asked by: a version's names the version a play of
	// it would read first (see openedIndex).
	opened, _ := parseGUID(r.PathValue("itemId"))
	if item.Kind == library.KindSeries || item.Kind == library.KindSeason {
		episode, found, err := h.episodeToPrepare(r.Context(), user, item)
		if err != nil {
			h.browseError(w, r, err)
			return
		}
		if !found {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		item, opened = episode, episode.ID
	}
	// The request the versions are listed and ordered for: the device's
	// when named, whose app order applies (see appOrder).
	base := from
	if base == nil {
		base = earlyFrom(r)
	} else {
		h.leaveEarly(from, item.ID)
	}
	if version, ok := h.readyVersion(base.Context(), user, item, opened); ok {
		if from != nil {
			go h.startEarly(from, user, item, version, opened)
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if h.preparations.preparedLately(user.ID, item.ID) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	key := preparationKey{user: user.ID, title: item.ID}
	h.preparations.addAsked(key, from, func(ctx context.Context) bool {
		return h.prepareListedTitle(ctx, base, key, user, item, opened)
	})
	w.WriteHeader(http.StatusAccepted)
}

// connectionUnknownKey marks the request asDevice makes for a device
// whose own connection is not known (see connectionUnknown).
type connectionUnknownKey struct{}

// connectionUnknown reports whether the caller of ctx is a device named
// by another app whose own connection Polyfin does not know since it
// started: it told none since (see devicePlay.via).
func connectionUnknown(ctx context.Context) bool {
	unknown, _ := ctx.Value(connectionUnknownKey{}).(bool)
	return unknown
}

// asDevice is a copy of r, as prepareTitle takes it (see earlyFrom), as if
// device, of user, had made it, so that the play started early for it is
// decided as for its own PlaybackInfo: its caller, under the app it
// signed in as; the Authorization header it sends, without a token; and,
// from its last PlaybackInfo, its scheme and User-Agent, which tell
// whether it is relayed a source (see mustRelay), else a mark that they
// are unknown (see connectionUnknown).
func (h *Handler) asDevice(r *http.Request, user accounts.User, device accounts.Device) *http.Request {
	from := earlyFrom(r)
	ctx := context.WithValue(from.Context(), callerKey{}, caller{User: user, Device: device, Client: device.Client})
	for _, name := range []string{"Authorization", "X-Emby-Authorization", "X-Emby-Token", "X-MediaBrowser-Token", "User-Agent", "X-Forwarded-Proto"} {
		from.Header.Del(name)
	}
	from.Header.Set("Authorization", `MediaBrowser Client="`+url.QueryEscape(device.Client)+`", Device="`+url.QueryEscape(device.DeviceName)+
		`", DeviceId="`+url.QueryEscape(device.DeviceID)+`", Version="`+url.QueryEscape(device.ClientVersion)+`"`)
	play, _ := h.devicePlayOf(ctx, device.ID)
	if play.via.scheme == "" {
		return from.WithContext(context.WithValue(ctx, connectionUnknownKey{}, true))
	}
	from.TLS = nil
	from.Header.Set("X-Forwarded-Proto", play.via.scheme)
	if play.via.agent != "" {
		from.Header.Set("User-Agent", play.via.agent)
	}
	return from.WithContext(ctx)
}

// episodeToPrepare is the episode a series or a season item is prepared
// as: the series' Next Up episode, which a season takes when it is one of
// its own, else the first a playlist would take of it, aired (see
// library.Service.PlaylistEpisodes); false when there is none. It is
// read through Library.Item, as details are, for parental control.
func (h *Handler) episodeToPrepare(ctx context.Context, user accounts.User, item library.Item) (library.Item, bool, error) {
	series := item.ID
	var season *accounts.ID
	if item.Kind == library.KindSeason {
		series, season = item.SeriesID, &item.ID
	}
	next, err := h.nextUpItems(ctx, user, &series, nil, nil, true, false)
	if err != nil {
		return library.Item{}, false, err
	}
	var episode library.Item
	if len(next) > 0 && season == nil {
		episode = next[0]
	} else {
		episodes, err := h.Library.PlaylistEpisodes(ctx, user, series, season)
		if err != nil {
			return library.Item{}, false, err
		}
		switch {
		case len(next) > 0 && slices.ContainsFunc(episodes, func(e library.Item) bool { return e.ID == next[0].ID }):
			episode = next[0]
		case len(episodes) > 0:
			episode = episodes[0]
		default:
			return library.Item{}, false, nil
		}
	}
	episode, err = h.Library.Item(ctx, user, episode.ID)
	if errors.Is(err, library.ErrNotFound) {
		return library.Item{}, false, nil
	}
	return episode, err == nil, err
}

// readyVersion is the version a play of item opened as opened reads
// first, from the version lists kept (see cachedPlayable), which asks no
// addon; true when it is analyzed already.
func (h *Handler) readyVersion(ctx context.Context, user accounts.User, item library.Item, opened accounts.ID) (library.Version, bool) {
	p := h.cachedPlayable(ctx, user, item)
	if len(p.versions) == 0 {
		return library.Version{}, false
	}
	version := p.versions[openedIndex(opened, p.versions)]
	_, analyzed := h.Playback.Analyzed(ctx, version.ID)
	return version, analyzed
}

// prepareListedTitle is the work of preparation key, which an app asked
// for (see prepareAsked): it lists item's versions for user as a play
// would, for the caller of base, then analyzes them in turn as opening
// the title does (see prepareTitle), and once one is, starts the first's
// play early for the device asked last, if any (see addAsked). It reports
// whether one is analyzed.
func (h *Handler) prepareListedTitle(ctx context.Context, base *http.Request, key preparationKey, user accounts.User, item library.Item,
	opened accounts.ID,
) bool {
	ctx = context.WithValue(ctx, callerKey{}, callerFrom(base.Context()))
	p, err := h.playable(ctx, user, item)
	if err != nil {
		h.Logger.Debug("The versions of a title an app asked to prepare could not be listed", "error", err)
		return false
	}
	if len(p.versions) == 0 {
		return false
	}
	versions := h.preparable(preparedOrder(h.Accounts.Settings(), p.versions, opened))
	if len(versions) == 0 {
		return false
	}
	_, analyzed := h.Playback.Analyzed(ctx, versions[0].ID)
	if !analyzed {
		analyzed = h.analyzeInTurn(ctx, versions)
	}
	// A device named from now on finds the version analyzed, and
	// prepareAsked starts its play itself (see readyVersion).
	if from := h.preparations.takeAsked(key); analyzed && from != nil {
		go h.startEarly(from, user, item, versions[0], opened)
	}
	return analyzed
}

// preparedLately reports whether title's versions were prepared for user
// within preparedFor (see add).
func (p *preparations) preparedLately(user, title accounts.ID) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	for key := range p.prepared {
		if key.user == user && key.title == title && !key.next && p.recentlyPrepared(key, now) {
			return true
		}
	}
	return false
}
