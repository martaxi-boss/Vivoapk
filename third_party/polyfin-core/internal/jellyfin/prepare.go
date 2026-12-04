package jellyfin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/thumbnails"
)

// With playback prepared ahead in the settings, Polyfin does before a play
// what its first play would wait for: it reads the version a title plays
// first as soon as the title's details open, again when an addon answering
// later changes which version comes first, the first version of the first
// titles of Continue Watching and Next Up (see listAhead), and readies the
// next episode near the end of the one playing. It reads what an analysis
// and the keyframe index need, nothing ahead (see source.askedUntil); the
// next versions only when the first fails or stays silent (see
// analyzeInTurn). The bytes of a first segment are read ahead for the
// version a PlaybackInfo chose, and, within a small budget for each user,
// for the titles of Continue Watching and Next Up and the next episode
// (see warmAhead). The title whose details a device opened last has its
// play started early, once its version is analyzed (see startEarly).

const (
	// maxNextEpisodeLead is how long before an episode ends the next one is
	// prepared with version lists kept ten minutes, their default life (see
	// nextEpisodeLead).
	maxNextEpisodeLead = 9 * time.Minute
	// maxPreparing and maxQueued bound the load preparations put on
	// sources, some of which limit their rate: the preparations running at
	// once over the server, and those waiting for a place, the newest
	// first. Beyond maxQueued the oldest waiting is dropped: the title the
	// user opened last is the one they are about to play.
	maxPreparing = 2
	maxQueued    = 4
	// preparedFor is how long a preparation done for a user is not done
	// again.
	preparedFor = 10 * time.Minute
	// preparationTimeout bounds a preparation: listing a title's versions
	// and subtitles, then analyzing some, which ffprobe's timeout bounds
	// too.
	preparationTimeout = 2 * time.Minute
	// preparedVersions is how many of a title's versions opening it may
	// prepare, in turn: the first a play may analyze.
	preparedVersions = 3
	// silentFor is how long the analysis of a version may go before the
	// next one is analyzed too, as when its host does not answer: as long
	// as a play waits for the versions before the one it could play (see
	// versionPatience).
	silentFor = 3 * time.Second
	// aheadBytes is how many bytes of first segments the titles of a
	// user's Continue Watching and Next Up may read ahead within
	// aheadPeriod: a few 1080p segments, which a title opened and played
	// does not count against.
	aheadBytes  = 32 << 20
	aheadPeriod = time.Hour
)

// preparationKey names what a preparation prepares for a user: a title
// whose first version is version, or with next the episode after a title.
type preparationKey struct {
	user, title accounts.ID
	next        bool
	version     accounts.ID
}

// preparation is a preparation waiting for a place: work reports whether
// it prepared what it had to.
type preparation struct {
	key  preparationKey
	work func(ctx context.Context) bool
}

// preparations runs preparations, maxPreparing at a time, the newest
// first. A preparation done is not done again for preparedFor; one that
// failed may be, by a later trigger. It keeps what each user's first
// segments read ahead spent of aheadBytes (see spend).
type preparations struct {
	now    func() time.Time
	logger *slog.Logger
	// after is time.After, which tests replace to tell when a version's
	// analysis stays silent (see analyzeInTurn).
	after func(time.Duration) <-chan time.Time

	mu      sync.Mutex
	workers int
	// queue holds the preparations waiting, the newest first; running
	// those under way, and prepared when each one done was last done.
	queue    []preparation
	running  map[preparationKey]bool
	prepared map[preparationKey]time.Time
	// spent is what each user's first segments read ahead spent, since
	// when.
	spent map[accounts.ID]spentBytes
	// early are the plays started early, one per user and device (see
	// startEarly).
	early map[earlyOwner]*earlyPlay
	// asked is, for a preparation waiting or running, the request of the
	// device an app asked last to start its play early for once it ends
	// (see addAsked).
	asked map[preparationKey]*http.Request
}

// spentBytes is what a user's first segments read ahead spent since a
// time.
type spentBytes struct {
	since time.Time
	bytes int64
}

func newPreparations(logger *slog.Logger) *preparations {
	return &preparations{now: time.Now, logger: logger, after: time.After, running: map[preparationKey]bool{},
		prepared: map[preparationKey]time.Time{}, spent: map[accounts.ID]spentBytes{}, early: map[earlyOwner]*earlyPlay{},
		asked: map[preparationKey]*http.Request{}}
}

