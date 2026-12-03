package database

import (
	"encoding/json"
	"io/fs"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/testdb"
)

// before0300 is an empty database migrated up to 0299.
func before0300(t *testing.T) (*pgxpool.Pool, []migration, string) {
	t.Helper()
	files, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations(files)
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(migrations, func(m migration) bool { return m.name == "music_borrowed_artwork" })
	pool := testdb.Empty(t)
	if err := migrate(t.Context(), pool, migrations[:at]); err != nil {
		t.Fatal(err)
	}
	return pool, migrations, migrations[at].sql
}

func musicAddon(t *testing.T, pool *pgxpool.Pool, kind string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(t.Context(), `INSERT INTO addons (kind, manifest_url, manifest, position) VALUES ($1, 'https://'||gen_random_uuid()||'.example/', '{}', 1)
		RETURNING id`, kind).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func musicItemRow(t *testing.T, pool *pgxpool.Pool, key, kind, addon, music string, extra string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `INSERT INTO items (id, key, kind, data, updated_at) VALUES (md5($1)::uuid, $1, $2, jsonb_build_object(
		'addon', to_jsonb(array(SELECT get_byte(decode(replace($3, '-', ''), 'hex'), i) FROM generate_series(0, 15) i)),
		'music', $4::jsonb) || $5::jsonb, '2020-01-02 03:04:05+00')`, key, kind, addon, music, extra); err != nil {
		t.Fatal(err)
	}
}

func musicItemData(t *testing.T, pool *pgxpool.Pool, key string) (map[string]any, time.Time) {
	t.Helper()
	var raw []byte
	var updated time.Time
	if err := pool.QueryRow(t.Context(), "SELECT data, updated_at FROM items WHERE key = $1", key).Scan(&raw, &updated); err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	return data, updated
}

// Every other key of a migrated row stays, its updated_at too, and a
// second run changes nothing.
func TestMusicBorrowedArtworkMigrationKeepsTheRestAndRunsOnce(t *testing.T) {
	t.Parallel()
	pool, migrations, sql := before0300(t)
	eclipse := musicAddon(t, pool, "eclipse")
	var addonHex string
	if err := pool.QueryRow(t.Context(), "SELECT replace($1, '-', '')", eclipse).Scan(&addonHex); err != nil {
		t.Fatal(err)
	}
	key := "album|" + addonHex + "|~ada fenn\x1fkeys"
	musicItemRow(t, pool, key, "album", eclipse, `{"type": "album", "title": "Keys", "artist": "Ada Fenn", "artists": ["Ada Fenn", "Bo"],
		"artwork": "https://art.example/k.png", "overview": "Words.", "genres": ["Folk"], "resolved": "r1", "count": 3, "year": 2020, "content": "music",
		"explicit": false, "gain": -6.5}`, `{"parent": [1,2,3], "confined": true, "rating": "PG", "added": "2020-01-01T00:00:00Z"}`)
	musicItemRow(t, pool, "track|"+addonHex+"|kt", "track", eclipse, `{"type": "track", "id": "kt", "title": "Key One", "artist": "Ada Fenn",
		"album": "Keys", "artwork": "https://art.example/k.png"}`, `{}`)
	before, updatedBefore := musicItemData(t, pool, key)
	if err := migrate(t.Context(), pool, migrations); err != nil {
		t.Fatal(err)
	}
	after, updatedAfter := musicItemData(t, pool, key)
	music, was := after["music"].(map[string]any), before["music"].(map[string]any)
	if _, has := music["artwork"]; has || music["borrowed"] != "https://art.example/k.png" {
		t.Errorf("album music: %v", music)
	}
	delete(was, "artwork")
	delete(music, "borrowed")
	if got, want := musicJSON(music), musicJSON(was); got != want {
		t.Errorf("other music keys changed:\n%s\n%s", got, want)
	}
	delete(after, "music")
	delete(before, "music")
	if got, want := musicJSON(after), musicJSON(before); got != want {
		t.Errorf("other keys changed:\n%s\n%s", got, want)
	}
	if !updatedAfter.Equal(updatedBefore) {
		t.Errorf("updated_at %v, was %v", updatedAfter, updatedBefore)
	}
	tag, err := pool.Exec(t.Context(), sql)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("a second run updated %d rows", tag.RowsAffected())
	if tag.RowsAffected() != 0 {
		t.Errorf("a second run updated %d rows", tag.RowsAffected())
	}
}

func musicJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Matching by title: another album of the same title in the addon, with
// the same image (a placeholder image an addon gives every item without
// art), and an album of the same title in another addon.
func TestMusicBorrowedArtworkMigrationMatchesTheAlbumKey(t *testing.T) {
	t.Parallel()
	pool, migrations, _ := before0300(t)
	one, two := musicAddon(t, pool, "eclipse"), musicAddon(t, pool, "eclipse")
	placeholder := "https://addon.example/no-cover.png"
	musicItemRow(t, pool, "album|rae-hits", "album", one, `{"type": "album", "id": "a1", "title": "Greatest Hits", "artist": "Rae Lin", "artwork": "`+placeholder+`"}`, `{}`)
	musicItemRow(t, pool, "album|ode-hits", "album", one, `{"type": "album", "id": "a2", "title": "Greatest Hits", "artist": "Ode Park", "artwork": "https://art.example/ode.png"}`, `{}`)
	musicItemRow(t, pool, "track|ode-1", "track", one, `{"type": "track", "id": "t1", "title": "Ode One", "artist": "Ode Park", "album": "Greatest Hits", "albumId": "a2",
		"explicit": true, "artwork": "`+placeholder+`"}`, `{}`)
	musicItemRow(t, pool, "album|other-addon", "album", two, `{"type": "album", "id": "a1", "title": "Greatest Hits", "artist": "Rae Lin", "artwork": "https://art.example/two.png"}`, `{}`)
	musicItemRow(t, pool, "track|one-2", "track", one, `{"type": "track", "id": "t2", "title": "Rae Two", "artist": "Rae Lin", "album": "Greatest Hits", "albumId": "a1",
		"artwork": "https://art.example/two.png"}`, `{}`)
	if err := migrate(t.Context(), pool, migrations); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"album|rae-hits": placeholder, "album|other-addon": "https://art.example/two.png"} {
		data, _ := musicItemData(t, pool, key)
		music := data["music"].(map[string]any)
		t.Logf("%s: artwork %v, borrowed %v", key, music["artwork"], music["borrowed"])
		if music["artwork"] != want {
			t.Errorf("%s lost its artwork to a song of another album (artwork %v, borrowed %v)", key, music["artwork"], music["borrowed"])
		}
	}
}
