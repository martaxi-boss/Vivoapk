package trackers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TraktIDs are the identifiers Trakt gives a movie or a show: IMDb's
// ("tt…"), TMDB's and TVDB's, empty or zero when it has none.
type TraktIDs struct {
	IMDb       string
	TMDB, TVDB int
}

// traktSlug names a title on Trakt: a movie's or a show's slug.
type traktSlug struct {
	show bool
	slug string
}

// traktTitle is what Trakt answered of a slug: the title's identifiers,
// when found.
type traktTitle struct {
	ids   TraktIDs
	found bool
}

const (
	// traktTitleLife is how long Trakt's answer of a slug is kept, found
	// or not: slugs rarely move, and a page looked up again asks nothing.
	traktTitleLife = 24 * time.Hour
	// traktFailureLife is how long a slug Trakt failed to answer for is
	// not asked again: an outage costs one wait.
	traktFailureLife = time.Minute
	// traktTitlesKept bounds the slugs kept, and the failures.
	traktTitlesKept = 10000
)

// errTraktStopped reports a slug asked as the service stops.
var errTraktStopped = errors.New("the tracking services stopped")

// errTraktFailedLately reports a slug Trakt failed to answer for within
// traktFailureLife.
var errTraktFailedLately = errors.New("trakt failed to answer for this title lately")

// TraktLookup reports whether TraktTitle can ask Trakt: the server has a
// Trakt app, whose client ID is all a title's details need.
func (s *Service) TraktLookup() bool {
	return s.settings().TraktClientID != ""
}

// TraktTitle returns the identifiers Trakt gives the show (show set) or
// movie of slug, the last part of its page's address, with the server's
// Trakt app, and whether Trakt knows it. Without a Trakt app it asks
// nothing and finds nothing. Answers are kept traktTitleLife per slug,
// found or not; a failure is kept traktFailureLife and returned.
//
// The request is made once for all the callers of a slug at once, on the
// service's lifetime: it goes on when ctx ends, which returns ctx's
// error, and its answer is kept for the next call; Close stops it and
// waits for it. A caller whose ctx ended already starts no request.
func (s *Service) TraktTitle(ctx context.Context, show bool, slug string) (TraktIDs, bool, error) {
	settings := s.settings()
	if settings.TraktClientID == "" || slug == "" {
		return TraktIDs{}, false, nil
	}
	key := traktSlug{show, slug}
	if kept, ok := s.traktTitles.Get(key); ok {
		return kept.ids, kept.found, nil
	}
	if _, failed := s.traktFailures.Get(key); failed {
		return TraktIDs{}, false, errTraktFailedLately
	}
	if err := ctx.Err(); err != nil {
		return TraktIDs{}, false, err
	}
	kind := "/movies/"
	if show {
		kind = "/shows/"
	}
	answers := s.traktFlight.DoChan(kind+slug, func() (any, error) {
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return nil, errTraktStopped
		}
		s.wg.Add(1)
		s.mu.Unlock()
		defer s.wg.Done()
		title, err := s.askTrakt(s.ctx, kind, slug)
		switch {
		case err != nil && s.ctx.Err() == nil:
			s.traktFailures.Put(key, struct{}{})
		case err == nil:
			s.traktTitles.Put(key, title)
		}
		return title, err
	})
	select {
	case answer := <-answers:
		if answer.Err != nil {
			return TraktIDs{}, false, answer.Err
		}
		title := answer.Val.(traktTitle)
		return title.ids, title.found, nil
	case <-ctx.Done():
		return TraktIDs{}, false, ctx.Err()
	}
}

// askTrakt asks Trakt for the movie or show (kind, "/movies/" or
// "/shows/") of slug.
func (s *Service) askTrakt(ctx context.Context, kind, slug string) (traktTitle, error) {
	r, err := s.api(ctx, Trakt, "", s.settings(), http.MethodGet, kind+url.PathEscape(slug), nil, nil)
	if err != nil {
		return traktTitle{}, err
	}
	switch r.status {
	case http.StatusOK:
	case http.StatusNotFound:
		return traktTitle{}, nil
	default:
		return traktTitle{}, fmt.Errorf("unexpected answer from Trakt: %d", r.status)
	}
	var answer struct {
		IDs struct {
			IMDb string `json:"imdb"`
			TMDB int    `json:"tmdb"`
			TVDB int    `json:"tvdb"`
		} `json:"ids"`
	}
	if err := json.Unmarshal(r.body, &answer); err != nil {
		return traktTitle{}, fmt.Errorf("read Trakt's answer: %w", err)
	}
	ids := TraktIDs{IMDb: strings.TrimSpace(answer.IDs.IMDb), TMDB: max(answer.IDs.TMDB, 0), TVDB: max(answer.IDs.TVDB, 0)}
	// Polyfin keeps no TVDB identifier of movies.
	if kind == "/movies/" {
		ids.TVDB = 0
	}
	return traktTitle{ids: ids, found: true}, nil
}
