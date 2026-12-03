package library

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// Refreshing a library's descriptions.
//
// An administrator may have the descriptions of one of the server's movie,
// series or collection libraries read again. For a movie or series
// library, those of the titles of its catalog pages Polyfin keeps, the
// pages apps opened and the first pages the hourly warming reads (see
// Warm), up to the library's maximum; for a local folder, of every title
// it lists. For a collection library, those of its collections, then of
// the titles of the catalogs they group, from the pages Polyfin keeps (see
// refreshedCollections). Titles are described again one after the other,
// LibraryRefreshPace apart, so that a library of thousands of titles does
// not flood the metadata addons: Polyfin never reads a whole remote
// catalog to find more. An addon that answers "too many requests" is
// waited for as long as it asks, refreshRateWait doubled at each try when
// it does not say, at most maxRefreshWait, and asked again, refreshTries
// times at most. Libraries asked to be refreshed meanwhile wait their
// turn: one refresh runs at a time on the server. The descriptions of
// IPTV sources' titles run beside it (see titledescriptions.go), and
// share its pace: their titles and the refresh's take turns, one every
// LibraryRefreshPace on the server (see titleTurns). A title read again
// since its library's refresh was asked, by the refresh of a library
// before it that lists it too, is not asked again.
// Each title is described as Refresh describes it (see describeAgain), a
// collection by its addon: an addon that fails leaves its description as
// it was.

// LibraryRefreshPace is the time between two titles a library refresh
// describes again: 30 a minute.
const LibraryRefreshPace = 2 * time.Second

const (
	refreshTries    = 3
	refreshRateWait = 30 * time.Second
	maxRefreshWait  = 15 * time.Minute
)

// ErrNotRefreshable is returned for a library whose descriptions are not
// refreshed: a live TV, music or IPTV source's library.
var ErrNotRefreshable = errors.New("this library's descriptions are not refreshed")

// The states of a run describing titles (see DescriptionRun).
const (
	RefreshQueued  = "queued"
	RefreshRunning = "running"
	RefreshDone    = "done"
	RefreshStopped = "stopped"
	RefreshFailed  = "failed"
)

// DescriptionRun is how a run describing titles in the background
// stands: the refresh of a library's descriptions, or the description of
// an IPTV source's titles with the metadata addons (see
// titledescriptions.go). It is queued, running, or ended done, stopped,
// or failed when its titles could not be read. Titles counts the titles
// to describe, a collection library's collections included, Done those
// described, or read again since it was asked, NotFound those no addon
// has a description of, which a library refresh counts as Failed, and
// Failed those no addon described. Started and Ended are zero until it
// starts and ends.
type DescriptionRun struct {
	State                  string
	Titles                 int
	Done, NotFound, Failed int
	Started, Ended         time.Time
	// asked is when it was asked for; name names what it describes in
	// the log of its end, and noID counts an IPTV source's titles whose
	// list gives no id, which it does not describe.
	asked time.Time
	name  string
	noID  int
}

// descriptionRuns holds the runs of a kind asked for since the server
// started, the last one of each library or source, in the kind's queue
// (see runQueue), whose lock guards them. run describes the titles of
// one, ended logs its end. again, when set, is called once a run ends
// for one asked for again while it ran (see queueRun); askedAgain holds
// those.
type descriptionRuns struct {
	*runQueue
	states     map[accounts.ID]*DescriptionRun
	askedAgain map[accounts.ID]bool
	run        func(ctx context.Context, id accounts.ID, state *DescriptionRun) error
	ended      func(id accounts.ID, state DescriptionRun, err error)
	again      func(ctx context.Context, id accounts.ID)
	// wait waits for d or ctx, batch is how many titles a run reads at a
	// time, describedBatch for IPTV sources (tests replace them).
	wait  func(ctx context.Context, d time.Duration) error
	batch int
}

// runQueue is the queue of the runs of a kind, the refreshes of
// libraries' descriptions or the descriptions of IPTV sources' titles,
// in the order they were asked for, and how to stop the one running: one
// of each kind runs at a time.
type runQueue struct {
	mu      sync.Mutex
	queued  []queuedRun
	running bool
	stop    context.CancelFunc
	current queuedRun
}

// queuedRun is the run of id among runs'.
type queuedRun struct {
	runs *descriptionRuns
	id   accounts.ID
}

