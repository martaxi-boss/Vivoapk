package library

import (
	"context"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
)

// A search answers with what its search catalogs found by its deadline,
// not after the slowest of them: an addon that never answers would hold
// every search for its request's 15-second timeout (see stremio.Client).
// The deadline follows the addons' order: it is searchGrace after the
// first search catalog, in that order, to find titles, those before it
// having answered, as their failures and empty pages leave the place to
// the next one. An empty page starts no grace: a fast addon that finds
// nothing would end the search before a slower one that would. Once every
// source before it has answered, it starts searchEmptyWait, and a search
// that ends there, as at its grace, leaves no addon out: one merely
// slower than another would be at every term that only it finds. Behind a
// source that has not answered, it starts searchPatience, so that the
// empty wait never cuts a source ahead in the order. Pages that come
// after the deadline are kept for the next search of the same term (see
// page). A search catalog that held a search for searchPatience or
// searchBound without answering, or whose request timed out, is left out
// of the searches for a while (see lateSearches). Music addons' searches
// follow the same deadline, but for a longer grace (see musicSearchGrace
// and searchedMusic).
//
// Folder matching and the metadata editor (RemoteSearch) still wait for
// every addon: a title left out there would leave a file unmatched, or be
// missing from what an administrator chooses from.
const (
	// searchGrace is how long a search waits for the other searches once
	// the first one in the addons' order found titles. A search page is
	// usually read in a few hundred milliseconds, and addons of about the
	// same speed answer within this grace; a slower one's page is kept
	// and lists its titles at the next search, which an app sends anyway
	// as the term is typed. Past 300 ms an answer no longer feels
	// immediate; peopleGrace is as long.
	searchGrace = 300 * time.Millisecond
	// musicSearchGrace is a music search's grace. Music addons' searches
	// take from half a second to two, and find different songs: with
	// searchGrace, the same search gave other songs the first and the
	// second time, once the slower addons' answers were kept, and missed
	// the first time the songs only they found. As long as the empty
	// wait, it still ends as soon as every addon answered.
	musicSearchGrace = time.Second
	// searchPatience is how long a search waits for the searches ranked
	// before one that answered: a slow addon first in the order holds a
	// search no longer once another addon answered, as long as the grace
	// of earlier versions.
	searchPatience = 3 * time.Second
	// searchEmptyWait is how long a search waits for the searches after
	// one that answered with nothing, every one before it having answered:
	// a search page usually comes within a second, and the search does not
	// wait the patience for each term no addon matches.
	searchEmptyWait = time.Second
	// searchBound is how long a search waits for its searches at most,
	// when none answered: a third less than an addon request's timeout,
	// which an addon that never answers takes whole.
	searchBound = 10 * time.Second
	// lateSearchLife is how long a search catalog or a music addon that
	// missed a search's deadline is left out of the searches, unless one
	// of its answers comes in meanwhile.
	lateSearchLife = 5 * time.Minute
	// emptySearchLife is how long a search's empty page is kept, where
	// pages that list titles are kept searchTTL: an addon may answer
	// nothing while what it reads from fails.
	emptySearchLife = time.Minute
)

// searchCatalog is an addon's search catalog, whatever the term.
type searchCatalog struct {
	addon       accounts.ID
	catalogType string
	catalogID   string
}

// searchCatalogOf is the search catalog of key.
func searchCatalogOf(key pageKey) searchCatalog {
	return searchCatalog{key.addon, key.catalogType, key.catalogID}
}

// lateSearches are the search catalogs left out of the searches, with
// when they are asked again.
type lateSearches struct {
	mu    sync.Mutex
	until map[searchCatalog]time.Time
}

// remember leaves c out of the searches until until, and reports whether
// it was not left out already.
func (l *lateSearches) remember(c searchCatalog, now, until time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.until == nil {
		l.until = map[searchCatalog]time.Time{}
	}
	for kept, end := range l.until {
		if !end.After(now) {
			delete(l.until, kept)
		}
	}
	_, already := l.until[c]
	l.until[c] = until
	return !already
}