// spend reports whether a user's first segments read ahead may read n
// bytes more, aheadBytes at most within aheadPeriod, and counts them if
// so.
func (p *preparations) spend(user accounts.ID, n int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	spent := p.spent[user]
	if now.Sub(spent.since) >= aheadPeriod {
		spent = spentBytes{since: now}
	}
	if spent.bytes+n > aheadBytes {
		return false
	}
	spent.bytes += n
	p.spent[user] = spent
	return true
}

// add queues a preparation of key, first, unless it was done recently or
// is under way. The same preparation waiting already moves to the front.
func (p *preparations) add(key preparationKey, work func(ctx context.Context) bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.addLocked(key, work)
}

// addAsked is add, which also keeps from, when set, as the request of the
// device whose play the preparation of key starts early once it ends, in
// place of the one asked before, whether it was queued now or waits or
// runs already: the work takes it (see takeAsked). It is forgotten once
// the preparation ends or is dropped.
func (p *preparations) addAsked(key preparationKey, from *http.Request, work func(ctx context.Context) bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.recentlyPrepared(key, p.now()) {
		return
	}
	if from != nil {
		p.asked[key] = from
	}
	p.addLocked(key, work)
}

// takeAsked returns, and forgets, the request of the device asked last
// for the preparation of key (see addAsked); nil when there is none.
func (p *preparations) takeAsked(key preparationKey) *http.Request {
	p.mu.Lock()
	defer p.mu.Unlock()
	from := p.asked[key]
	delete(p.asked, key)
	return from
}

// addLocked is add, for a caller that holds p.mu.
func (p *preparations) addLocked(key preparationKey, work func(ctx context.Context) bool) {
	if p.recentlyPrepared(key, p.now()) || p.running[key] {
		return
	}
	p.queue = slices.Insert(slices.DeleteFunc(p.queue, func(q preparation) bool { return q.key == key }), 0, preparation{key: key, work: work})
	if len(p.queue) > maxQueued {
		if p.logger != nil {
			p.logger.Debug("A preparation waiting was dropped for a newer one", "dropped", len(p.queue)-maxQueued)
		}
		for _, dropped := range p.queue[maxQueued:] {
			delete(p.asked, dropped.key)
		}
		clear(p.queue[maxQueued:])
		p.queue = p.queue[:maxQueued]
	}
	if p.workers < maxPreparing {
		p.workers++
		go p.work()
	}
}

// work runs the preparations waiting, the newest first, until none is.
// Each runs detached from the request that triggered it, as background
// work, whose requests to addons are paced (see library.Background).
func (p *preparations) work() {
	for {
		p.mu.Lock()
		if len(p.queue) == 0 {
			p.workers--
			p.queue = nil
			p.mu.Unlock()
			return
		}
		next := p.queue[0]
		p.queue[0] = preparation{}
		p.queue = p.queue[1:]
		p.running[next.key] = true
		p.mu.Unlock()
		ctx, cancel := context.WithTimeout(library.Background(stremio.WithOrigin(context.Background(), stremio.OriginPreload)), preparationTimeout)
		done := p.run(ctx, next)
		cancel()
		p.mu.Lock()
		delete(p.running, next.key)
		delete(p.asked, next.key)
		if done {
			now := p.now()
			p.prepared[next.key] = now
			p.forget(now)
		}
		p.mu.Unlock()
	}
}

// run runs a preparation, whose panic, of what reads a version, fails it
// (see logPanic): the worker goes on with the next.
func (p *preparations) run(ctx context.Context, next preparation) (done bool) {
	defer logPanic(p.logger, "A preparation ended on a panic")
	return next.work(ctx)
}

// logPanic, deferred at the top of a goroutine no request's handler stands
// above, logs a panic of it (see logRecovered), and lets the goroutine
// end: the server goes on.
func logPanic(logger *slog.Logger, msg string, args ...any) {
	if cause := recover(); cause != nil {
		logRecovered(logger, msg, cause, args...)
	}
}

// logRecovered logs a panic recovered, cause, as msg with args and its
// stack, when logger is set.
func logRecovered(logger *slog.Logger, msg string, cause any, args ...any) {
	if logger != nil {
		logger.Error(msg, append(args, "panic", fmt.Sprint(cause), "stack", string(debug.Stack()))...)
	}
}

// errWorkPanicked reports a request's work, run in a goroutine of its
// own, that ended on a panic.
var errWorkPanicked = errors.New("the work ended on a panic")

// recoverInto, deferred at the top of a goroutine of a request's work
// whose waiter takes its error, logs a panic of it as msg with args and
// its stack, and has err report it (errWorkPanicked): the waiter fails as
// on a read that failed, and the server goes on.
func recoverInto(logger *slog.Logger, err *error, msg string, args ...any) {
	if cause := recover(); cause != nil {
		logRecovered(logger, msg, cause, args...)
		*err = fmt.Errorf("%w: %v", errWorkPanicked, cause)
	}
}

