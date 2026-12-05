package jellyfin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// searchCatalog is a catalog that takes a search and requires it.
func searchCatalog(catalogType, id string) stremio.Catalog {
	return stremio.Catalog{Type: catalogType, ID: id, Name: id, Extra: []stremio.Extra{{Name: "search", IsRequired: true}}}
}

// installServed serves handler as an addon whose manifest is manifest
// (a Stremio or an Eclipse one), and installs it for the server.
func installServed(t *testing.T, s testServer, manifest any, handler func(w http.ResponseWriter, r *http.Request)) addons.Addon {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" {
			_ = json.NewEncoder(w).Encode(manifest)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	addon, err := s.addons.Install(t.Context(), addons.Shared(), server.URL+"/manifest.json", false)
	if err != nil {
		t.Fatal(err)
	}
	return addon
}

// musicManifest is an Eclipse music addon's manifest, of a search only.
func musicManifest(id string) map[string]any {
	return map[string]any{"id": id, "name": id, "version": "1", "contentType": "music", "resources": []string{"search", "stream"}}
}

// Search hints run their title and music searches together: each addon
// is asked while the other's search is under way, where one after the
// other, the title search would wait for nothing.
func TestSearchHintsRunTheirSearchesTogether(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	titlesAsked, musicAsked := make(chan struct{}), make(chan struct{})
	var titlesOnce, musicOnce sync.Once
	var titlesSawMusic, musicSawTitles atomic.Bool
	// Each waits a moment for the other, as long as the slowest machine
	// needs to start a search; searches one after the other wait it whole.
	const wait = 3 * time.Second
	installServed(t, s, stremio.Manifest{ID: "titles", Name: "Titles", Version: "1", Types: []string{"movie"},
		Resources: []stremio.Resource{{Name: "catalog"}}, Catalogs: []stremio.Catalog{searchCatalog("movie", "find")}},
		func(w http.ResponseWriter, r *http.Request) {
			titlesOnce.Do(func() { close(titlesAsked) })
			select {
			case <-musicAsked:
				titlesSawMusic.Store(true)
			case <-time.After(wait):
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": []stremio.Meta{{ID: "tt9001", Type: "movie", Name: "Lantern Harbor"}}})
		})
	installServed(t, s, musicManifest("tunes"), func(w http.ResponseWriter, r *http.Request) {
		musicOnce.Do(func() { close(musicAsked) })
		select {
		case <-titlesAsked:
			musicSawTitles.Store(true)
		case <-time.After(wait):
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tracks": []any{map[string]any{"id": "t1", "title": "Lantern Song", "artist": "Band"}}})
	})
	s.user("listener", nil)
	token := s.signIn("listener", "tv")
	got := hintNames(hints(t, s, token, "searchTerm=lantern"))
	if !slices.Contains(got, "Movie Lantern Harbor") || !slices.Contains(got, "Audio Lantern Song") {
		t.Errorf("hints: %v", got)
	}
	if !titlesSawMusic.Load() || !musicSawTitles.Load() {
		t.Errorf("the searches ran one after the other: titles saw music %v, music saw titles %v", titlesSawMusic.Load(), musicSawTitles.Load())
	}
}

// In search hints, the movies and series come before the other videos and
// folders an addon of videos finds for the same words, whatever the order
// of its catalogs.
func TestSearchHintsListMoviesBeforeOtherVideos(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	installServed(t, s, stremio.Manifest{ID: "mixed", Name: "Mixed", Version: "1", Types: []string{"movie", "channel"},
		Resources: []stremio.Resource{{Name: "catalog"}}, Catalogs: []stremio.Catalog{searchCatalog("channel", "clips"), searchCatalog("movie", "find")}},
		func(w http.ResponseWriter, r *http.Request) {
			metas := []stremio.Meta{{ID: "tt9001", Type: "movie", Name: "Lantern Harbor"}, {ID: "tt9002", Type: "movie", Name: "Lantern Bay"}}
			if strings.HasPrefix(r.URL.Path, "/catalog/channel/") {
				metas = []stremio.Meta{{ID: "yt:1", Type: "channel", Name: "Lantern clips"}, {ID: "yt:2", Type: "channel", Name: "Lantern live"}}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": metas})
		})
	s.user("viewer", nil)
	token := s.signIn("viewer", "tv")
	got := hintNames(hints(t, s, token, "searchTerm=lantern"))
	if len(got) != 4 || got[0] != "Movie Lantern Harbor" || got[1] != "Movie Lantern Bay" {
		t.Errorf("hints: %v", got)
	}
}

// Artists found by a search keep the music addon's order, ranked by how
// their name matches the term: the name searched first, then the names
// that start with it, then the others; listed, artists are sorted by
// name.
func TestFoundArtistsKeepTheAddonsOrder(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	installServed(t, s, musicManifest("tunes"), func(w http.ResponseWriter, r *http.Request) {
		// Lantern, Lanterns Fall and Lantern Way each rank before the
		// names the addon lists ahead of them.
		artists := []map[string]string{{"id": "z", "name": "Zed Lantern"}, {"id": "f", "name": "Lanterns Fall"},
			{"id": "w", "name": "Lantern Way"}, {"id": "l", "name": "Lantern"}, {"id": "a", "name": "Alpha Lantern"}}
		_ = json.NewEncoder(w).Encode(map[string]any{"artists": artists})
	})
	s.user("listener", nil)
	token := s.signIn("listener", "web")
	var found QueryResult
	if status := s.get(t, "/Artists?searchTerm=lantern", token, &found); status != http.StatusOK {
		t.Fatalf("/Artists: %d", status)
	}
	var names []string
	for _, item := range found.Items {
		names = append(names, item.Name)
	}
	if want := []string{"Lantern", "Lanterns Fall", "Lantern Way", "Zed Lantern", "Alpha Lantern"}; !slices.Equal(names, want) {
		t.Errorf("artists %v, want %v", names, want)
	}
}

// A studio search, which jellyfin-web's search page sends with every term
// and waits for, asks no addon for a catalog page: it answers from the
// pages kept.
func TestAStudioSearchAsksNoAddon(t *testing.T) {
	t.Parallel()
	s := newTestServer(t, 10)
	var pages atomic.Int32
	addon := installServed(t, s, stremio.Manifest{ID: "films", Name: "Films", Version: "1", Types: []string{"movie"},
		Resources: []stremio.Resource{{Name: "catalog"}}, Catalogs: []stremio.Catalog{{Type: "movie", ID: "top", Name: "Top"}}},
		func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/catalog/") {
				pages.Add(1)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": []stremio.Meta{{ID: "tt9001", Type: "movie", Name: "Lantern Harbor"}}})
		})
	if _, err := s.addons.SetLibraries(t.Context(), addons.Shared(), []addons.LibraryChoice{{AddonID: addon.ID, CatalogType: "movie", CatalogID: "top"}}); err != nil {
		t.Fatal(err)
	}
	s.user("viewer", nil)
	token := s.signIn("viewer", "web")
	if status := s.get(t, "/Studios?searchTerm=north", token, nil); status != http.StatusOK {
		t.Fatalf("/Studios search: %d", status)
	}
	if got := pages.Load(); got != 0 {
		t.Errorf("a studio search asked %d catalog pages", got)
	}
	if status := s.get(t, "/Studios", token, nil); status != http.StatusOK || pages.Load() == 0 {
		t.Errorf("/Studios: %d, %d catalog pages asked", status, pages.Load())
	}
}