// forget asks c again in the searches.
func (l *lateSearches) forget(c searchCatalog) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.until, c)
}

// late reports whether c is left out of the searches at now.
func (l *lateSearches) late(c searchCatalog, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	end, ok := l.until[c]
	return ok && end.After(now)
}

// addon reports whether a search catalog of addon is left out of the
// searches at now.
func (l *lateSearches) addon(addon accounts.ID, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for c, end := range l.until {
		if c.addon == addon && end.After(now) {
			return true
		}
	}
	return false
}

// SearchesLeaveOut reports whether the searches leave out a search
// catalog of the addon id, or the music addon id's search, for now, as it
// did not answer a search in time (see searched and searchedMusic):
// System › Health tells it.
func (s *Service) SearchesLeaveOut(id accounts.ID) bool {
	return s.lateSearches.addon(id, s.now())
}

// skipsSearch reports whether a search leaves src out, as it was late:
// unless it found a page for that term already, kept.
func (s *Service) skipsSearch(src source) bool {
	key := src.key(0)
	if !s.lateSearches.late(searchCatalogOf(key), s.now()) {
		return false
	}
	kept, ok := s.searchPages.Get(key)
	return !ok || len(kept.value) == 0
}

// lateSearch leaves src out of the searches for lateSearchLife, as it
// held a search past its patience or bound, or its request timed out.
func (s *Service) lateSearch(src source) {
	now := s.now()
	if s.lateSearches.remember(searchCatalogOf(src.key(0)), now, now.Add(lateSearchLife)) {
		s.logger.Warn("A search catalog did not answer in time: the searches leave it out for a while",
			"addon", src.addon.addon.LogName(), "catalog", src.catalog.ID, "for", lateSearchLife)
	}
}

// searchAnswer is a search source's answer: its place among the sources
// a search waits for, whether it answered without an error, and whether
// it found anything.
type searchAnswer struct {
	at            int
	answered, hit bool
}

// awaitSearches waits for the answers of n search sources, given in their
// order, until the search's deadline (see above): until each answered;
// grace after the first source in the order found anything, those before
// it having answered; searchPatience after a source found anything, or
// answered with nothing while one before it has not answered;
// searchEmptyWait after one answered with nothing, every one before it
// having answered, whatever is found meanwhile; searchBound at most. So
// the empty wait never cuts a source before the empty answer. A source
// that failed starts no deadline. all reports that every source answered;
// late, a search that ended at its patience or bound, while sources had
// not answered, which the caller leaves out for a while: one that ended
// at its grace or its empty wait leaves none out.
func (s *Service) awaitSearches(ctx context.Context, n int, answers <-chan searchAnswer, grace time.Duration) (all, late bool) {
	answered, hit := make([]bool, n), make([]bool, n)
	// first reports whether the first source in the order to find
	// anything did, those before it having answered.
	first := func() bool {
		for i := range n {
			if hit[i] {
				return true
			}
			if !answered[i] {
				return false
			}
		}
		return false
	}
	// settled reports whether every source before at answered.
	settled := func(at int) bool {
		for i := range at {
			if !answered[i] {
				return false
			}
		}
		return true
	}
	bound := time.NewTimer(s.searchBound)
	defer bound.Stop()
	var graced, patience, empty <-chan time.Time
	for left := n; left > 0; left-- {
		select {
		case a := <-answers:
			answered[a.at], hit[a.at] = true, a.hit
			if graced == nil && first() {
				graced = time.After(grace)
			}
			switch {
			case a.hit || a.answered && !settled(a.at):
				if patience == nil {
					patience = time.After(s.searchPatience)
				}
			case a.answered && empty == nil:
				empty = time.After(s.searchEmptyWait)
			}
		case <-graced:
			return false, false
		case <-empty:
			return false, false
		case <-patience:
			return false, true
		case <-bound.C:
			return false, true
		case <-ctx.Done():
			return false, false
		}
	}
	return true, false
}
