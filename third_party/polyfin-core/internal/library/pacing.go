package library

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// Pacing the requests background work makes of addons.
//
// Background work asks addons for streams and descriptions in bursts: the
// titles of Continue Watching and Next Up listed ahead, the next episodes
// prepared or preloaded, the watchlists checked, descriptions refreshed or
// read in the users' languages, links renewed for trickplay images, and
// the follow-ups of every answer (see followUpList). Some addons limit the
// requests of each address, and refuse those beyond with a notice. So a
// request of background work (see Background) to an addon waits for its
// turn, by the server the addon is reached at, whose limits every addon
// it serves shares (see stremio.HostOf), and by resource: while fewer than
// paceAtOnce of the server's background requests for it are under way,
// and fewer than its pace's most were sent to the server within its
// window, the requests users wait for included. Those, opening a title,
// PlaybackInfo, a play, are never paced: they are sent at once, and count
// for the background requests that follow. A background request joins a
// request for the same list under way rather than waiting, and one that
// waited uses the answer another request brought meanwhile.
//
// A server that refuses a request for its rate, by HTTP 429, or 503 with
// Retry-After, or by notices alone saying so (see stremio.SaysRateLimited),
// has its background requests paused: as long as Retry-After asks, at most
// paceWaitMost, else paceWait. The pause is logged once. Requests users
// wait for are still sent meanwhile.
//
// So does a server that does not answer timeoutsInARow requests for
// streams in a row within stremio.StreamTimeout, the requests users wait
// for counted too: an addon gathering other addons' streams that waits
// for one that no longer answers would otherwise be asked again by every
// background listing, and ask its own addons again each time. The pause
// lasts timeoutPause, doubled at each further run of timeouts after a
// pause, timeoutPauseMost at most. The server's first answer to a request
// for streams, even a refusal, lifts it, and the next run pauses
// timeoutPause again. The timeouts of requests under way when it started
// count for nothing. It is logged once, and System › Health tells it (see
// Service.StreamsTimingOut).
//
// The ratings and genres a user's listing looks up (see lookUpTraits) go
// by a lane of their own: a listing waits for them a few seconds, so they
// do not queue behind background work, nor are they bounded by its
// window, but at most lookupsAtOnce of them are under way to a server at
// once, and none is sent while its background requests pause after a
// refusal. They count for the background requests that follow, as the
// requests users wait for do, which go before them.

// paceKind is a resource whose background requests are paced.
type paceKind int

const (
	paceStreams paceKind = iota
	paceMetas
	paceKinds
)

// paceRate is how many requests of a kind a server is sent within window
// before background requests wait.
type paceRate struct {
	most   int
	window time.Duration
}

// paceRates leave room below a common limit, 10 stream requests per 15
// seconds and 15 descriptions per 5 seconds for each address, for the
// requests users make meanwhile.
var paceRates = [paceKinds]paceRate{
	paceStreams: {most: 8, window: 15 * time.Second},
	paceMetas:   {most: 12, window: 5 * time.Second},
}

const (
	// paceAtOnce is how many background requests of a kind are under way
	// to a server at once.
	paceAtOnce = 2
	// paceWait is how long a server's background requests pause after a
	// refusal that says no wait: a refused title is asked again after as
	// long (see noticeLife). paceWaitMost bounds every pause.
	paceWait     = time.Minute
	paceWaitMost = 15 * time.Minute
	// timeoutsInARow is how many requests for streams a server leaves
	// unanswered in a row before its background requests pause, for
	// timeoutPause, then twice as long at each further run, at most
	// timeoutPauseMost. One timeout alone may be a blip; with paceAtOnce
	// requests under way, three come within two of the requests' time.
	timeoutsInARow   = 3
	timeoutPause     = 5 * time.Minute
	timeoutPauseMost = 30 * time.Minute
	// lookupsAtOnce is how many rating lookups a listing started are under
	// way to a server at once (see lane). Descriptions answer in a fraction
	// of a second, so a few at once learn a list's titles within the
	// seconds a listing waits for them, below the requests at once an
	// address is commonly allowed.
	lookupsAtOnce = 4
)

// errLookupPaused is the failure of a rating lookup's request to a server
// whose background requests pause after a refusal: it is not sent.
var errLookupPaused = errors.New("the addon's server asked to wait: the rating is looked up later")

