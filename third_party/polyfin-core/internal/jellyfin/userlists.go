package jellyfin

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/userdata"
)

// within reports whether item lies under the folder parent: the series or
// season of an episode, or the library or collection a title was listed
// in.
func (h *Handler) within(ctx context.Context, user accounts.User, item library.Item, parent accounts.ID) bool {
	if item.ParentID == parent || item.SeriesID == parent || item.SeasonID == parent {
		return true
	}
	folders, err := h.Library.Ancestors(ctx, user, item.ID)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(folders, func(folder library.Item) bool { return folder.ID == parent })
}

// keepWithin keeps the items whose folder, as of, lies under parent.
func (h *Handler) keepWithin(ctx context.Context, user accounts.User, items []library.Item, parent accounts.ID, of func(library.Item) library.Item) []library.Item {
	inside := make([]bool, len(items))
	var wg sync.WaitGroup
	limit := make(chan struct{}, 8)
	for i, item := range items {
		wg.Go(func() {
			defer logPanic(h.Logger, "Placing a title in a folder ended on a panic")
			limit <- struct{}{}
			defer func() { <-limit }()
			inside[i] = h.within(ctx, user, of(item), parent)
		})
	}
	wg.Wait()
	kept := items[:0]
	for i, item := range items {
		if inside[i] {
			kept = append(kept, item)
		}
	}
	return kept
}

func itself(item library.Item) library.Item { return item }

// entryIDs lists the items of entries, each once.
func entryIDs(entries []userdata.Entry) []accounts.ID {
	ids := make([]accounts.ID, 0, len(entries))
	seen := make(map[accounts.ID]bool, len(entries))
	for _, e := range entries {
		if !seen[e.Item] {
			seen[e.Item] = true
			ids = append(ids, e.Item)
		}
	}
	return ids
}

// window returns items[start:start+limit], all of them from start when
// limit is negative.
func window[T any](items []T, start, limit int) []T {
	from := min(max(start, 0), len(items))
	if limit < 0 {
		return items[from:]
	}
	return items[from : from+min(limit, len(items)-from)]
}

// writeItems answers items as a page, whose TotalRecordCount is total.
func (h *Handler) writeItems(w http.ResponseWriter, r *http.Request, user accounts.User, items []library.Item, start, total int) {
	dtos, err := h.dtos(r, user, items, requestedFields(r), nil)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: dtos, TotalRecordCount: total, StartIndex: start})
}

// resumeKinds are the kinds Continue Watching lists: movies, home videos,
// episodes and replays. Jellyfin lists its videos of other kinds there
// too, recordings and home videos: apps show any video in Continue
// Watching.
var resumeKinds = []library.Kind{library.KindMovie, library.KindVideo, library.KindEpisode, library.KindReplay}

