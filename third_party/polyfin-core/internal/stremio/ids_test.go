package stremio

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A description's moviedb_id fills its TMDB identifier, and a series'
// tvdb_id its TVDB one, written as numbers or strings, when neither its
// Stremio identifier nor _tmdbId or _tvdbId gives them. A moviedb_id that
// is not a positive number, or equal to a TVDB identifier, is left out, as
// is a movie's tvdb_id; the fixtures are trimmed from a metadata addon's
// descriptions.
func TestDescriptionsGiveTMDBAndTVDBIdentifiers(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, meta, tmdb, tvdb string
		fromMoviedb            bool
	}{
		{"a movie", `{"id":"tt0120000","imdb_id":"tt0120000","type":"movie","name":"The Quarry Letters","moviedb_id":313}`,
			"313", "", true},
		{"a series", `{"id":"tt0300000","imdb_id":"tt0300000","type":"series","name":"Reef Camp","moviedb_id":14141,"tvdb_id":76767,
			"videos":[{"id":"tt0300000:0:1","season":0,"number":1,"episode":1,"tvdb_id":5555555}]}`, "14141", "76767", true},
		{"identifiers as strings", `{"id":"tt0090000","type":"series","moviedb_id":"616","tvdb_id":"71477"}`, "616", "71477", true},
		{"a TVDB identifier of null", `{"id":"tt6000000","type":"series","name":"Vault Run","moviedb_id":71411,"tvdb_id":null,
			"videos":[{"id":"tt6000000:1:1","season":1,"episode":1,"number":1,"moviedb_id":2626262}]}`, "71411", "", true},
		{"no TVDB identifier", `{"id":"tt0400000","type":"series","moviedb_id":2323}`, "2323", "", true},
		{"a movie's TVDB identifier", `{"id":"tt11000000","type":"movie","moviedb_id":10,"tvdb_id":363636}`, "10", "", true},
		// VEX (1990): its TVDB identifier copied, which names another
		// series on TMDB.
		{"a TVDB identifier copied", `{"id":"tt0100000","imdb_id":"tt0100000","type":"series","name":"VEX","moviedb_id":113311,"tvdb_id":113311}`,
			"", "113311", false},
		{"a TVDB identifier copied from _tvdbId", `{"id":"tt1","type":"series","moviedb_id":"7","_tvdbId":7}`, "", "7", false},
		{"a TVDB identifier copied from the Stremio one", `{"id":"tvdb:8","type":"series","moviedb_id":8,"tvdb_id":9}`, "", "", false},
		{"_tmdbId and _tvdbId win", `{"id":"tt2","type":"series","_tmdbId":"20","_tvdbId":21,"moviedb_id":22,"tvdb_id":23}`,
			"20", "21", false},
		{"a Stremio TMDB identifier wins", `{"id":"tmdb:30","type":"movie","moviedb_id":31}`, "", "", false},
		{"an addon's own mark", `{"id":"tt3","type":"movie","_tmdbId":32,"_tmdbIdFromMoviedb":true}`, "32", "", false},
		{"zero", `{"id":"tt4","type":"series","moviedb_id":0,"tvdb_id":0}`, "", "", false},
		{"negative", `{"id":"tt5","type":"series","moviedb_id":-5,"tvdb_id":"-6"}`, "", "", false},
		{"not numbers", `{"id":"tt6","type":"series","moviedb_id":"abc","tvdb_id":1.5}`, "", "", false},
		{"of another type", `{"id":"tt7","type":"series","moviedb_id":{"id":1},"tvdb_id":[2],"name":"Odd"}`, "", "", false},
	} {
		var meta Meta
		if err := decodeMeta([]byte(c.meta), &meta); err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if string(meta.TmdbID) != c.tmdb || string(meta.TvdbID) != c.tvdb || meta.TmdbFromMoviedb != c.fromMoviedb {
			t.Errorf("%s: TMDB %q, TVDB %q, from moviedb_id %v; want %q, %q, %v", c.name, meta.TmdbID, meta.TvdbID, meta.TmdbFromMoviedb,
				c.tmdb, c.tvdb, c.fromMoviedb)
		}
	}
}

// The identifiers are read from catalogs and descriptions alike, and the
// description Polyfin keeps writes them as _tmdbId and _tvdbId, with the
// mark of where the TMDB one came from, which it reads back.
func TestDescribedIdentifiersAreKept(t *testing.T) {
	t.Parallel()
	addon := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/catalog/movie/top.json":
			_, _ = w.Write([]byte(`{"metas":[{"imdb_id":"tt40000000","id":"tt40000000","name":"Fixation","type":"movie","moviedb_id":1313131}]}`))
		case "/meta/series/tt0300000.json":
			_, _ = w.Write([]byte(`{"meta":{"id":"tt0300000","imdb_id":"tt0300000","type":"series","name":"Reef Camp","moviedb_id":14141,
				"tvdb_id":76767}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer addon.Close()
	client := NewClient("test")
	manifestURL := addon.URL + "/manifest.json"
	metas, err := client.Catalog(t.Context(), manifestURL, "movie", "top", nil, false)
	if err != nil || len(metas) != 1 || metas[0].TmdbID != "1313131" || !metas[0].TmdbFromMoviedb {
		t.Fatalf("catalog: %v %+v", err, metas)
	}
	meta, err := client.Meta(t.Context(), manifestURL, "series", "tt0300000", false)
	if err != nil || meta.TmdbID != "14141" || meta.TvdbID != "76767" || !meta.TmdbFromMoviedb {
		t.Fatalf("meta: %v %+v", err, meta)
	}
	encoded, err := json.Marshal(meta)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"_tmdbId":"14141"`, `"_tvdbId":"76767"`, `"_tmdbIdFromMoviedb":true`} {
		if !strings.Contains(string(encoded), field) {
			t.Errorf("kept as %s, without %s", encoded, field)
		}
	}
	var kept Meta
	if err := json.Unmarshal(encoded, &kept); err != nil || kept.TmdbID != "14141" || kept.TvdbID != "76767" || !kept.TmdbFromMoviedb {
		t.Errorf("read back: %v %+v", err, kept)
	}
}