// titleTurns spaces the titles the runs describing titles in the
// background ask the addons for, whatever their kind: one every pace on
// the server, so that a metadata addon gets one of their titles at most
// every LibraryRefreshPace. The runs waiting for a turn take it in the
// order they asked: a library refresh and a source's descriptions
// running at once take every other title, and a run that starts takes
// the next turn, not the end of the others. now is the clock (tests
// replace it).
type titleTurns struct {
	pace time.Duration
	now  func() time.Time

	mu sync.Mutex
	// queue holds the runs waiting for a turn, the first one's closed:
	// it waits for pace to pass since last, the last turn taken.
	queue []chan struct{}
	last  time.Time
}

// take waits for a run's turn to describe a title, with wait once its
// turn came, until pace passed since the last turn taken, and returns
// ctx's error when it ends first.
func (t *titleTurns) take(ctx context.Context, wait func(ctx context.Context, d time.Duration) error) error {
	ready := make(chan struct{})
	t.mu.Lock()
	t.queue = append(t.queue, ready)
	if len(t.queue) == 1 {
		close(ready)
	}
	t.mu.Unlock()
	select {
	case <-ready:
	case <-ctx.Done():
		t.leave(ready)
		return ctx.Err()
	}
	defer t.leave(ready)
	t.mu.Lock()
	last := t.last
	t.mu.Unlock()
	if !last.IsZero() {
		if d := last.Add(t.pace).Sub(t.now()); d > 0 {
			if err := wait(ctx, d); err != nil {
				return err
			}
		}
	}
	t.mu.Lock()
	t.last = t.now()
	t.mu.Unlock()
	return nil
}

// leave takes ready out of the queue, and gives the next run its turn
// when ready had it.
func (t *titleTurns) leave(ready chan struct{}) {
	t.mu.Lock()
	defer t.mu.Unlock()
	i := slices.Index(t.queue, ready)
	if i < 0 {
		return
	}
	t.queue = slices.Delete(t.queue, i, i+1)
	if i == 0 && len(t.queue) > 0 {
		close(t.queue[0])
	}
}

// errStopped ends a run as stopped, not failed: what it describes is no
// longer described in the background.
var errStopped = errors.New("the run stopped")

func waitFor(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Refreshable reports whether the descriptions of a library of addon's
// catalog are refreshed: those of a movie or series catalog of a Stremio
// addon or a local folder, and of a collection catalog of a Stremio
// addon.
func Refreshable(addon addons.Addon, catalog stremio.Catalog) bool {
	switch catalog.Type {
	case "movie", "series":
		return !addon.IPTV() && !addon.HasMusic()
	case "collection":
		return addon.Stremio() && !addon.HasMusic()
	}
	return false
}

// RefreshLibrary has the descriptions of one of the server's libraries,
// by its item, read again in the background, after the refreshes asked
// for before it. A library being refreshed, or waiting to be, is left as
// it is. It returns ErrNotFound for an item that is not one of the
// server's libraries, ErrNotRefreshable for one not refreshed.
func (s *Service) RefreshLibrary(ctx context.Context, id accounts.ID) (DescriptionRun, error) {
	v, err := s.view(ctx, accounts.User{})
	if err != nil {
		return DescriptionRun{}, err
	}
	l, ok := v.library(id)
	if !ok {
		return DescriptionRun{}, ErrNotFound
	}
	if !Refreshable(l.addon.addon, l.catalog) {
		return DescriptionRun{}, ErrNotRefreshable
	}
	return s.queueRun(ctx, &s.refreshes, id), nil
}

// queueRun queues the run of id among r's, after the runs queued before
// it, unless one runs or waits already, and returns it. One that runs is
// queued again once it ends when r says so (see descriptionRuns.again).
func (s *Service) queueRun(ctx context.Context, r *descriptionRuns, id accounts.ID) DescriptionRun {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.states == nil {
		r.states, r.askedAgain = map[accounts.ID]*DescriptionRun{}, map[accounts.ID]bool{}
	}
	if state, ok := r.states[id]; ok && (state.State == RefreshQueued || state.State == RefreshRunning) {
		if state.State == RefreshRunning && r.again != nil {
			r.askedAgain[id] = true
		}
		return *state
	}
	state := &DescriptionRun{State: RefreshQueued, asked: s.now()}
	r.states[id] = state
	r.queued = append(r.queued, queuedRun{runs: r, id: id})
	if !r.running {
		r.running = true
		// The request ending does not stop the runs, the server stopping
		// does (see detached).
		detached, done := s.detached(ctx)
		queue := r.runQueue
		go func() {
			defer done()
			s.runQueued(detached, queue)
		}()
	}
	return *state
}

// StopLibraryRefresh stops a library's refresh, running or waiting, and
// reports whether there was one. The titles described stay so.
func (s *Service) StopLibraryRefresh(id accounts.ID) bool {
	return s.stopRun(&s.refreshes, id)
}

// stopRun stops the run of id among r's, running or waiting, and reports
// whether there was one. It is not queued again.
func (s *Service) stopRun(r *descriptionRuns, id accounts.ID) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[id]
	if !ok {
		return false
	}
	delete(r.askedAgain, id)
	this := queuedRun{runs: r, id: id}
	switch state.State {
	case RefreshQueued:
		r.queued = slices.DeleteFunc(r.queued, func(queued queuedRun) bool { return queued == this })
		state.State, state.Ended = RefreshStopped, s.now()
		return true
	case RefreshRunning:
		if r.current == this && r.stop != nil {
			r.stop()
		}
		return true
	}
	return false
}

