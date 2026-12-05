package library

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/stremio"
)

// The descriptions of a metadata addon that gives TMDB's and TVDB's
// identifiers as moviedb_id and tvdb_id, trimmed: a movie, a series, and
// "VEX" (1990), whose moviedb_id is its TVDB identifier copied.
const (
	quarryDescribed   = `{"id":"tt0120000","imdb_id":"tt0120000","type":"movie","name":"The Quarry Letters","moviedb_id":313}`
	reefCampDescribed = `{"id":"tt0300000","imdb_id":"tt0300000","type":"series","name":"Reef Camp","moviedb_id":14141,"tvdb_id":76767}`
	vexDescribed      = `{"id":"tt0100000","imdb_id":"tt0100000","type":"series","name":"VEX","moviedb_id":113311,"tvdb_id":113311}`
)

// described decodes descriptions as Polyfin reads an addon's catalog.
func described(t *testing.T, metas ...string) []stremio.Meta {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"metas":[`+strings.Join(metas, ",")+`]}`)
	}))
	defer server.Close()
	decoded, err := stremio.NewClient("test").Catalog(t.Context(), server.URL+"/manifest.json", "movie", "top", nil, false)
	if err != nil || len(decoded) != len(metas) {
		t.Fatalf("%v %+v", err, decoded)
	}
	return decoded
}

// savedTitles saves the movies and series of metas as listed.
func savedTitles(t *testing.T, e env, metas ...stremio.Meta) {
	t.Helper()
	for _, meta := range metas {
		kind := Kind(meta.Type)
		if err := e.service.save(t.Context(), []record{{ID: itemID(titleKey(kind, meta.ID)), Key: titleKey(kind, meta.ID), Kind: kind,
			Meta: &meta}}); err != nil {
			t.Fatal(err)
		}
	}
}

// A title's provider identifiers include those its description gives as
// moviedb_id and tvdb_id, but VEX's moviedb_id, its TVDB identifier.
func TestProviderIDsOfDescribedIdentifiers(t *testing.T) {
	t.Parallel()
	metas := described(t, quarryDescribed, reefCampDescribed, vexDescribed)
	for i, want := range []string{"map[Imdb:tt0120000 Tmdb:313]", "map[Imdb:tt0300000 Tmdb:14141 Tvdb:76767]", "map[Imdb:tt0100000 Tvdb:113311]"} {
		if got := fmt.Sprint(sourceIDs(metas[i])); got != want {
			t.Errorf("%s: %s, want %s", metas[i].Name, got, want)
		}
	}
}

// A ref by TMDB or TVDB only, as PublicMetaDB names titles, finds the
// title listed whose description gives that identifier as moviedb_id or
// tvdb_id, from the database's lookups; VEX's moviedb_id is not one.
func TestResolveFindsTitlesByDescribedIdentifiers(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	savedTitles(t, e, described(t, quarryDescribed, reefCampDescribed, vexDescribed)...)
	refs := []TitleRef{{TMDB: 313}, {Series: true, TMDB: 14141}, {Series: true, TVDB: 76767}, {Series: true, TMDB: 113311},
		{Series: true, TVDB: 113311}}
	want := []string{"movie|tt0120000", "series|tt0300000", "series|tt0300000", "", "series|tt0100000"}
	titles, err := e.service.knownTitles(t.Context(), refs[:1])
	if err != nil || len(titles) != 1 || titles[0].stremioID != "tt0120000" || titles[0].tmdb != "313" {
		t.Errorf("known by TMDB: %+v %v", titles, err)
	}
	got, err := e.service.Resolve(t.Context(), refs)
	if err != nil {
		t.Fatal(err)
	}
	for i, ref := range refs {
		switch {
		case want[i] == "" && len(got[i]) != 0:
			t.Errorf("%+v: %+v, want none", ref, got[i])
		case want[i] != "" && (len(got[i]) != 1 || got[i][0].ID != itemID(want[i])):
			t.Errorf("%+v: %+v, want %s", ref, got[i], want[i])
		}
	}
}

// A ref that names an IMDb identifier finds no title listed with another
// one, whatever TMDB or TVDB identifier its description gives: VEX, which
// an addon describes with another series' TMDB identifier, is not marked
// for that series. A ref without an IMDb identifier, or a title without
// one, still matches by TMDB.
func TestResolveTakesNoTitleOfAnotherIMDbIdentifier(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	savedTitles(t, e, stremio.Meta{ID: "tt0100000", Type: "series", Name: "VEX", ImdbID: "tt0100000", TmdbID: "113311"},
		stremio.Meta{ID: "kitsu:2", Type: "series", Name: "Own identifiers", TmdbID: "40"},
		stremio.Meta{ID: "tt0000041", Type: "movie", Name: "Listed by IMDb", TmdbID: "41"})
	for _, c := range []struct {
		ref  TitleRef
		want []string
	}{
		// First, as a ref of a title not listed records it, with the
		// TMDB identifier of the ref.
		{TitleRef{Series: true, TMDB: 113311}, []string{"series|tt0100000"}},
		{TitleRef{Series: true, IMDb: "tt0000113", TMDB: 113311}, []string{"series|tt0000113"}},
		{TitleRef{Series: true, IMDb: "tt0100000", TMDB: 19191}, []string{"series|tt0100000"}},
		{TitleRef{Series: true, IMDb: "tt0000040", TMDB: 40}, []string{"series|kitsu:2"}},
		// The Stremio identifier is the title's IMDb one.
		{TitleRef{IMDb: "tt0000042", TMDB: 41}, []string{"movie|tt0000042"}},
	} {
		got, err := e.service.Resolve(t.Context(), []TitleRef{c.ref})
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, target := range got[0] {
			for _, id := range c.want {
				if target.ID == itemID(id) {
					ids = append(ids, id)
				}
			}
		}
		if len(got[0]) != len(c.want) || len(ids) != len(c.want) {
			t.Errorf("%+v: %+v, want %v", c.ref, got[0], c.want)
		}
	}
}

// A numbering tells whether a source told it: not for a series nothing
// numbers as TMDB does, which keeps its numbers, but for one whose
// numbering was kept, or which Polyfin names by its TMDB identifier.
func TestNumberingsTellTheirSource(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	listSeries(t, e, "tt0300000", weekly(1, 2, "2001-01-01"))
	savedTitles(t, e, stremio.Meta{ID: "tmdb:1377", Type: "series", Name: "By TMDB"})
	sourced := func(series string) bool {
		t.Helper()
		numbering, err := e.service.TMDBNumbering(t.Context(), itemID(titleKey(KindSeries, series)))
		if err != nil {
			t.Fatal(err)
		}
		return numbering.Sourced()
	}
	if sourced("tt0300000") || (EpisodeNumbering{}).Sourced() {
		t.Error("a numbering without a source tells one")
	}
	if !sourced("tmdb:1377") {
		t.Error("a series named by TMDB tells no source")
	}
	if _, err := e.service.db.Exec(t.Context(), `INSERT INTO episode_alignments (series, tmdb_id, episodes, places, asked_at)
		VALUES ('tt0300000', 14141, 2, 'null', now())`); err != nil {
		t.Fatal(err)
	}
	if !sourced("tt0300000") {
		t.Error("a kept numbering tells no source")
	}
}