// pacing holds each server's pace.
type pacing struct {
	now func() time.Time
	// after returns what receives once d passed, and what stops it; tests
	// replace it with their clock's.
	after func(d time.Duration) (<-chan time.Time, func() bool)
	// rates are paceRates but in tests (see Service.SetPacing).
	rates [paceKinds]paceRate

	mu    sync.Mutex
	hosts map[string]*hostPace
}

// hostPace is a server's pace: until when its background requests pause
// after a refusal, and each kind's requests. timeouts counts the requests
// for streams it left unanswered in a row, timedOut the addons they went
// to, slowUntil when the pause they started ends, and slowPause how long
// that pause was, which the next run doubles; 0 once the server answered.
// lookups counts the rating lookups to it under way (see lane).
type hostPace struct {
	until     time.Time
	timeouts  int
	timedOut  map[accounts.ID]bool
	slowUntil time.Time
	slowPause time.Duration
	kinds     [paceKinds]kindPace
	lookups   int
	// changed is closed, and replaced, when a waiting request may go.
	changed chan struct{}
}

// pausedUntil is when the pause of h's background requests ends, after a
// refusal or timeouts; past when none runs.
func (h *hostPace) pausedUntil() time.Time {
	if h.slowUntil.After(h.until) {
		return h.slowUntil
	}
	return h.until
}

// kindPace holds the requests of a kind sent to a server within its
// window, the oldest first, the background ones under way, and those
// waiting, in their order. parked counts those of queue asleep until the
// server's next change, or the time they wait for, which they set before
// sleeping: once each one is, nothing moves until either comes.
type kindPace struct {
	sent    []time.Time
	running int
	queue   []*paceTurn
	parked  int
}

// paceTurn is a background request waiting for its turn; a later one
// lets the others go first (see laterBackground).
type paceTurn struct{ later bool }

func newPacing(now func() time.Time) *pacing {
	return &pacing{now: now, after: realAfter, rates: paceRates, hosts: map[string]*hostPace{}}
}

// SetPacing replaces, before the service is used, how many background
// requests of each kind a server is sent within window (see pacing).
// Tests of what background work asks, rather than of its pace, set a
// pace their requests never reach; the server keeps paceRates.
func (s *Service) SetPacing(most int, window time.Duration) {
	for kind := range s.pace.rates {
		s.pace.rates[kind] = paceRate{most: most, window: window}
	}
}

func realAfter(d time.Duration) (<-chan time.Time, func() bool) {
	timer := time.NewTimer(d)
	return timer.C, timer.Stop
}

// host returns host's pace, under p.mu.
func (p *pacing) host(host string) *hostPace {
	h, ok := p.hosts[host]
	if !ok {
		h = &hostPace{changed: make(chan struct{})}
		p.hosts[host] = h
	}
	return h
}

// change wakes the requests waiting for h, under p.mu.
func (h *hostPace) change() {
	close(h.changed)
	h.changed = make(chan struct{})
	for kind := range h.kinds {
		h.kinds[kind].parked = 0
	}
}

// trim forgets the requests sent before window.
func (k *kindPace) trim(now time.Time, window time.Duration) {
	i := 0
	for i < len(k.sent) && !now.Before(k.sent[i].Add(window)) {
		i++
	}
	k.sent = slices.Delete(k.sent, 0, i)
}

