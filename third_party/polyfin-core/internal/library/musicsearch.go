package library

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/eclipse"
)

// Music addons' searches follow the title searches' deadline, with a
// longer grace (see searchdeadline.go): a search answers with what the
// music addons found by then, not after the slowest of them, which held
// every search that includes music for its request's 15-second timeout,
// and jellyfin-web's search page twice over. A search the addon answers
// later is kept for the next search of the term (searchTTL), and a music
// addon that held a search past its patience or bound, or whose request
// timed out, is left out of the searches for a while, as a search catalog
// is: System › Health tells it. A search no request waits for any more,
// as an app gave up on it for a longer term, is stopped, and terms
// shorter than minMusicTerm are not asked of music addons at all (see
// shortTerm): an app searching as the user types would ask each addon for
// every letter.

// minMusicTerm is the fewest characters a term music addons are asked to
// search has. Local music folders, read from the database, search any.
const minMusicTerm = 2

// shortTerm reports whether term is too short to ask music addons: fewer
// than minMusicTerm characters, but a single character of a script
// written without spaces (see unspaced), which is often a whole word or
// name, not the first keystroke of one.
func shortTerm(term string) bool {
	term = strings.TrimSpace(term)
	if utf8.RuneCountInString(term) >= minMusicTerm {
		return false
	}
	r, _ := utf8.DecodeRuneInString(term)
	return !unspaced(r)
}

// searchedMusic searches term with the music addons of entries, together,
// and returns what each found by the search's deadline (see
// awaitSearches), in the order of entries: nothing for an addon that had
// not answered, that failed, or that the search left out. The searches
// still under way then go on, and their answers are kept for the next
// search, unless ctx ended first: an app that gives up stops them (see
// musicSearchFlights). The addons that held the search past its patience
// or its bound are left out of the searches for a while.
func (s *Service) searchedMusic(ctx context.Context, entries []installed, term string) []eclipse.Results {
	results := make([]eclipse.Results, len(entries))
	short := shortTerm(term)
	var asked []int
	for i, entry := range entries {
		if s.localMusic(entry) || !short && !s.skipsMusicSearch(entry, term) {
			asked = append(asked, i)
		}
	}
	if len(asked) == 0 {
		return results
	}
	// wait ends with ctx while the search waits; once it answered, the
	// searches under way are waited for still, so that they are kept.
	wait, stop := context.WithCancel(context.WithoutCancel(ctx))
	unwatch := context.AfterFunc(ctx, stop)
	var mu sync.Mutex
	answered := make([]bool, len(asked))
	answers := make(chan searchAnswer, len(asked))
	var all sync.WaitGroup
	for at, i := range asked {
		entry := entries[i]
		all.Go(func() {
			found, err := s.musicSearch(wait, entry, term)
			// An app that stops waiting cancels ctx: nothing failed.
			if err != nil && wait.Err() == nil {
				s.logger.Warn("A music addon could not search", "addon", entry.addon.LogName(), "error", err)
			}
			mu.Lock()
			results[i], answered[at] = found, true
			mu.Unlock()
			answers <- searchAnswer{at: at, answered: err == nil, hit: err == nil && musicFound(found)}
		})
	}
	go func() {
		all.Wait()
		stop()
	}()
	_, late := s.awaitSearches(ctx, len(asked), answers, s.musicGrace)
	// Once the search answered, the watch on ctx is undone, so that the
	// searches under way go on. Undoing it may come before the watch ran
	// for an app that gave up: that app stops them all the same.
	unwatch()
	if ctx.Err() != nil {
		stop()
	}
	mu.Lock()
	defer mu.Unlock()
	if late && ctx.Err() == nil {
		for at, i := range asked {
			if !answered[at] && !s.localMusic(entries[i]) {
				s.lateMusicSearch(entries[i])
			}
		}
	}
	return slices.Clone(results)
}

// musicFound reports whether a search found anything.
func musicFound(r eclipse.Results) bool {
	return len(r.Tracks) > 0 || len(r.Albums) > 0 || len(r.Artists) > 0 || len(r.Playlists) > 0
}