// idle reports whether no preparation runs or waits.
func (p *preparations) idle() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.workers == 0
}

// claim records that a running preparation also prepares key, unless key
// was prepared recently.
func (p *preparations) claim(key preparationKey) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if p.recentlyPrepared(key, now) {
		return false
	}
	p.prepared[key] = now
	return true
}

func (p *preparations) recentlyPrepared(key preparationKey, now time.Time) bool {
	at, ok := p.prepared[key]
	return ok && now.Sub(at) < preparedFor
}

// forget drops what no longer bounds anything once there is much of it.
func (p *preparations) forget(now time.Time) {
	if len(p.prepared) < 1000 {
		return
	}
	for key, at := range p.prepared {
		if now.Sub(at) >= preparedFor {
			delete(p.prepared, key)
		}
	}
}

// prepare queues work, a preparation of key, which runs in the background.
func (h *Handler) prepare(key preparationKey, work func(ctx context.Context) bool) {
	h.preparations.add(key, work)
}

// prepareOpened analyzes, in the background, the version a play of a
// title whose details opened would read first: the version it was opened
// as (see openedIndex), which PlaybackInfo tries first, then, should it
// fail or stay silent, the next, of versions, without those that recently
// failed, as many as a play reads at once, preparedVersions at most. A
// play then finds it analyzed, and the keyframe index of an HLS play read.
func (h *Handler) prepareOpened(ctx context.Context, user accounts.User, item library.Item, versions []library.Version, opened accounts.ID) {
	h.prepareTitle(ctx, nil, user, item, versions, opened)
}

// prepareDetails prepares as prepareOpened does a title whose details r
// opened, then starts its play early for r's device (see startEarly), and
// stops the one it started for another title.
func (h *Handler) prepareDetails(r *http.Request, user accounts.User, item library.Item, versions []library.Version, opened accounts.ID) {
	h.prepareTitle(r.Context(), earlyFrom(r), user, item, versions, opened)
}

// prepareTitle is prepareOpened, which starts the play early once the
// version is analyzed for the device of from, when set: a copy of the
// request that opened the details (see earlyFrom).
func (h *Handler) prepareTitle(ctx context.Context, from *http.Request, user accounts.User, item library.Item, versions []library.Version, opened accounts.ID) {
	if from != nil {
		h.leaveEarly(from, item.ID)
	}
	settings := h.Accounts.Settings()
	if user.ProviderIssuer==accounts.MegaOTTIssuer || !settings.PrepareAhead || len(versions) == 0 {
		return
	}
	order := preparedOrder(settings, versions, opened)
	var then func()
	if from != nil {
		first := order[0]
		then = func() { h.startEarly(from, user, item, first, opened) }
	}
	h.prepareVersionsThen(ctx, preparationKey{user: user.ID, title: item.ID, version: order[0].ID}, order, then)
}

// prepareVersions queues a preparation of key that analyzes versions in
// turn (see analyzeInTurn), unless the first of them is analyzed already.
// Those that recently failed are left out, and so is a torrent version
// whose torrent no playback runs: only a playback reads it (see
// playback.ErrTorrentIdle), so a preparation would analyze nothing and be
// made again at each trigger.
func (h *Handler) prepareVersions(ctx context.Context, key preparationKey, versions []library.Version) {
	h.prepareVersionsThen(ctx, key, versions, nil)
}

// prepareVersionsThen is prepareVersions, which then runs then, unless
// nil, in a goroutine of its own: at once when the first version is
// analyzed already, else once the preparation queued analyzed one. A
// preparation of key under way or done lately runs no other then.
func (h *Handler) prepareVersionsThen(ctx context.Context, key preparationKey, versions []library.Version, then func()) {
	versions = h.preparable(versions)
	if len(versions) == 0 {
		return
	}
	if _, analyzed := h.Playback.Analyzed(ctx, versions[0].ID); analyzed {
		if then != nil {
			go then()
		}
		return
	}
	h.prepare(key, func(ctx context.Context) bool {
		analyzed := h.analyzeInTurn(ctx, versions)
		if analyzed && then != nil {
			go then()
		}
		return analyzed
	})
}