// wait waits for the turn of a background request of kind to host, after
// those waiting before it, and returns what ends it once answered. A
// later request waits behind every other, and one not later goes before
// the later ones waiting.
func (p *pacing) wait(ctx context.Context, host string, kind paceKind, later bool) (release func(), err error) {
	turn := &paceTurn{later: later}
	p.mu.Lock()
	h := p.host(host)
	k := &h.kinds[kind]
	at := len(k.queue)
	if i := slices.IndexFunc(k.queue, func(t *paceTurn) bool { return t.later }); i >= 0 && !later {
		at = i
	}
	k.queue = slices.Insert(k.queue, at, turn)
	for {
		now := p.now()
		k.trim(now, p.rates[kind].window)
		var left time.Duration
		ready := false
		switch {
		case k.queue[0] != turn:
			// The head goes first, and wakes the next once gone.
		case now.Before(h.pausedUntil()):
			left = h.pausedUntil().Sub(now)
		case k.running >= paceAtOnce:
		case len(k.sent) >= p.rates[kind].most:
			left = k.sent[0].Add(p.rates[kind].window).Sub(now)
		default:
			ready = true
		}
		if ready {
			k.queue = k.queue[1:]
			k.sent = append(k.sent, now)
			k.running++
			h.change()
			p.mu.Unlock()
			var once sync.Once
			return func() {
				once.Do(func() {
					p.mu.Lock()
					k.running--
					h.change()
					p.mu.Unlock()
				})
			}, nil
		}
		changed := h.changed
		var timeout <-chan time.Time
		stop := func() bool { return false }
		if left > 0 {
			timeout, stop = p.after(left)
		}
		k.parked++
		p.mu.Unlock()
		select {
		case <-changed:
		case <-timeout:
		case <-ctx.Done():
			stop()
			p.mu.Lock()
			k.queue = slices.DeleteFunc(k.queue, func(t *paceTurn) bool { return t == turn })
			h.change()
			p.mu.Unlock()
			return nil, ctx.Err()
		}
		stop()
		p.mu.Lock()
		if changed == h.changed {
			// Woken by its time: no change unparked it.
			k.parked--
		}
	}
}

// sent counts a request of kind sent to host at once, a user's.
func (p *pacing) sent(host string, kind paceKind) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	k := &p.host(host).kinds[kind]
	k.trim(now, p.rates[kind].window)
	k.sent = append(k.sent, now)
}

// refused pauses host's background requests for wait, unless a longer
// pause runs; started reports a pause that started.
func (p *pacing) refused(host string, wait time.Duration) (started bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	h := p.host(host)
	running := now.Before(h.until)
	if until := now.Add(min(wait, paceWaitMost)); until.After(h.until) {
		h.until = until
	}
	return !running
}

// paused reports whether host's background requests pause, after a
// refusal or timeouts.
func (p *pacing) paused(host string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	h, ok := p.hosts[host]
	return ok && p.now().Before(h.pausedUntil())
}

// streamsTimedOut counts a request for streams to host that addon did not
// answer in time, and pauses host's background requests at the
// timeoutsInARow-th in a row: for timeoutPause, or twice the last pause
// for timeouts, timeoutPauseMost at most. It returns how long, and whether
// a pause started. While such a pause runs, a timeout counts for nothing:
// it is a request's sent before it started.
func (p *pacing) streamsTimedOut(host string, addon accounts.ID) (pause time.Duration, started bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	h := p.host(host)
	if now.Before(h.slowUntil) {
		return 0, false
	}
	if h.timedOut == nil {
		h.timedOut = map[accounts.ID]bool{}
	}
	h.timedOut[addon] = true
	if h.timeouts++; h.timeouts < timeoutsInARow {
		return 0, false
	}
	pause = timeoutPause
	if h.slowPause > 0 {
		pause = min(2*h.slowPause, timeoutPauseMost)
	}
	h.timeouts, h.slowPause, h.slowUntil = 0, pause, now.Add(pause)
	return pause, true
}

// streamsAnswered records that host answered a request for streams: its
// run of timeouts ends, and the pause it started too, the next run
// pausing timeoutPause again.
func (p *pacing) streamsAnswered(host string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	h, ok := p.hosts[host]
	if !ok || h.timeouts == 0 && h.slowPause == 0 {
		return
	}
	lifted := p.now().Before(h.slowUntil)
	h.timeouts, h.timedOut, h.slowUntil, h.slowPause = 0, nil, time.Time{}, 0
	if lifted {
		h.change()
	}
}

// timingOut reports when the pause of host's background requests for
// timeouts ends, while it runs, if addon is one of those that did not
// answer.
func (p *pacing) timingOut(host string, addon accounts.ID) (time.Time, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	h, ok := p.hosts[host]
	if !ok || !p.now().Before(h.slowUntil) || !h.timedOut[addon] {
		return time.Time{}, false
	}
	return h.slowUntil, true
}

// refusedUntil reports when the pause of host's background requests after
// a refusal for its rate ends, while it runs.
func (p *pacing) refusedUntil(host string) (time.Time, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	h, ok := p.hosts[host]
	if !ok || !p.now().Before(h.until) {
		return time.Time{}, false
	}
	return h.until, true
}

// refusing reports whether host's background requests pause after a
// refusal for its rate.
func (p *pacing) refusing(host string) bool {
	_, paused := p.refusedUntil(host)
	return paused
}