// LibraryRefreshes tells how the refreshes asked for since the server
// started stand, the last one of each library.
func (s *Service) LibraryRefreshes() map[accounts.ID]DescriptionRun {
	return s.refreshes.snapshot()
}

// snapshot tells how r's runs stand, the last one of each.
func (r *descriptionRuns) snapshot() map[accounts.ID]DescriptionRun {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make(map[accounts.ID]DescriptionRun, len(r.states))
	for id, state := range r.states {
		result[id] = *state
	}
	return result
}

// runQueued runs the runs queued, one after the other, until none is
// left.
func (s *Service) runQueued(ctx context.Context, q *runQueue) {
	for {
		q.mu.Lock()
		if len(q.queued) == 0 {
			q.running, q.stop, q.current = false, nil, queuedRun{}
			q.mu.Unlock()
			return
		}
		next := q.queued[0]
		q.queued = q.queued[1:]
		r, id := next.runs, next.id
		state := r.states[id]
		run, stop := context.WithCancel(ctx)
		q.current, q.stop = next, stop
		state.State, state.Started = RefreshRunning, s.now()
		q.mu.Unlock()
		err := r.run(run, id, state)
		stopped := run.Err() != nil || errors.Is(err, errStopped)
		stop()
		q.mu.Lock()
		switch {
		case stopped:
			state.State, err = RefreshStopped, nil
		case err != nil:
			state.State = RefreshFailed
		default:
			state.State = RefreshDone
		}
		state.Ended = s.now()
		ended, again := *state, r.askedAgain[id]
		delete(r.askedAgain, id)
		q.mu.Unlock()
		r.ended(id, ended, err)
		if again && ctx.Err() == nil {
			r.again(ctx, id)
		}
	}
}

// libraryRefreshEnded logs the end of a library's refresh.
func (s *Service) libraryRefreshEnded(id accounts.ID, state DescriptionRun, err error) {
	if state.State == RefreshFailed {
		s.logger.Warn("A library's descriptions could not be refreshed", "library", id, "error", err)
	}
	s.logger.Info("The refresh of a library's descriptions ended", "library", id, "state", state.State, "titles", state.Titles,
		"described", state.Done, "failed", state.Failed, "took", state.Ended.Sub(state.Started).Round(time.Second))
}

// refreshLibrary describes again the titles of a library, counting them
// in state. Health counts its requests as descriptions read again.
func (s *Service) refreshLibrary(ctx context.Context, id accounts.ID, state *DescriptionRun) error {
	ctx = stremio.WithOrigin(ctx, stremio.OriginDescriptions)
	v, err := s.view(ctx, accounts.User{})
	if err != nil {
		return err
	}
	l, ok := v.library(id)
	if !ok {
		return ErrNotFound
	}
	titles, err := s.refreshedTitles(ctx, v, l)
	if err != nil {
		return err
	}
	r := &s.refreshes
	r.mu.Lock()
	state.Titles = len(titles)
	wait, since := r.wait, state.asked
	r.mu.Unlock()
	for _, title := range titles {
		if at, ok := s.describedAt(ctx, v, l, title); ok && at.After(since) {
			r.mu.Lock()
			state.Done++
			r.mu.Unlock()
			continue
		}
		if err := s.titleTurns.take(ctx, wait); err != nil {
			return nil
		}
		var keptBy string
		described, stopped, err := s.waitingOutRateLimits(ctx, wait, title.ID, func() (bool, error) {
			ok, by, err := s.redescribeRefreshed(ctx, v, l, title)
			keptBy = by
			return ok, err
		})
		if stopped {
			return nil
		}
		if !described {
			s.keptBefore(title, keptBy, err)
		}
		r.mu.Lock()
		if described {
			state.Done++
		} else {
			state.Failed++
		}
		r.mu.Unlock()
	}
	return nil
}

