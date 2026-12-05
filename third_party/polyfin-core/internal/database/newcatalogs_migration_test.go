package database

import (
	"io/fs"
	"slices"
	"testing"

	"github.com/moodiness/polyfin/internal/testdb"
)

// A live TV catalog that is off when the server upgrades, one its addon
// added later or one left off at install, is told new once: not a
// library, a catalog that cannot be listed, another type, nor an IPTV
// source's line-up.
func TestNewCatalogsMigrationMarksTheLiveTVCatalogsOff(t *testing.T) {
	t.Parallel()
	files, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations(files)
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(migrations, func(m migration) bool { return m.name == "new_catalogs" })
	if at < 0 {
		t.Fatal("no new_catalogs migration")
	}
	pool := testdb.Empty(t)
	ctx := t.Context()
	if err := migrate(ctx, pool, migrations[:at]); err != nil {
		t.Fatal(err)
	}
	var addon, iptv, empty, streams string
	if err := pool.QueryRow(ctx, `INSERT INTO addons (manifest_url, manifest, position) VALUES ('http://tv/manifest.json',
		'{"id": "tv", "name": "TV", "version": "1", "resources": ["catalog"], "catalogs": [
			{"type": "tv", "id": "fr", "name": "French"}, {"type": "movie", "id": "top", "name": "Top"},
			{"type": "tv", "id": "later", "name": "Later"},
			{"type": "tv", "id": "search", "name": "Search", "extra": [{"name": "search", "isRequired": true}]},
			{"type": "tv", "id": "langs", "name": "Languages", "extra": [{"name": "genre", "isRequired": true, "options": ["French", "Multi"]}]}]}',
		1) RETURNING id`).Scan(&addon); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO addons (manifest_url, manifest, position, kind) VALUES ('http://iptv/list.m3u',
		'{"id": "iptv", "name": "IPTV", "version": "1", "resources": ["catalog"], "catalogs": [{"type": "tv", "id": "lineup", "name": "Line-up"}]}',
		2, 'm3u') RETURNING id`).Scan(&iptv); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO addons (manifest_url, manifest, position) VALUES ('http://empty/manifest.json',
		'{"id": "empty", "name": "Empty", "version": "1"}', 3) RETURNING id`).Scan(&empty); err != nil {
		t.Fatal(err)
	}
	// A manifest without catalogs, as Polyfin stores it.
	if err := pool.QueryRow(ctx, `INSERT INTO addons (manifest_url, manifest, position) VALUES ('http://streams/manifest.json',
		'{"id": "streams", "name": "Streams", "version": "1", "resources": ["stream"], "catalogs": null}', 4) RETURNING id`).Scan(&streams); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO libraries (addon_id, catalog_type, catalog_id, position) VALUES ($1, 'tv', 'fr', 1)`, addon); err != nil {
		t.Fatal(err)
	}

	if err := migrate(ctx, pool, migrations); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		addon:   `[{"id": "later", "type": "tv"}, {"id": "langs", "type": "tv"}]`,
		iptv:    `[]`,
		empty:   `[]`,
		streams: `[]`,
	} {
		var got string
		if err := pool.QueryRow(ctx, "SELECT new_catalogs::text FROM addons WHERE id = $1", id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("new catalogs of %s: %s, want %s", id, got, want)
		}
	}
}