// preparedOrder is the order in which a preparation of a title opened as
// opened analyzes its versions, which are not empty: the version it was
// opened as first, then the others, as many as a play reads at once,
// preparedVersions at most.
func preparedOrder(settings accounts.Settings, versions []library.Version, opened accounts.ID) []library.Version {
	at := openedIndex(opened, versions)
	order := append([]library.Version{versions[at]}, slices.Delete(slices.Clone(versions), at, at+1)...)
	return order[:min(len(order), preparedVersions, max(settings.VersionAttempts, 1))]
}

// preparable is versions without those a preparation leaves out: those
// that recently failed, and the torrents no playback runs (see
// prepareVersions).
func (h *Handler) preparable(versions []library.Version) []library.Version {
	return slices.DeleteFunc(slices.Clone(versions), func(v library.Version) bool {
		return addons.SubscriptionSourceID(v.Origin.Addon) || h.Playback.Failed(v.ID) || h.idleTorrent(v)
	})
}

// analyzeInTurn analyzes versions ahead one at a time, as a play would
// try them: the next once the one before failed, or stayed silentFor
// without an analysis, as when its host does not answer, which goes on
// meanwhile. Once one is analyzed, no other starts. It reports whether
// one was, once those started ended.
func (h *Handler) analyzeInTurn(ctx context.Context, versions []library.Version) bool {
	results := make(chan bool, len(versions))
	started, ended, analyzed := 0, 0, false
	var silence <-chan time.Time
	next := func() {
		version := versions[started]
		started++
		silence = nil
		if started < len(versions) {
			silence = h.preparations.after(silentFor)
		}
		go func() {
			ok := false
			defer func() { results <- ok }()
			defer logPanic(h.Logger, "Analyzing a version ahead ended on a panic", "addon", version.AddonLog)
			h.analyzeAhead(ctx, version)
			_, ok = h.Playback.Analyzed(ctx, version.ID)
		}()
	}
	next()
	for ended < started {
		select {
		case ok := <-results:
			ended++
			analyzed = analyzed || ok
			if !ok && !analyzed && started < len(versions) {
				next()
			}
		case <-silence:
			if !analyzed {
				next()
			}
		}
	}
	return analyzed
}

// prepareListed prepares as prepareDetails does once the title's versions
// are all in, for details r that answered before some addons did (see
// knownPlayable): waiting for them joins the requests the details started,
// asking nothing more, within preparationTimeout. An addon answering later
// still may change the version that comes first, which prepares it in turn
// (see versionsChanged).
func (h *Handler) prepareListed(r *http.Request, user accounts.User, item library.Item, opened accounts.ID) {
	from := earlyFrom(r)
	h.leaveEarly(from, item.ID)
	if user.ProviderIssuer==accounts.MegaOTTIssuer || !h.Accounts.Settings().PrepareAhead {
		return
	}
	go func() {
		defer logPanic(h.Logger, "Preparing a title's versions ended on a panic")
		ctx, cancel := context.WithTimeout(library.Background(stremio.WithOrigin(from.Context(), stremio.OriginPreload)), preparationTimeout)
		defer cancel()
		if p, err := h.playable(ctx, user, item); err == nil {
			h.prepareTitle(ctx, from, user, item, p.versions, opened)
		}
	}()
}

// nextEpisodeLead is how long before an episode ends the next one is
// prepared: a minute less than version lists are kept (the settings'
// VersionListMinutes), so they still are when it starts, and at most
// maxNextEpisodeLead; at least a minute all the same.
func nextEpisodeLead(settings accounts.Settings) time.Duration {
	life := time.Duration(settings.VersionListMinutes) * time.Minute
	return max(min(maxNextEpisodeLead, life-time.Minute), time.Minute)
}