// waitingOutRateLimits asks for a title's description with ask, which
// reports whether the title is settled, described or known to have no
// description: an addon that answers "too many requests" (429) is waited
// for as long as it asks, refreshRateWait doubled at each try when it does
// not say, at most maxRefreshWait, and asked again, refreshTries times at
// most. It returns ask's last answer, and whether ctx ended meanwhile.
func (s *Service) waitingOutRateLimits(ctx context.Context, wait func(ctx context.Context, d time.Duration) error, item any,
	ask func() (bool, error)) (settled, stopped bool, err error) {
	for try := 0; ; try++ {
		settled, err = ask()
		if ctx.Err() != nil {
			return false, true, err
		}
		if settled || try+1 == refreshTries || stremio.StatusOf(err) != 429 {
			return settled, false, err
		}
		delay, asked := stremio.RetryAfter(err)
		if !asked {
			delay = refreshRateWait << try
		}
		delay = min(delay, maxRefreshWait)
		// Waited out, the title may well be described: only a title still
		// failing after its last try is a warning.
		s.logger.Info("An addon asked to wait: the title is asked again after the wait", "item", item, "wait", delay, "try", try+1)
		if err := wait(ctx, delay); err != nil {
			return false, true, err
		}
	}
}

// redescribeRefreshed asks for the description of a title of library l
// again, as describeAgain does, and for a collection's, of its addon, as
// the library lists it (see groupedSources).
func (s *Service) redescribeRefreshed(ctx context.Context, v view, l library, r record) (described bool, keptBy string, err error) {
	if r.Kind != KindCollection {
		return s.describeAgain(ctx, v, r)
	}
	key := metaKey{l.addon.addon.ID, r.Meta.Type, r.Meta.ID}
	if _, err = s.fetchKeptMeta(ctx, l.addon, key); err == nil {
		return true, "", nil
	}
	if _, ok := s.keptDescription(ctx, l.addon, key, inDatabase); ok {
		keptBy = l.addon.addon.LogName()
	}
	return false, keptBy, err
}

// describedAt tells when the description a refresh of library l reads
// again was given, as Polyfin keeps it, asking no addon: a collection's
// by its addon, a title's by the first of its describers that keeps one
// (see describedMeta). ok is false when none is kept.
func (s *Service) describedAt(ctx context.Context, v view, l library, r record) (at time.Time, ok bool) {
	candidates := []installed{l.addon}
	if r.Kind != KindCollection {
		candidates = describers(v, r, false)
	}
	for _, candidate := range candidates {
		if own(candidate.addon) {
			continue
		}
		key := metaKey{candidate.addon.ID, r.Meta.Type, r.Meta.ID}
		kept, ok := s.metas.Get(key)
		if !ok {
			kept, ok = s.loadMeta(ctx, candidate, key)
		}
		if ok {
			return kept.at, true
		}
	}
	return time.Time{}, false
}

// refreshedTitles lists the titles of a library a refresh describes again,
// in their order: those of its catalog pages Polyfin keeps, or of every
// page of a local folder's catalog, at most its maximum; for a collection
// library, what refreshedCollections lists.
func (s *Service) refreshedTitles(ctx context.Context, v view, l library) ([]record, error) {
	most := addons.MaxLibraryItems
	if l.maxItems > 0 {
		most = l.maxItems
	}
	if l.catalog.Type == "collection" {
		return s.refreshedCollections(ctx, v, l, most)
	}
	var pages [][]stremio.Meta
	if l.addon.addon.Local() {
		if s.local == nil {
			return nil, nil
		}
		listed := 0
		for listed < most {
			metas, err := s.local.Catalog(ctx, l.addon.addon.ID, l.catalog.Type, l.catalog.ID, listed, "")
			if err != nil {
				return nil, err
			}
			if len(metas) == 0 {
				break
			}
			pages = append(pages, metas)
			listed += len(metas)
		}
	} else {
		var err error
		if pages, err = s.keptPages(ctx, l.catalogSource()); err != nil {
			return nil, err
		}
	}
	var titles []record
	seen := map[accounts.ID]bool{}
	for _, metas := range pages {
		for _, meta := range metas {
			if len(titles) == most {
				return titles, nil
			}
			// Only the record is kept, which holds no rating: no country
			// needed.
			_, r, err := s.titleItem(l.addon, l.catalog, meta, l.item.ID, "")
			if err != nil || seen[r.ID] {
				continue
			}
			seen[r.ID] = true
			titles = append(titles, r)
		}
	}
	return titles, nil
}