// musicSearch looks term up with entry's search: a local music folder
// reads its scans; an addon's answer is kept searchTTL, and the requests
// that need it at once share one request to the addon (see
// musicSearchFlights), which waits for a place among those under way to
// it. A search that answers asks the addon again in the searches; one that
// timed out leaves it out for a while (see lateMusicSearch).
func (s *Service) musicSearch(ctx context.Context, entry installed, term string) (eclipse.Results, error) {
	if s.localMusic(entry) {
		return s.local.MusicSearch(ctx, entry.addon.ID, term)
	}
	key := entry.musicKey("search", musicName(term), 0)
	if kept, ok := s.musicCache.searches.answers.Get(key); ok {
		return kept.value, nil
	}
	return s.musicSearches.join(ctx, s, key, func(ctx context.Context) (eclipse.Results, error) {
		release, err := s.musicCache.fetches.acquire(ctx, key.addon)
		if err != nil {
			return eclipse.Results{}, err
		}
		defer release()
		results, err := s.music.Search(ctx, entry.eclipseAddon(), term)
		switch {
		case err == nil:
			s.musicCache.searches.answers.Put(key, answered[eclipse.Results]{value: results, at: s.now()})
			s.lateSearches.forget(musicSearchCatalog(entry.addon.ID))
		case errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil:
			s.lateMusicSearch(entry)
		}
		return results, failedAt(entry, "", err)
	})
}

// musicSearchCatalog stands for a music addon's search among the search
// catalogs left out (see lateSearches).
func musicSearchCatalog(addon accounts.ID) searchCatalog {
	return searchCatalog{addon: addon, catalogType: "music", catalogID: "search"}
}

// skipsMusicSearch reports whether a search leaves entry out, as it was
// late: unless it found something for term already, kept.
func (s *Service) skipsMusicSearch(entry installed, term string) bool {
	if !s.lateSearches.late(musicSearchCatalog(entry.addon.ID), s.now()) {
		return false
	}
	kept, ok := s.musicCache.searches.answers.Get(entry.musicKey("search", musicName(term), 0))
	return !ok || !musicFound(kept.value)
}

// lateMusicSearch leaves entry out of the searches for lateSearchLife, as
// it held a search past its patience or bound, or its request timed out.
func (s *Service) lateMusicSearch(entry installed) {
	now := s.now()
	if s.lateSearches.remember(musicSearchCatalog(entry.addon.ID), now, now.Add(lateSearchLife)) {
		s.logger.Warn("A music addon's search did not answer in time: the searches leave it out for a while",
			"addon", entry.addon.LogName(), "for", lateSearchLife)
	}
}

// musicSearchFlights are the music searches under way, each shared by the
// requests that wait for it at once, and stopped once none does: an app
// that gives up on a term, as jellyfin-web does for each longer one typed,
// no longer has the addon asked. A request that stops waiting only as
// its search's deadline passed keeps waiting in the background (see
// searchedMusic), so that the answer is kept.
type musicSearchFlights struct {
	mu      sync.Mutex
	flights map[musicKey]*musicSearchFlight
}

// musicSearchFlight is a search under way: closed done once it answered,
// with its answer, the requests waiting for it, and what stops it.
type musicSearchFlight struct {
	done    chan struct{}
	value   eclipse.Results
	err     error
	waiters int
	cancel  context.CancelFunc
}

// join waits for the search of key, starting it with fetch unless it runs
// already, on a context of its own that the server stopping ends (see
// detached), and that the last request waiting for it giving up does.
func (f *musicSearchFlights) join(ctx context.Context, s *Service, key musicKey,
	fetch func(context.Context) (eclipse.Results, error)) (eclipse.Results, error) {
	if err := ctx.Err(); err != nil {
		return eclipse.Results{}, err
	}
	f.mu.Lock()
	flight, ok := f.flights[key]
	if !ok {
		run, cancel := s.detached(ctx)
		flight = &musicSearchFlight{done: make(chan struct{}), cancel: cancel}
		if f.flights == nil {
			f.flights = map[musicKey]*musicSearchFlight{}
		}
		f.flights[key] = flight
		go func() {
			defer cancel()
			value, err := func() (value eclipse.Results, err error) {
				defer func() {
					if cause := recover(); cause != nil {
						s.logger.Error("A music search ended on a panic", "panic", fmt.Sprint(cause), "stack", string(debug.Stack()))
						err = fmt.Errorf("%w: %v", errSharedPanicked, cause)
					}
				}()
				return fetch(run)
			}()
			f.mu.Lock()
			if f.flights[key] == flight {
				delete(f.flights, key)
			}
			flight.value, flight.err = value, err
			f.mu.Unlock()
			close(flight.done)
		}()
	}
	flight.waiters++
	f.mu.Unlock()
	select {
	case <-flight.done:
		return flight.value, flight.err
	case <-ctx.Done():
	}
	f.mu.Lock()
	flight.waiters--
	if flight.waiters == 0 {
		flight.cancel()
		// A request that comes meanwhile asks again.
		if f.flights[key] == flight {
			delete(f.flights, key)
		}
	}
	f.mu.Unlock()
	return eclipse.Results{}, ctx.Err()
}