// prepareNearTheEnd prepares the episode after the one a user plays once
// at most nextEpisodeLead of it is left, the bytes of its first segment
// within what the user may read ahead (see warmAhead). runtime is that of
// the version playing; an unknown runtime prepares nothing.
func (h *Handler) prepareNearTheEnd(user accounts.User, device accounts.ID, item library.Item, runtime, position time.Duration) {
	settings := h.Accounts.Settings()
	if user.ProviderIssuer==accounts.MegaOTTIssuer || item.Kind != library.KindEpisode || runtime <= 0 || runtime-position > nextEpisodeLead(settings) || !settings.PrepareAhead {
		return
	}
	h.prepare(preparationKey{user: user.ID, title: item.ID, next: true}, func(ctx context.Context) bool {
		episodes, err := h.Library.Episodes(ctx, user, item.SeriesID, nil)
		if err != nil {
			h.Logger.Debug("The episodes of a series could not be listed to prepare the next", "error", err)
			return false
		}
		next, ok := episodeAfter(episodes, item.ID)
		if !ok {
			return true
		}
		// Through Library.Item, as details, for parental control.
		if next, err = h.Library.Item(ctx, user, next.ID); err != nil {
			h.Logger.Debug("The next episode could not be prepared", "error", err)
			return true
		}
		// Listed as PlaybackInfo lists them, so that both lists are cached
		// when it asks.
		p, err := h.playable(ctx, user, next)
		if err != nil {
			h.Logger.Debug("The versions of the next episode could not be listed", "error", err)
		}
		versions := p.versions
		if len(versions) == 0 {
			return false
		}
		if h.idleTorrent(versions[0]) {
			// Read once played, its torrent joined.
			return true
		}
		h.analyzeAhead(ctx, versions[0])
		h.warmAhead(ctx, user, versions[0], 0)
		// Its images too, in the background, as its play would ask,
		// once the playback of this episode stopped.
		if h.Thumbnails != nil {
			h.Thumbnails.Queue(versions[0], thumbnails.Title(next), device)
		}
		_, analyzed := h.Playback.Analyzed(ctx, versions[0].ID)
		return analyzed
	})
}

// episodeAfter is the episode following current among a series' episodes
// in their order, the next of its season, else the first of the next one,
// if it is out. Specials are left out, as Next Up leaves them out.
func episodeAfter(episodes []library.Item, current accounts.ID) (library.Item, bool) {
	outlines := library.Outlines(episodes)
	regular := regularEpisodes(outlines)
	i := slices.IndexFunc(regular, func(place int) bool { return outlines[place].ID == current })
	if i < 0 || i+1 == len(regular) || !outlines[regular[i+1]].Available {
		return library.Item{}, false
	}
	return episodes[regular[i+1]], true
}

// idleTorrent reports whether a version is a torrent's file that no
// playback reads now.
func (h *Handler) idleTorrent(version library.Version) bool {
	return version.Torrent != nil && !h.Playback.TorrentRunning(version.Torrent.InfoHash)
}

// analyzeAhead does before a play asks what the first play of a version
// waits for: its analysis, then what an HLS play reads besides, its
// keyframe index, read while it is analyzed, and where its subtitle tracks
// sit in the index. Each is kept like the analysis, and a PlaybackInfo
// arriving meanwhile waits for the read under way rather than starting
// another. All of it is background work, which gives way to the
// playbacks reading the same hosts (see playback.Background). The bytes
// of its first segment are left to the play (see warmAhead).
func (h *Handler) analyzeAhead(ctx context.Context, version library.Version) {
	if addons.SubscriptionSourceID(version.Origin.Addon) || h.Playback.Failed(version.ID) {
		return
	}
	ctx = playback.Background(ctx)
	started := time.Now()
	// A live video's stream has no end for a file's analysis to reach:
	// Endless analyzes it as a channel's, which is all its play reads.
	if library.AddonVideoVersion(version) {
		if endless, err := h.Playback.Endless(ctx, version); err != nil || endless {
			h.Logger.Debug("Prepared a live version ahead of playback", "addon", version.AddonLog, "live", endless, "error", err)
			return
		}
	}
	analysis, err := h.Playback.Analyze(ctx, version)
	if err != nil {
		h.Logger.Debug("A version could not be analyzed ahead of playback", "addon", version.AddonLog, "error", err)
		return
	}
	// A version without an index still plays as it is; a first play would
	// find that out the same way.
	if _, err := h.Playback.Plan(ctx, version); err != nil {
		h.Logger.Debug("A version's keyframe index could not be read ahead of playback", "addon", version.AddonLog, "error", err)
	}
	h.Playback.SubtitlesLocated(ctx, version, analysis)
	h.Logger.Debug("Prepared a version ahead of playback", "addon", version.AddonLog, "duration", time.Since(started))
}

// warmAhead reads ahead, in the background, the bytes of the first
// segment a play of version from start reads, for a title user is likely
// to play next, within what the user's first segments may read ahead (see
// preparations.spend): what the source cache holds costs nothing.
func (h *Handler) warmAhead(ctx context.Context, user accounts.User, version library.Version, start time.Duration) {
	if user.ProviderIssuer==accounts.MegaOTTIssuer || addons.SubscriptionSourceID(version.Origin.Addon){return}
	err := h.Playback.WarmAhead(ctx, version, start, func(missing int64) bool {
		return h.preparations.spend(user.ID, missing)
	})
	if err != nil {
		h.Logger.Debug("A version's first bytes were not read ahead", "addon", version.AddonLog, "error", err)
	}
}