// lane waits, for a rating lookup to host, until the pause of its
// background requests after a refusal ended and fewer than most lookups
// to it are under way, and returns what ends the lookup's place. most 0
// waits for the pause alone, and takes no place.
func (p *pacing) lane(ctx context.Context, host string, most int) (release func(), err error) {
	p.mu.Lock()
	h := p.host(host)
	for {
		now := p.now()
		var left time.Duration
		switch {
		case now.Before(h.until):
			left = h.until.Sub(now)
		case most > 0 && h.lookups >= most:
		default:
			if most <= 0 {
				p.mu.Unlock()
				return func() {}, nil
			}
			h.lookups++
			p.mu.Unlock()
			var once sync.Once
			return func() {
				once.Do(func() {
					p.mu.Lock()
					h.lookups--
					h.change()
					p.mu.Unlock()
				})
			}, nil
		}
		changed := h.changed
		var timeout <-chan time.Time
		stop := func() bool { return false }
		if left > 0 {
			timeout, stop = p.after(left)
		}
		p.mu.Unlock()
		select {
		case <-changed:
		case <-timeout:
		case <-ctx.Done():
			stop()
			return nil, ctx.Err()
		}
		stop()
		p.mu.Lock()
	}
}

// paceMark tells how a context's requests are paced: those of background
// work wait for their turn, unless it came already (paced), after the
// others when later; those of a rating lookup go by their lane (see
// lane).
type paceMark struct {
	background, paced, later, lookup bool
}

type paceKey struct{}

// Background marks ctx as background work's, whose requests to addons are
// paced (see pacing), and leave alone for a while an addon that had
// nothing to play for a title (see nothingAnswer): the work no user waits
// for, such as listing ahead the titles of home rows, preparing,
// preloading or checking watchlists. Health counts its requests as
// background work's (see stremio.InBackground).
func Background(ctx context.Context) context.Context {
	return context.WithValue(stremio.InBackground(ctx), paceKey{}, paceMark{background: true})
}

// laterBackground marks ctx as background work's that lets other
// background work go first, as follow-ups do: a title's first answer
// matters more than a longer one.
func laterBackground(ctx context.Context) context.Context {
	return context.WithValue(stremio.InBackground(ctx), paceKey{}, paceMark{background: true, later: true})
}

// foreground marks ctx as the work of a user waiting, its requests sent
// at once.
func foreground(ctx context.Context) context.Context {
	return context.WithValue(ctx, paceKey{}, paceMark{})
}

// withTurn marks ctx's background request as having had its turn.
func withTurn(ctx context.Context) context.Context {
	return context.WithValue(ctx, paceKey{}, paceMark{background: true, paced: true})
}

// ratingLookup marks ctx as a rating lookup's, which a listing started
// (see lookUpTraits): its requests are sent at once once it had its place
// in its lane (see lane), but for a server whose background requests
// pause after a refusal.
func ratingLookup(ctx context.Context) context.Context {
	return context.WithValue(ctx, paceKey{}, paceMark{lookup: true})
}

func markOf(ctx context.Context) paceMark {
	mark, _ := ctx.Value(paceKey{}).(paceMark)
	return mark
}

// paces reports whether a request to addon on ctx is to wait for its turn
// first: background work's to a Stremio addon, which did not have it yet.
func paces(ctx context.Context, addon addons.Addon) bool {
	mark := markOf(ctx)
	return mark.background && !mark.paced && addon.Stremio()
}

// turn waits, for a background request of kind to addon, for its turn
// (see pacing.wait), and returns ctx marked as having had it, with what
// ends it. Any other request goes at once.
func (s *Service) turn(ctx context.Context, addon addons.Addon, kind paceKind) (context.Context, func(), error) {
	if !paces(ctx, addon) {
		return ctx, func() {}, nil
	}
	release, err := s.pace.wait(ctx, stremio.HostOf(addon.ManifestURL), kind, markOf(ctx).later)
	if err != nil {
		return ctx, nil, err
	}
	return withTurn(ctx), release, nil
}

