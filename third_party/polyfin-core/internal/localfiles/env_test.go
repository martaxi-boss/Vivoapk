package localfiles

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/testdb/migrated"
)

type env struct {
	t       *testing.T
	pool    *pgxpool.Pool
	service *Service
	addons  *addons.Store
	library *library.Service
	titles  *countedTitles
	users   *accounts.Store
}

// countedTitles counts the searches the service asks the library for.
type countedTitles struct {
	*library.Service
	searches atomic.Int32
}

func (c *countedTitles) RemoteSearch(ctx context.Context, kind library.Kind, name string, limit int) ([]library.RemoteResult, error) {
	c.searches.Add(1)
	return c.Service.RemoteSearch(ctx, kind, name, limit)
}

// metaTitles are the titles the fake metadata addon knows, public-domain
// ones.
var metaTitles = []stremio.Meta{
	{ID: "tt0063350", Type: "movie", Name: "Night of the Living Dead", Year: "1968", Poster: "https://images.example/notld.jpg"},
	{ID: "tt0110000", Type: "movie", Name: "Night of the Living Dead", Year: "1991"},
	{ID: "tt0013442", Type: "movie", Name: "Nosferatu", Year: "1922"},
	{ID: "tt0017925", Type: "movie", Name: "The General", Year: "1926"},
	{ID: "tt0015864", Type: "movie", Name: "The Gold Rush", Year: "1925", TmdbID: "962"},
	{ID: "tt0040000", Type: "series", Name: "The Prairie Ranger", Year: "1949–1957"},
	{ID: "tt0050000", Type: "series", Name: "The Canyon Kid", Year: "1950–1956", Videos: []stremio.Video{
		{ID: "tt0050000:0:1", Title: "Behind the Scenes", Season: 0, Episode: 1, Released: "1950-01-01T00:00:00.000Z"},
		{ID: "tt0050000:1:1", Title: "The Gray Rider", Season: 1, Episode: 1, Released: "1950-09-05T00:00:00.000Z"},
		{ID: "tt0050000:1:2", Title: "Return Trip", Season: 1, Episode: 2, Released: "1950-09-12T00:00:00.000Z"},
		{ID: "tt0050000:1:3", Title: "False Coins", Season: 1, Episode: 3, Released: "1950-09-19T00:00:00.000Z"},
		{ID: "tt0050000:2:1", Title: "The Fake Marshal", Season: 2, Episode: 1, Released: "1951-09-04T00:00:00.000Z"},
		{ID: "tt0050000:2:2", Title: "Dry Creek", Season: 2, Episode: 2, Released: "1951-09-11T00:00:00.000Z"},
	}},
}

// metaAddon is a metadata addon: searchable movie and series catalogs and
// the descriptions of metaTitles.
func newMetaAddon(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.EscapedPath()
		switch {
		case path == "/manifest.json":
			search := []stremio.Extra{{Name: "search"}}
			_ = json.NewEncoder(w).Encode(stremio.Manifest{ID: "meta", Name: "Meta", Version: "1", Types: []string{"movie", "series"},
				IDPrefixes: []string{"tt"}, Resources: []stremio.Resource{{Name: "catalog"}, {Name: "meta"}},
				Catalogs: []stremio.Catalog{{Type: "movie", ID: "top", Name: "Top", Extra: search}, {Type: "series", ID: "top", Name: "Top", Extra: search}}})
		case strings.HasPrefix(path, "/catalog/"):
			rest := strings.TrimSuffix(strings.TrimPrefix(path, "/catalog/"), ".json")
			typ, query, _ := strings.Cut(rest, "/top/search=")
			term, _ := url.PathUnescape(query)
			metas := []stremio.Meta{}
			for _, meta := range metaTitles {
				if meta.Type == typ && term != "" && strings.Contains(strings.ToLower(meta.Name), strings.ToLower(term)) {
					metas = append(metas, meta)
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"metas": metas})
		case strings.HasPrefix(path, "/meta/"):
			id := strings.TrimSuffix(path[strings.LastIndex(path, "/")+1:], ".json")
			for _, meta := range metaTitles {
				if meta.ID == id {
					_ = json.NewEncoder(w).Encode(map[string]any{"meta": meta})
					return
				}
			}
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL + "/manifest.json"
}

func newEnv(t *testing.T) env {
	t.Helper()
	return newEnvWith(t, newMetaAddon(t))
}

// newEnvWith is an environment whose server addons are those of
// manifests, installed in their order.
func newEnvWith(t *testing.T, manifests ...string) env {
	t.Helper()
	return newEnvLogged(t, slog.New(slog.NewTextHandler(io.Discard, nil)), manifests...)
}

// newEnvLogged is newEnvWith whose service logs to logger.
func newEnvLogged(t *testing.T, logger *slog.Logger, manifests ...string) env {
	t.Helper()
	pool := migrated.New(t)
	users, err := accounts.Open(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	client := stremio.NewClient("test")
	store := addons.New(pool, client)
	lib := library.New(pool, store, client, logger, users.Settings)
	for _, manifest := range manifests {
		if _, err := store.Install(t.Context(), addons.Shared(), manifest, false); err != nil {
			t.Fatal(err)
		}
	}
	titles := &countedTitles{Service: lib}
	service := New(pool, store, titles, logger, users.Settings, nil)
	t.Cleanup(service.Close)
	service.UseFiles("http://files.example/", "http://inputs.example/")
	lib.UseLocal(service)
	return env{t: t, pool: pool, service: service, addons: store, library: lib, titles: titles, users: users}
}

// folder adds a folder of kind at a new temporary path holding files, each
// as many bytes as its value, and waits for its first scan.
func (e env) folder(kind string, files map[string]int) (addons.Addon, string) {
	e.t.Helper()
	dir := e.t.TempDir()
	for rel, size := range files {
		write(e.t, filepath.Join(dir, rel), size)
	}
	addon, err := e.service.Add(e.t.Context(), NewFolder{Name: "Shelf", Path: dir, Kind: kind})
	if err != nil {
		e.t.Fatal(err)
	}
	e.idle(addon.ID)
	return addon, dir
}

// idle waits for the scans of a folder under way to end, however long
// they take: a search an addon fails is tried again seconds later (see
// serverWaits), and the tests running beside a scan slow it further. A
// scan that never ends is left to the test binary's timeout, whose
// report shows where it stands.
func (e env) idle(id accounts.ID) {
	for {
		e.service.mu.Lock()
		current, busy := e.service.running[id]
		e.service.mu.Unlock()
		if !busy {
			return
		}
		<-current.done
	}
}

// files reads a folder's files: by path, the title matched or the reason.
func (e env) files(id accounts.ID) map[string]string {
	e.t.Helper()
	rows, err := e.pool.Query(e.t.Context(), "SELECT path, coalesce(stremio_id, 'unmatched: ' || reason) FROM local_files WHERE addon_id = $1", id)
	if err != nil {
		e.t.Fatal(err)
	}
	result := map[string]string{}
	for rows.Next() {
		var rel, title string
		if err := rows.Scan(&rel, &title); err != nil {
			e.t.Fatal(err)
		}
		result[rel] = title
	}
	return result
}

// write makes a file of size bytes at path, its folders too.
func write(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}
