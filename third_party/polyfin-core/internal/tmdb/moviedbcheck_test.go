package tmdb

import (
	"errors"
	"testing"
)

// The IMDb identifier of a title tells a title TMDB does not know
// (ErrNotFound) from one it knows without an IMDb identifier (empty, no
// error), and gives the identifier when TMDB has one.
func TestIMDbIDTellsAnUnknownTitleFromOneWithoutAnIMDbID(t *testing.T) {
	t.Parallel()
	fake := newFakeTMDB(t, map[string]any{
		"/3/tv/19191/external_ids":  map[string]any{"imdb_id": "tt0100000"},
		"/3/tv/113311/external_ids": map[string]any{"imdb_id": nil},
	})
	c := New(fake.URL+"/3", Images, "test", keyed("k3y"))
	ctx := t.Context()
	if id, err := c.IMDbID(ctx, TV, 19191); err != nil || id != "tt0100000" {
		t.Errorf("19191: %q, %v; want tt0100000", id, err)
	}
	if id, err := c.IMDbID(ctx, TV, 113311); err != nil || id != "" {
		t.Errorf("113311: %q, %v; want no identifier and no error", id, err)
	}
	if id, err := c.IMDbID(ctx, TV, 505050); !errors.Is(err, ErrNotFound) {
		t.Errorf("505050: %q, %v; want ErrNotFound", id, err)
	}
}

// The year of a title is that of its release date for a movie and of its
// first air date for a series, 0 without a date, ErrNotFound for a title
// TMDB does not know; the studios read after it come from the same answer,
// with no second request.
func TestTitleYearReadsTheDetailsStudiosShare(t *testing.T) {
	t.Parallel()
	fake := newFakeTMDB(t, map[string]any{
		"/3/tv/19191":    map[string]any{"first_air_date": "1990-11-18", "release_date": "2001-01-01", "networks": []any{map[string]any{"name": "ABC"}}},
		"/3/movie/603":   map[string]any{"release_date": "1999-03-30", "first_air_date": "2005-01-01"},
		"/3/tv/100100":   map[string]any{"first_air_date": ""},
		"/3/movie/12345": map[string]any{},
	})
	c := New(fake.URL+"/3", Images, "test", keyed("k3y"))
	ctx := t.Context()
	for _, tc := range []struct {
		kind Kind
		id   int
		want int
	}{{TV, 19191, 1990}, {Movie, 603, 1999}, {TV, 100100, 0}, {Movie, 12345, 0}} {
		if year, err := c.TitleYear(ctx, tc.kind, tc.id); err != nil || year != tc.want {
			t.Errorf("%s %d: %d, %v; want %d", tc.kind, tc.id, year, err, tc.want)
		}
	}
	if _, err := c.TitleYear(ctx, TV, 505050); !errors.Is(err, ErrNotFound) {
		t.Errorf("505050: %v, want ErrNotFound", err)
	}
	studios, err := c.Studios(ctx, TV, "19191")
	if err != nil || len(studios) != 1 || studios[0] != "ABC" {
		t.Errorf("studios: %v, %v; want [ABC]", studios, err)
	}
	if _, err := c.MovieCollection(ctx, "603"); err != nil {
		t.Errorf("collection: %v", err)
	}
	for _, path := range []string{"/3/tv/19191", "/3/movie/603"} {
		if n := fake.asked(path); n != 1 {
			t.Errorf("%s asked %d times, want once", path, n)
		}
	}
}

// One answer of TMDB's find by IMDb identifier gives both the movie and
// the series, and finding either kind afterwards asks TMDB nothing more.
func TestFoundByIMDbGivesBothKindsFromOneAnswer(t *testing.T) {
	t.Parallel()
	fake := newFakeTMDB(t, map[string]any{
		"/3/find/tt0100000": map[string]any{
			"movie_results": []any{map[string]any{"id": 9000}},
			"tv_results":    []any{map[string]any{"id": 19191}},
		},
	})
	c := New(fake.URL+"/3", Images, "test", keyed("k3y"))
	ctx := t.Context()
	found, err := c.FoundByIMDb(ctx, "tt0100000")
	if err != nil || found != (Found{Movie: 9000, TV: 19191}) {
		t.Fatalf("found %+v, %v; want movie 9000 and series 19191", found, err)
	}
	if id, err := c.FindByIMDb(ctx, TV, "tt0100000"); err != nil || id != "19191" {
		t.Errorf("series: %q, %v; want 19191", id, err)
	}
	if id, err := c.FindByIMDb(ctx, Movie, "tt0100000"); err != nil || id != "9000" {
		t.Errorf("movie: %q, %v; want 9000", id, err)
	}
	if n := fake.asked("/3/find/tt0100000"); n != 1 {
		t.Errorf("find asked %d times, want once", n)
	}
}

// TMDB's find gives the episode an IMDb or TVDB identifier of its own
// names: its series' TMDB identifier and TMDB's numbers of it.
func TestFoundGivesTheEpisodeOfItsOwnIdentifier(t *testing.T) {
	t.Parallel()
	episode := map[string]any{"movie_results": []any{}, "tv_results": []any{},
		"tv_episode_results": []any{map[string]any{"id": 62085, "show_id": 1366, "season_number": 1, "episode_number": 1}}}
	fake := newFakeTMDB(t, map[string]any{"/3/find/tt0960000": episode, "/3/find/343434": episode})
	c := New(fake.URL+"/3", Images, "test", keyed("k3y"))
	want := Found{Episode: FoundEpisode{Series: 1366, Season: 1, Number: 1}}
	if found, err := c.FoundByIMDb(t.Context(), "tt0960000"); err != nil || found != want {
		t.Errorf("by IMDb: %+v, %v; want %+v", found, err, want)
	}
	if found, err := c.FoundByTVDB(t.Context(), "343434"); err != nil || found != want {
		t.Errorf("by TVDB: %+v, %v; want %+v", found, err, want)
	}
}