// request makes a request of kind to a Stremio addon: background work's
// waits for its turn unless it had it (see turn), any other is counted
// as sent at once, but a rating lookup's is not sent while the server's
// background requests pause after a refusal (see lane). A refusal for the
// rate pauses the server's background requests (see refusedFor), and so
// do requests for streams it does not answer in time (see
// streamsOutcome).
func request[T any](ctx context.Context, s *Service, addon addons.Addon, kind paceKind, ask func(context.Context) (T, error)) (T, error) {
	mark := markOf(ctx)
	host := stremio.HostOf(addon.ManifestURL)
	switch {
	case mark.paced:
	case mark.background:
		var release func()
		var err error
		if ctx, release, err = s.turn(ctx, addon, kind); err != nil {
			var zero T
			return zero, err
		}
		defer release()
	case mark.lookup && s.pace.refusing(host):
		var zero T
		return zero, errLookupPaused
	default:
		s.pace.sent(host, kind)
	}
	value, err := ask(ctx)
	if wait, refused := refusal(err); refused {
		s.refusedFor(addon, wait)
	}
	if kind == paceStreams {
		s.streamsOutcome(ctx, addon, err)
	}
	return value, err
}

// streamsOutcome counts, for addon's server, a request for streams on ctx
// that it did not answer in time, or that it answered, a refusal or an
// answer that could not be read included (see pacing.streamsTimedOut),
// and logs a pause that starts. A request ctx ended, or that failed
// otherwise, tells nothing.
func (s *Service) streamsOutcome(ctx context.Context, addon addons.Addon, err error) {
	host := stremio.HostOf(addon.ManifestURL)
	switch {
	case err == nil, stremio.StatusOf(err) != 0, errors.Is(err, stremio.ErrInvalidResponse):
		s.pace.streamsAnswered(host)
	case ctx.Err() == nil && stremio.FailureOf(err) == stremio.FailureTimeout:
		if pause, started := s.pace.streamsTimedOut(host, addon.ID); started {
			s.logger.Info("An addon did not answer requests for streams in time: Polyfin's background requests to its server pause",
				"addon", addon.LogName(), "timeouts", timeoutsInARow, "wait", pause)
		}
	}
}

// StreamsTimingOut reports, while the background requests to addon's
// server pause as it did not answer requests for streams in time (see
// pacing), when the pause ends, for System › Health.
func (s *Service) StreamsTimingOut(addon addons.Addon) (time.Time, bool) {
	return s.pace.timingOut(stremio.HostOf(addon.ManifestURL), addon.ID)
}

// BackgroundPause reports, while the background requests to addon's
// server pause, when the pause ends and why, for System › Health:
// stremio.FailureRateLimited after a refusal for its rate, which pauses
// those to every addon of the server, or stremio.FailureTimeout while
// StreamsTimingOut tells a pause.
func (s *Service) BackgroundPause(addon addons.Addon) (time.Time, string, bool) {
	if until, ok := s.pace.refusedUntil(stremio.HostOf(addon.ManifestURL)); ok {
		return until, stremio.FailureRateLimited, true
	}
	if until, ok := s.StreamsTimingOut(addon); ok {
		return until, stremio.FailureTimeout, true
	}
	return time.Time{}, "", false
}

// refusal tells whether err is an addon's refusal of a request for its
// rate, and how long it asked to wait.
func refusal(err error) (time.Duration, bool) {
	if err == nil || errors.Is(err, stremio.ErrAskedToWait) {
		return 0, false
	}
	if wait, said := stremio.RetryAfter(err); said {
		return wait, true
	}
	if stremio.StatusOf(err) == http.StatusTooManyRequests || errors.Is(err, stremio.ErrRateLimited) {
		return paceWait, true
	}
	return 0, false
}

// refusedNotices tells whether notices, an addon's answer of notices
// alone, refuse the request for its rate.
func refusedNotices(notices []stremio.Stream) bool {
	return slices.ContainsFunc(notices, func(n stremio.Stream) bool { return stremio.SaysRateLimited(n.Name, n.Title, n.Description) })
}

// refusedFor pauses the background requests to addon's server for wait
// (see pacing.refused), and logs a pause that starts.
func (s *Service) refusedFor(addon addons.Addon, wait time.Duration) {
	if s.pace.refused(stremio.HostOf(addon.ManifestURL), wait) {
		s.logger.Info("An addon refused a request for its rate: Polyfin's background requests to its server pause", "addon",
			addon.LogName(), "wait", min(wait, paceWaitMost))
	}
}