// refreshedCollections lists what the refresh of collection library l
// describes again, from what Polyfin keeps alone, asking no addon: the
// collections of the catalog pages it keeps, up to most, then those
// within them, followed as groupedSources follows them; then the titles
// of the catalogs they group, one of each catalog in turn, as the library
// lists them, among its first most. Only those whose description is kept
// are: a collection without one groups catalogs unknown, and a title never
// described has nothing to read again.
func (s *Service) refreshedCollections(ctx context.Context, v view, l library, most int) ([]record, error) {
	pages, err := s.keptPages(ctx, l.catalogSource())
	if err != nil {
		return nil, err
	}
	type listed struct {
		meta   stremio.Meta
		parent accounts.ID
	}
	var level []listed
	for _, metas := range pages {
		for _, meta := range metas {
			if len(level) < most {
				level = append(level, listed{meta, l.item.ID})
			}
		}
	}
	var refreshed []record
	var sources []source
	described := map[string]bool{}
	grouped := map[catalogKey]bool{}
	for depth := 0; len(level) > 0 && depth < maxNesting; depth++ {
		var within []listed
		for _, entry := range level {
			if entry.meta.ID == "" || described[entry.meta.ID] {
				continue
			}
			described[entry.meta.ID] = true
			meta, ok := s.keptDescription(ctx, l.addon, metaKey{l.addon.addon.ID, "collection", entry.meta.ID}, inDatabase)
			if !ok {
				continue
			}
			preview := entry.meta
			preview.Type = "collection"
			_, r := s.collectionItem(l.addon.addon.ID, preview, entry.parent, l.addon.confined, "")
			refreshed = append(refreshed, r)
			if meta.Collection == nil {
				continue
			}
			for _, ref := range meta.Collection.Sources {
				key := catalogKey{l.addon.addon.ID, ref.Type, ref.CatalogID, ref.Genre}
				if catalog, ok := l.addon.addon.Manifest.Catalog(ref.Type, ref.CatalogID); ok && !grouped[key] {
					grouped[key] = true
					sources = append(sources, source{addon: l.addon, catalog: catalog, genre: ref.Genre, max: l.maxItems})
				}
			}
			for _, sub := range meta.Collection.Items {
				within = append(within, listed{sub, r.ID})
			}
		}
		level = within
	}
	lists := make([][]stremio.Meta, len(sources))
	for i, src := range sources {
		pages, err := s.keptPages(ctx, src)
		if err != nil {
			return nil, err
		}
		lists[i] = slices.Concat(pages...)
	}
	seen := map[accounts.ID]bool{}
	titles := 0
	for i := 0; titles < most; i++ {
		more := false
		for j, src := range sources {
			if i >= len(lists[j]) || titles == most {
				continue
			}
			more = true
			_, r, err := s.titleItem(src.addon, src.catalog, lists[j][i], l.item.ID, "")
			if err != nil || seen[r.ID] {
				continue
			}
			seen[r.ID] = true
			titles++
			if _, ok := s.describedAt(ctx, v, l, r); ok {
				refreshed = append(refreshed, r)
			}
		}
		if !more {
			break
		}
	}
	return refreshed, nil
}

// keptPages reads the pages of src's catalog Polyfin keeps in the
// database, stale ones included, in their order.
func (s *Service) keptPages(ctx context.Context, src source) ([][]stremio.Meta, error) {
	rows, err := s.db.Query(ctx, `SELECT metas FROM catalog_pages
		WHERE addon_id = $1 AND catalog_type = $2 AND catalog_id = $3 AND genre = $4 AND config = $5 AND fetched_at > $6
		ORDER BY skip`, src.addon.addon.ID, src.catalog.Type, src.catalog.ID, src.genre, configOf(src.addon.addon),
		s.now().Add(-s.keptCatalogLife()))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pages [][]stremio.Meta
	for rows.Next() {
		var data []byte
		var metas []stremio.Meta
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &metas); err != nil {
			return nil, err
		}
		pages = append(pages, metas)
	}
	return pages, rows.Err()
}