// resumeItems describes the items of entries Continue Watching lists, of
// kinds, in order: the titles the user hid, with the episodes of the
// series they hid or dropped on a tracking service (see
// userdata.Store.Dropped), are left out.
func (h *Handler) resumeItems(ctx context.Context, user accounts.User, entries []userdata.Entry, kinds []library.Kind) ([]library.Item, error) {
	dropped, err := h.UserData.DroppedSeries(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return h.resumeBatch(ctx, user, entryIDs(entries), kinds, dropped)
}

func (h *Handler) resumeBatch(ctx context.Context, user accounts.User, ids []accounts.ID, kinds []library.Kind, dropped map[accounts.ID]bool) ([]library.Item, error) {
	items, err := h.Library.ItemsOf(ctx, user, ids, kinds)
	if err != nil {
		return nil, err
	}
	hidden, err := h.Library.HiddenTitles(ctx, user)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(items, func(item library.Item) bool {
		return hidden.Hides(item) || !versioned(item.Kind) && item.Kind != library.KindReplay ||
			item.Kind == library.KindEpisode && dropped[item.SeriesID]
	}), nil
}

// Read enough candidates to fill the page. A run of misses doubles the
// next batch up to 128, without reading ahead on a page with no gaps.
func watchingBatch[T any](candidates []T, scanned, kept, need int) []T {
	left := candidates[scanned:]
	if need < 0 {
		return left
	}
	skipped := scanned - kept
	return left[:min(len(left), max(need-kept, min(skipped, 128)))]
}

// homeExcluded returns those of titles that only the libraries user left
// out of their home screen sections list (LatestItemsExcludes, see
// library.Service.ListedOnlyIn). Jellyfin 12.4 leaves those libraries out
// of Next Up and Continue Watching without a parent
// (TVSeriesManager.GetNextUp, ItemsController.GetResumeItems).
func (h *Handler) homeExcluded(ctx context.Context, user accounts.User, titles []accounts.ID) (map[accounts.ID]bool, error) {
	configuration, err := h.userConfiguration(ctx, user.ID)
	if err != nil || len(configuration.LatestItemsExcludes) == 0 {
		return nil, err
	}
	excluded := make([]accounts.ID, 0, len(configuration.LatestItemsExcludes))
	for _, text := range configuration.LatestItemsExcludes {
		if id, ok := parseGUID(text); ok {
			excluded = append(excluded, id)
		}
	}
	return h.Library.ListedOnlyIn(ctx, user, titles, excluded)
}

// withoutHomeExcludes leaves out of items those whose title (an episode's
// series) only the libraries user left out of their home screen sections
// list (see homeExcluded).
func (h *Handler) withoutHomeExcludes(ctx context.Context, user accounts.User, items []library.Item) ([]library.Item, error) {
	titles := make([]accounts.ID, len(items))
	for i, item := range items {
		titles[i] = cmp.Or(item.SeriesID, item.ID)
	}
	excluded, err := h.homeExcluded(ctx, user, titles)
	if err != nil || len(excluded) == 0 {
		return items, err
	}
	return slices.DeleteFunc(items, func(item library.Item) bool { return excluded[cmp.Or(item.SeriesID, item.ID)] }), nil
}

// resume lists what the user can resume: movies, episodes and replays with
// a resume point, played or not, most recently played first (see
// resumeKinds), but the titles the user hid.
func (h *Handler) resume(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	start, limit := b.paging(r, -1)
	parent, hasParent := b.guid(r, "parentId")
	excludeActive, _ := b.bool(r, "excludeActiveSessions")
	countAll := true
	if value, set := b.bool(r, "enableTotalRecordCount"); set {
		countAll = value
	}
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	// Only the kinds asked are described.
	keep := itemTypeFilter(r)
	var kinds []library.Kind
	for _, kind := range resumeKinds {
		if keep(library.Item{Kind: kind}) {
			kinds = append(kinds, kind)
		}
	}
	if len(kinds) == 0 {
		h.writeItems(w, r, user, nil, start, 0)
		return
	}
	term := strings.ToLower(strings.TrimSpace(query(r, "searchTerm")))
	if !countAll && limit == 0 {
		h.writeItems(w, r, user, nil, start, 0)
		return
	}
	episodes := slices.Contains(kinds, library.KindEpisode)
	var ids []accounts.ID
	var scoped bool
	var err error
	if hasParent && episodes {
		ids, scoped, err = h.Library.SeriesHistory(r.Context(), user.ID, parent, true)
	}
	if err == nil && !scoped {
		ids, err = h.UserData.ResumeIDs(r.Context(), user.ID, episodes)
	}
	var dropped map[accounts.ID]bool
	if err == nil && len(ids) != 0 && episodes {
		dropped, err = h.UserData.DroppedSeries(r.Context(), user.ID)
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	// Continue Watching can describe several episodes from the same
	// source, even without Next Up. Recheck it on the next request.
	r = r.WithContext(iptv.CheckOnce(r.Context()))
	var playing map[accounts.ID]bool
	if excludeActive {
		playing = h.playingItems(r, user)
	}
	// Without a total to count, stop once the page is full.
	need := -1
	if !countAll && limit >= 0 {
		from := min(max(start, 0), len(ids))
		need = from + min(limit, len(ids)-from)
	}
	var items []library.Item
	for next := 0; next < len(ids) && (need < 0 || len(items) < need); {
		batch := watchingBatch(ids, next, len(items), need)
		described, err := h.resumeBatch(r.Context(), user, batch, kinds, dropped)
		next += len(batch)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		described = slices.DeleteFunc(described, func(item library.Item) bool {
			return !keep(item) || playing[item.ID] || (term != "" && !strings.Contains(strings.ToLower(item.Name), term))
		})
		if hasParent {
			described = h.keepWithin(r.Context(), user, described, parent, itself)
		} else if described, err = h.withoutHomeExcludes(r.Context(), user, described); err != nil {
			h.internalError(w, r, err)
			return
		}
		if need >= 0 {
			described = described[:min(len(described), need-len(items))]
		}
		items = append(items, described...)
	}
	page := window(items, start, limit)
	total := len(items)
	if !countAll {
		// Jellyfin then counts what it returns.
		total = len(page)
	}
	h.writeItems(w, r, user, page, start, total)
	// The titles are queued once the answer is written (see listAhead).
	h.listAhead(r.Context(), user, page)
}

// playingItems lists what the user's devices play now.
func (h *Handler) playingItems(r *http.Request, user accounts.User) map[accounts.ID]bool {
	devices, err := h.Accounts.Devices(r.Context(), user.ID)
	if err != nil {
		return nil
	}
	playing := map[accounts.ID]bool{}
	for _, device := range devices {
		if now, ok := h.sessions.Playing(device.ID); ok {
			playing[now.Item] = true
			if owner, isVersion := h.Library.VersionOwner(now.Item); isVersion {
				playing[owner] = true
			}
		}
	}
	return playing
}

// watchedSeriesLimit bounds the series Next Up and Upcoming look at among
// those the user watched (played, or for Next Up started), the most
// recently first: each needs its description from its addon, and a
// history imported from a tracking service can hold hundreds of series.
const watchedSeriesLimit = 50

// watching is a series the user watches, and the latest date the user
// played or started one of its episodes. removed is when the user took it
// off Next Up, when that still holds but for a new episode.
type watching struct {
	series  accounts.ID
	latest  *time.Time
	removed *time.Time
}

// nextUp lists, for each series the user is watching, the episode to watch
// next: the first unplayed one after the furthest episode played, or the
// first one when the user only started episodes of it. Series come in the
// order their furthest played episode was played, then those with no
// episode played, the latest started first. With enableRewatching, a
// series the user plays again from an earlier episode also gets the next
// episode of that rewatch (see rewatchEpisode). The series the user hid,
// and those they took off Next Up (see nextupremoved.go), both entries of
// a rewatch included, are left out, unless asked for by seriesId, as their
// page does.
func (h *Handler) nextUp(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	start, limit := b.paging(r, -1)
	seriesID, oneSeries := b.guid(r, "seriesId")
	parent, hasParent := b.guid(r, "parentId")
	resumable := true
	if value, set := b.bool(r, "enableResumable"); set {
		resumable = value
	}
	// As in Jellyfin 12.4, rewatching is off unless asked for
	// (TvShowsController.GetNextUp, enableRewatching = false).
	rewatching := false
	if value, set := b.bool(r, "enableRewatching"); set {
		rewatching = value
	}
	countAll := true
	if value, set := b.bool(r, "enableTotalRecordCount"); set {
		countAll = value
	}
	var cutoff *time.Time
	if raw := strings.TrimSpace(query(r, "nextUpDateCutoff")); raw != "" {
		if parsed, ok := parseTime(raw); ok {
			cutoff = &parsed
		} else {
			b.add("nextUpDateCutoff", notValid(raw))
		}
	}
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	var series, within *accounts.ID
	if oneSeries {
		series = &seriesID
	}
	if hasParent {
		within = &parent
	}
	// The answer's items read the IPTV sources as Next Up did.
	r = r.WithContext(iptv.CheckOnce(r.Context()))
	items, err := h.nextUpItems(r.Context(), user, series, within, cutoff, resumable, rewatching)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	page := window(items, start, limit)
	total := len(items)
	if !countAll {
		total = 0
	}
	h.writeItems(w, r, user, page, start, total)
	h.listAhead(r.Context(), user, page)
}

// nextUpItems lists Next Up for user (see nextUp): of series alone when
// set, of the series within parent when set, of those played or started
// after cutoff when set, with the episodes they started when resumable,
// and with the next episode of each rewatch when rewatching.
//
// As in Jellyfin 12.4, a series is watched once one of its episodes has a
// date, played or only started (NextUpService.GetNextUpSeriesKeys), and a
// series none of whose episodes is played comes after the others, dated
// as never played (TVSeriesManager.GetNextUpBatched). A series being
// rewatched can show twice, its next unplayed episode and the next one
// of the rewatch, each dated with the play it follows. The IPTV sources
// of the series are checked once for all of them (see iptv.CheckOnce).
func (h *Handler) nextUpItems(ctx context.Context, user accounts.User, oneSeries, parent *accounts.ID, cutoff *time.Time, resumable, rewatching bool) ([]library.Item, error) {
	ctx = iptv.CheckOnce(ctx)
	var candidates []watching
	if oneSeries != nil {
		// A series asked for is considered whatever the user did with it.
		candidates = []watching{{series: *oneSeries}}
	} else {
		watched, err := h.UserData.WatchedSeries(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		candidates = make([]watching, len(watched))
		for i, w := range watched {
			candidates[i] = watching{series: w.Series, latest: &w.Latest}
		}
		hidden, err := h.Library.HiddenTitles(ctx, user)
		if err != nil {
			return nil, err
		}
		dropped, err := h.UserData.DroppedSeries(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		candidates = slices.DeleteFunc(candidates, func(c watching) bool {
			return hidden[c.series] || dropped[c.series] || cutoff != nil && c.latest.Before(*cutoff)
		})
		if parent == nil {
			// As in Jellyfin 12.4, Next Up without a parent only looks in
			// the libraries the user keeps in their home screen sections
			// (TVSeriesManager.GetNextUp).
			series := make([]accounts.ID, len(candidates))
			for i, c := range candidates {
				series[i] = c.series
			}
			excluded, err := h.homeExcluded(ctx, user, series)
			if err != nil {
				return nil, err
			}
			candidates = slices.DeleteFunc(candidates, func(c watching) bool { return excluded[c.series] })
		}
		removed, err := h.nextUpRemovals(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		for i, c := range candidates {
			if at, ok := removed[c.series]; ok && !removalLifted(at, c.latest) {
				candidates[i].removed = &at
			}
		}
		candidates = candidates[:min(len(candidates), watchedSeriesLimit)]
	}
	if parent != nil {
		within := make([]bool, len(candidates))
		var wg sync.WaitGroup
		limiter := make(chan struct{}, 6)
		for i, candidate := range candidates {
			wg.Go(func() {
				defer logPanic(h.Logger, "Placing a series in a folder ended on a panic")
				limiter <- struct{}{}
				defer func() { <-limiter }()
				series, err := h.Library.Item(ctx, user, candidate.series)
				within[i] = err == nil && h.within(ctx, user, series, *parent)
			})
		}
		wg.Wait()
		n := 0
		for i, candidate := range candidates {
			if within[i] {
				candidates[n] = candidate
				n++
			}
		}
		candidates = candidates[:n]
	}
	// The episodes of every series are listed at once, while the user's
	// data of them is read; a series they could not be recorded for is
	// left out, as are all of them when none could be. The episodes Next
	// Up shows are recorded before it answers, the others after it (see
	// library.Service.PickedEpisodes).
	series := make([]accounts.ID, len(candidates))
	for i, c := range candidates {
		series[i] = c.series
	}
	var data map[accounts.ID]userdata.Data
	var dataErr error
	read := make(chan struct{})
	go func() {
		defer close(read)
		defer recoverInto(h.Logger, &dataErr, "Reading the user's data of series ended on a panic")
		var entries []userdata.Entry
		if entries, dataErr = h.UserData.SeriesEpisodes(ctx, user.ID, series); dataErr == nil {
			data = make(map[accounts.ID]userdata.Data, len(entries))
			for _, e := range entries {
				data[e.Item] = e.Data
			}
		}
	}()
	type entry struct {
		episode library.Item
		date    *time.Time
	}
	removed := make(map[accounts.ID]*time.Time, len(candidates))
	for _, c := range candidates {
		removed[c.series] = c.removed
	}
	// The dates of the episodes picked of each series, in the order they
	// were picked: their items come in that order.
	dates := make(map[accounts.ID][]*time.Time, len(candidates))
	listed, err := h.Library.PickedEpisodes(ctx, user, series, func(series accounts.ID, episodes []library.EpisodeOutline) []int {
		<-read
		if at := removed[series]; at != nil && !releasedSince(episodes, *at) {
			return nil
		}
		var picked []int
		if episode, date, ok := nextEpisode(episodes, data, resumable); ok {
			picked, dates[series] = append(picked, episode), append(dates[series], date)
		}
		if !rewatching {
			return picked
		}
		if episode, date, ok := rewatchEpisode(episodes, data); ok {
			picked, dates[series] = append(picked, episode), append(dates[series], date)
		}
		return picked
	})
	if err != nil {
		listed = nil
	}
	<-read
	if dataErr != nil {
		return nil, dataErr
	}
	var next []entry
	for _, candidate := range candidates {
		for i, episode := range listed[candidate.series] {
			next = append(next, entry{episode: episode, date: dates[candidate.series][i]})
		}
	}
	// The latest played first; series with no episode played, without a
	// date, last, in the order they were started.
	slices.SortStableFunc(next, func(a, b entry) int {
		switch {
		case before(b.date, a.date):
			return -1
		case before(a.date, b.date):
			return 1
		}
		return 0
	})
	items := make([]library.Item, 0, len(next))
	for _, e := range next {
		items = append(items, e.episode)
	}
	return items, nil
}

// upcoming lists the episodes airing from yesterday on, UTC, of the series
// the user watches or marked favorite, soonest first, but those of the
// series they hid or dropped. Under a parent, it keeps those within it and
// also lists those of the parent's first series, followed or not, as
// Jellyfin lists every coming episode of a library: those of its first
// catalog page whose episodes are known without asking any addon. The
// others are described in the background, so that the tab answers at once
// and fills as their descriptions arrive (see library.Service.KnownSeries).
func (h *Handler) upcoming(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	start, limit := b.paging(r, -1)
	parent, hasParent := b.guid(r, "parentId")
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	// The IPTV sources of the series are checked once for all of them,
	// the answer's items included.
	ctx := iptv.CheckOnce(r.Context())
	r = r.WithContext(ctx)
	played, err := h.UserData.PlayedSeries(ctx, user.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	favorites, err := h.UserData.Favorites(ctx, user.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	hidden, err := h.Library.HiddenTitles(ctx, user)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	dropped, err := h.UserData.DroppedSeries(ctx, user.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	var candidates []accounts.ID
	// The parent's own series, which need no check that they are within it.
	owned := map[accounts.ID]bool{}
	// The hidden series, and those dropped on a tracking service, count
	// as seen, so that none is a candidate.
	seen := maps.Clone(hidden)
	if seen == nil {
		seen = map[accounts.ID]bool{}
	}
	maps.Copy(seen, dropped)
	for _, series := range played {
		if !seen[series] && len(candidates) < watchedSeriesLimit {
			seen[series] = true
			candidates = append(candidates, series)
		}
	}
	// Favorites are items of every kind. Favorite episodes, which name
	// their series, are left out; the other kinds are told apart below,
	// where only series have episodes.
	for _, e := range favorites {
		if e.Series == (accounts.ID{}) && !seen[e.Item] {
			seen[e.Item] = true
			candidates = append(candidates, e.Item)
		}
	}
	// The parent's own series come after the followed ones. They need no
	// check that they are within it, as the parent listed them. A parent
	// that is no library lists its children, such as a series' seasons,
	// which add nothing.
	if hasParent {
		page, err := h.Library.Latest(ctx, user, parent, watchedSeriesLimit)
		if err != nil && !errors.Is(err, library.ErrNotFound) {
			h.internalError(w, r, err)
			return
		}
		var others []accounts.ID
		for _, item := range page.Items {
			if item.Kind == library.KindSeries && !seen[item.ID] {
				seen[item.ID] = true
				others = append(others, item.ID)
			}
		}
		known, err := h.Library.KnownSeries(ctx, user, others)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		for _, series := range known {
			candidates = append(candidates, series)
			owned[series] = true
		}
	}
	now := time.Now().UTC()
	from := time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, time.UTC)
	// Episodes are listed first, those of every series at once: it turns
	// down a favorite that is not a series without asking its addon for
	// it. None are when they could not be recorded.
	listed, err := h.Library.SeriesEpisodes(ctx, user, candidates)
	if err != nil {
		listed = nil
	}
	found := make([][]library.Item, len(candidates))
	var wg sync.WaitGroup
	limiter := make(chan struct{}, 6)
	for i, candidate := range candidates {
		episodes, ok := listed[candidate]
		if !ok {
			continue
		}
		wg.Go(func() {
			defer logPanic(h.Logger, "Listing a series' upcoming episodes ended on a panic")
			limiter <- struct{}{}
			defer func() { <-limiter }()
			if hasParent && !owned[candidate] {
				series, err := h.Library.Item(ctx, user, candidate)
				if err != nil || !h.within(ctx, user, series, parent) {
					return
				}
			}
			found[i] = slices.DeleteFunc(episodes, func(e library.Item) bool {
				return e.PremiereDate == nil || e.PremiereDate.Before(from)
			})
		})
	}
	wg.Wait()
	items := slices.Concat(found...)
	slices.SortStableFunc(items, func(a, b library.Item) int {
		return cmp.Or(a.PremiereDate.Compare(*b.PremiereDate),
			cmp.Compare(strings.ToLower(a.SeriesName), strings.ToLower(b.SeriesName)),
			cmp.Compare(a.ShownPlace().Season, b.ShownPlace().Season),
			cmp.Compare(a.ShownPlace().Episode, b.ShownPlace().Episode))
	})
	page := window(items, start, limit)
	// Jellyfin counts the episodes of the page, not all of them.
	h.writeItems(w, r, user, page, start, len(page))
}

// nextEpisode picks the episode to watch next among a series' episodes, in
// order: the first released, unplayed episode after the furthest one
// played, or the first episode when none was played. Specials are left
// out. A next episode already started is only offered when resumable is
// set. It returns the episode's place among episodes; date is when the
// furthest played episode was played, nil when none was.
func nextEpisode(episodes []library.EpisodeOutline, data map[accounts.ID]userdata.Data, resumable bool) (int, *time.Time, bool) {
	regular := regularEpisodes(episodes)
	furthest := -1
	for i, place := range regular {
		if data[episodes[place].ID].Played {
			furthest = i
		}
	}
	var date *time.Time
	if furthest >= 0 {
		date = data[episodes[regular[furthest]].ID].LastPlayed
	}
	for _, place := range regular[furthest+1:] {
		if !episodes[place].Available {
			break
		}
		d := data[episodes[place].ID]
		if d.Played {
			continue
		}
		if d.Position > 0 && !resumable {
			return 0, nil, false
		}
		return place, date, true
	}
	return 0, nil, false
}

// rewatchEpisode picks the next episode of a rewatch among a series'
// episodes, in order, as Jellyfin 12.4 does with rewatching on: the first
// released, played episode after the played one the user played last
// (NextUpService.GetNextUpEpisodesBatch, lastWatchedByDateInfo and
// seriesNextPlayedIdMap). Specials are left out. When that episode has a
// resume point, there is none: Jellyfin asks for it without resumable
// episodes (TVSeriesManager.DetermineNextEpisodeForRewatching). It
// returns the episode's place among episodes; date is when the episode
// played last was played.
func rewatchEpisode(episodes []library.EpisodeOutline, data map[accounts.ID]userdata.Data) (int, *time.Time, bool) {
	regular := regularEpisodes(episodes)
	last := -1
	var date *time.Time
	for i, place := range regular {
		d := data[episodes[place].ID]
		if d.Played && d.LastPlayed != nil && (date == nil || d.LastPlayed.After(*date)) {
			last, date = i, d.LastPlayed
		}
	}
	if last < 0 {
		return 0, nil, false
	}
	for _, place := range regular[last+1:] {
		d := data[episodes[place].ID]
		if !episodes[place].Available || !d.Played {
			continue
		}
		if d.Position > 0 {
			return 0, nil, false
		}
		return place, date, true
	}
	return 0, nil, false
}

// regularEpisodes are the places of a series' episodes, in order, but
// those of the specials, which Next Up leaves out: those its order shows
// in season 0.
func regularEpisodes(episodes []library.EpisodeOutline) []int {
	regular := make([]int, 0, len(episodes))
	for place, episode := range episodes {
		if episode.Place.Season != 0 {
			regular = append(regular, place)
		}
	}
	return regular
}

// before reports whether date a comes strictly before date b, a missing
// date coming before any other.
func before(a, b *time.Time) bool {
	switch {
	case a == nil:
		return b != nil
	case b == nil:
		return false
	}
	return a.Before(*b)
}

// stateFilter narrows a listing to what the user did with its items.
type stateFilter struct {
	favorite, notFavorite, played, unplayed, resumable, likes, dislikes, favoriteOrLikes bool
}

// stateFilterOf reads the user-state conditions of a listing, from Filters
// (repeated or comma-separated) and from isFavorite and isPlayed.
func stateFilterOf(r *http.Request) (stateFilter, bool) {
	var f stateFilter
	for _, raw := range listQuery(r, "filters") {
		switch strings.ToLower(raw) {
		case "isfavorite":
			f.favorite = true
		case "isplayed":
			f.played = true
		case "isunplayed":
			f.unplayed = true
		case "isresumable":
			f.resumable = true
		case "likes":
			f.likes = true
		case "dislikes":
			f.dislikes = true
		case "isfavoriteorlikes":
			f.favoriteOrLikes = true
		}
	}
	if value, set := boolQuery(r, "isFavorite"); set {
		f.favorite, f.notFavorite = f.favorite || value, f.notFavorite || !value
	}
	if value, set := boolQuery(r, "isPlayed"); set {
		f.played, f.unplayed = f.played || value, f.unplayed || !value
	}
	return f, f != stateFilter{}
}

// keeps reports whether the user's state lets the filter keep item: all
// conditions must hold.
func (f stateFilter) keeps(item library.Item, state userState) bool {
	return f.keepsData(state.of(item), state.resumable(item))
}

// keepsData reports whether what the user did with an item, data, and
// whether they can resume it let the filter keep the item.
func (f stateFilter) keepsData(data UserItemData, resumable bool) bool {
	likes := data.Likes != nil && *data.Likes
	return (!f.favorite || data.IsFavorite) && (!f.notFavorite || !data.IsFavorite) &&
		(!f.played || data.Played) && (!f.unplayed || !data.Played) &&
		(!f.resumable || resumable) && (!f.likes || likes) && (!f.dislikes || !likes) &&
		(!f.favoriteOrLikes || data.IsFavorite || likes)
}

// stateCandidates lists, from the user's data, the items that may pass the
// filter: those the user marked, with the series and seasons of marked
// episodes, but the titles the user hid. ok is false when the filter only
// excludes items, which the user's data cannot list.
func (h *Handler) stateCandidates(ctx context.Context, user accounts.User, f stateFilter) ([]library.Item, bool, error) {
	var entries []userdata.Entry
	var err error
	switch {
	case f.favorite || f.favoriteOrLikes || f.likes:
		var favorites, liked []userdata.Entry
		if favorites, err = h.UserData.Favorites(ctx, user.ID); err == nil && (f.likes || f.favoriteOrLikes) {
			liked, err = h.UserData.Liked(ctx, user.ID)
		}
		entries = append(favorites, liked...)
	case f.resumable:
		entries, err = h.UserData.Resumable(ctx, user.ID)
	case f.played:
		entries, err = h.UserData.Played(ctx, user.ID)
	default:
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	ids := entryIDs(entries)
	if f.played || f.resumable {
		// Series and seasons are played, or resumable, through their
		// episodes.
		seen := map[accounts.ID]bool{}
		for _, id := range ids {
			seen[id] = true
		}
		for _, e := range entries {
			for _, parent := range []accounts.ID{e.Season, e.Series} {
				if parent != (accounts.ID{}) && !seen[parent] {
					seen[parent] = true
					ids = append(ids, parent)
				}
			}
		}
	}
	items, err := h.Library.Items(ctx, user, ids)
	if err != nil {
		return nil, true, err
	}
	hidden, err := h.Library.HiddenTitles(ctx, user)
	return hidden.Without(items), true, err
}

// episodeHistory narrows an episode-only listing before loading item
// descriptions. Other filters still use the ordinary state candidates.
func (h *Handler) episodeHistory(r *http.Request, user accounts.User, f stateFilter, parent accounts.ID) ([]library.Item, bool, error) {
	keep := itemTypeFilter(r)
	if !keep(library.Item{Kind: library.KindEpisode}) {
		return nil, false, nil
	}
	for kind := range itemTypes {
		if kind != library.KindEpisode && keep(library.Item{Kind: kind}) {
			return nil, false, nil
		}
	}
	ctx := r.Context()
	ids, listed, err := h.Library.SeriesHistory(ctx, user.ID, parent, f.resumable)
	if err != nil || !listed {
		return nil, listed, err
	}
	items, err := h.Library.ItemsOf(ctx, user, ids, []library.Kind{library.KindEpisode})
	if err != nil {
		return nil, true, err
	}
	hidden, err := h.Library.HiddenTitles(ctx, user)
	return hidden.Without(items), true, err
}

// stateListing answers a listing narrowed to what the user did.
func (h *Handler) stateListing(w http.ResponseWriter, r *http.Request, user accounts.User, f stateFilter, parent accounts.ID, hasParent bool, start, limit int) {
	var items []library.Item
	var listed bool
	var err error
	if hasParent && (f.played || f.resumable) && !f.favorite && !f.favoriteOrLikes && !f.likes {
		items, listed, err = h.episodeHistory(r, user, f, parent)
	}
	if err == nil && !listed {
		items, listed, err = h.stateCandidates(r.Context(), user, f)
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	if !listed {
		h.excludingListing(w, r, user, f, parent, hasParent, start, limit)
		return
	}
	h.writeUserListing(w, r, user, items, f.keeps, parent, hasParent, start, limit)
}

// writeUserListing answers a listing of items, listed from the user's
// data, as stateListing does: those of the request's types and letters,
// ratings and parent, that keeps keeps given the user's state, sorted as
// asked and paged; TotalRecordCount counts them all.
func (h *Handler) writeUserListing(w http.ResponseWriter, r *http.Request, user accounts.User, items []library.Item,
	keeps func(library.Item, userState) bool, parent accounts.ID, hasParent bool, start, limit int) {
	keep, inRange := itemTypeFilter(r), letterRange(r)
	items = slices.DeleteFunc(items, func(item library.Item) bool { return !keep(item) || !inRange(sortName(item)) })
	items, err := h.Library.RatingFiltered(r.Context(), user, items)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	state, err := h.userState(r.Context(), user, items)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	items = slices.DeleteFunc(items, func(item library.Item) bool { return !keeps(item, state) })
	if hasParent {
		items = h.keepWithin(r.Context(), user, items, parent, itself)
	}
	items = h.sortListed(r, user, items, state)
	page := window(items, start, limit)
	writeJSON(w, http.StatusOK, QueryResult{Items: h.listDtos(r, user, page, requestedFields(r), state), TotalRecordCount: len(items), StartIndex: start})
}

// scanLimit bounds how many of a folder's children a listing that excludes
// items reads to fill a page.
const scanLimit = 2000

// excludingListing lists the children of a folder the filter keeps, for
// filters that exclude items (unplayed, not favorite, not liked). The
// catalog is read from its start, from cache, so that each page starts
// where the previous one ended. It reads what the listing of the folder
// would, narrowed as the request asks (see listingContext): a recursive
// listing of a collection library's titles reads those of its collections.
// Without a folder, it lists what parentlessListing can, and none else.
func (h *Handler) excludingListing(w http.ResponseWriter, r *http.Request, user accounts.User, f stateFilter, parent accounts.ID, hasParent bool, start, limit int) {
	if !hasParent {
		if !h.parentlessListing(w, r, user, f, start, limit) {
			writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, StartIndex: start})
		}
		return
	}
	genre, ok := h.genreFilter(r, user, parent)
	if !ok {
		writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, StartIndex: start})
		return
	}
	keep := itemTypeFilter(r)
	ctx := listingContext(r, keep)
	var kept []library.Item
	var states []userState
	total, excluded, offset := 0, 0, 0
	for offset < scanLimit && len(kept) < max(start, 0)+limit {
		page, err := h.Library.Children(ctx, user, parent, offset, defaultPageSize, genre)
		if err != nil {
			h.browseError(w, r, err)
			return
		}
		state, err := h.userState(ctx, user, page.Items)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		total = page.Total
		for _, item := range page.Items {
			if !f.keeps(item, state) {
				excluded++
			} else if keep(item) {
				kept = append(kept, item)
				states = append(states, state)
			}
		}
		offset += len(page.Items)
		if !page.More || len(page.Items) == 0 {
			break
		}
	}
	from := min(max(start, 0), len(kept))
	to := min(from+limit, len(kept))
	page := kept[from:to]
	fields := requestedFields(r)
	if fields.has("DateCreated") {
		page = h.withFirstSeen(r.Context(), user, page)
	}
	dtos := make([]BaseItemDto, 0, len(page))
	for i, item := range page {
		dtos = append(dtos, h.listDto(r, user, item, fields, states[from+i]))
	}
	h.addListedExtras(r.Context(), user, page, dtos, fields)
	writeJSON(w, http.StatusOK, QueryResult{Items: dtos, TotalRecordCount: max(total-excluded, len(kept)), StartIndex: start})
}

// sortItems orders items by the request's sortBy and sortOrder, by name
// when none is given, and by name among equals.
func sortItems(r *http.Request, items []library.Item, state userState) {
	order := sortedOrder(r, items, state)
	sorted := make([]library.Item, len(items))
	for i, k := range order {
		sorted[i] = items[k]
	}
	copy(items, sorted)
}

// sortedOrder returns the indexes of items in the order sortItems puts
// them in: Random shuffles them.
func sortedOrder(r *http.Request, items []library.Item, state userState) []int {
	keys := listQuery(r, "sortBy")
	if len(keys) == 0 {
		keys = []string{"SortName"}
	}
	orders := listQuery(r, "sortOrder")
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(x, y int) int {
		a, b := items[x], items[y]
		return cmp.Or(compareKeys(keys, orders, a, b, state), compareBy("SortName", a, b, state))
	})
	if slices.ContainsFunc(keys, func(key string) bool { return strings.EqualFold(key, "Random") }) {
		rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	}
	return order
}

// compareKeys orders a and b by the sort keys, in turn, each ascending
// unless its sort order says Descending (see descendingAt).
func compareKeys(keys, orders []string, a, b library.Item, state userState) int {
	for i, key := range keys {
		result := compareBy(key, a, b, state)
		if descendingAt(orders, i) {
			result = -result
		}
		if result != 0 {
			return result
		}
	}
	return 0
}

// descendingAt reports whether the sortOrder values orders sort the i-th
// sortBy key descending: each key takes its own, and a single value
// applies to every key.
func descendingAt(orders []string, i int) bool {
	if i < len(orders) {
		return strings.EqualFold(orders[i], "Descending")
	}
	return len(orders) == 1 && strings.EqualFold(orders[0], "Descending")
}

func compareBy(key string, a, b library.Item, state userState) int {
	da, db := state.data[a.ID], state.data[b.ID]
	switch strings.ToLower(key) {
	case "sortname":
		return compareSortNames(a, b)
	case "name", "seriessortname":
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	case "indexnumber":
		_, numberA := listedNumbers(a)
		_, numberB := listedNumbers(b)
		return cmp.Compare(numberA, numberB)
	case "parentindexnumber":
		seasonA, _ := listedNumbers(a)
		seasonB, _ := listedNumbers(b)
		return cmp.Compare(seasonA, seasonB)
	case "dateplayed", "seriesdateplayed":
		switch {
		case before(da.LastPlayed, db.LastPlayed):
			return -1
		case before(db.LastPlayed, da.LastPlayed):
			return 1
		}
	case "playcount":
		return cmp.Compare(da.PlayCount, db.PlayCount)
	case "isplayed":
		return compareBool(state.of(a).Played, state.of(b).Played)
	case "isunplayed":
		return compareBool(!state.of(a).Played, !state.of(b).Played)
	case "isfavoriteorliked":
		likes := func(d userdata.Data) bool { l := d.Likes(); return l != nil && *l }
		return compareBool(da.Favorite || likes(da), db.Favorite || likes(db))
	case "premieredate", "productionyear":
		switch {
		case before(a.PremiereDate, b.PremiereDate):
			return -1
		case before(b.PremiereDate, a.PremiereDate):
			return 1
		}
	case "datecreated":
		// The date a title tells as added (see dateAdded): a catalog
		// title's first-seen day, then its release (see library.AddedOn),
		// an IPTV source's or local folder's own date, a title to come
		// none. A listing dates its titles before (see sortListed).
		return compareDates(dateAdded(&a), dateAdded(&b))
	case "communityrating":
		return cmp.Compare(a.CommunityRating, b.CommunityRating)
	case "criticrating":
		// A title without one comes before any, as one without a
		// community rating does.
		return cmp.Compare(criticRating(a), criticRating(b))
	case "runtime":
		return cmp.Compare(a.Runtime, b.Runtime)
	}
	return 0
}

// listedNumbers returns the ParentIndexNumber and IndexNumber an item is
// listed with: an episode's season and number where its series' order
// shows it (see library.Item.ShownPlace), a season's number as its
// IndexNumber.
func listedNumbers(item library.Item) (season, number int) {
	if item.Kind == library.KindEpisode {
		place := item.ShownPlace()
		return place.Season, place.Episode
	}
	return item.ParentIndexNumber, item.IndexNumber
}

// compareSortNames orders a and b by their sort names (see sortName).
// Two episodes without a sort name set compare their numbers, then their
// names, as their sort names would, without making them.
func compareSortNames(a, b library.Item) int {
	if a.Kind == library.KindEpisode && b.Kind == library.KindEpisode && a.SortName == "" && b.SortName == "" {
		seasonA, numberA := listedNumbers(a)
		seasonB, numberB := listedNumbers(b)
		if c := cmp.Or(cmp.Compare(seasonA, seasonB), cmp.Compare(numberA, numberB)); c != 0 {
			return c
		}
		return strings.Compare(strings.ToLower(strings.TrimSpace(a.Name)), strings.ToLower(strings.TrimSpace(b.Name)))
	}
	return strings.Compare(sortName(a), sortName(b))
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

// criticRating is an item's critic rating, -1 when it has none.
func criticRating(item library.Item) float64 {
	if item.CriticRating == nil {
		return -1
	}
	return *item.CriticRating
}
