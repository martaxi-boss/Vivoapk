package database

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/testdb"
)

// The migration leaves every source describing its titles only as they
// are opened; how describing them went, and the descriptions asked for,
// go with their source.
func TestIPTVTitleDescriptionsMigrationDescribesOnOpenOnly(t *testing.T) {
	t.Parallel()
	files, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations(files)
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(migrations, func(m migration) bool { return m.name == "iptv_title_descriptions" })
	if at < 0 {
		t.Fatal("no iptv_title_descriptions migration")
	}
	pool := testdb.Empty(t)
	ctx := t.Context()
	if err := migrate(ctx, pool, migrations[:at]); err != nil {
		t.Fatal(err)
	}
	var source string
	if err := pool.QueryRow(ctx, `WITH a AS (INSERT INTO addons (kind, manifest_url, manifest, position)
		VALUES ('xtream', 'https://provider.example/', '{}', 1) RETURNING id)
		INSERT INTO iptv_sources (addon_id, movies) SELECT id, true FROM a RETURNING addon_id`).Scan(&source); err != nil {
		t.Fatal(err)
	}
	if err := migrate(ctx, pool, migrations); err != nil {
		t.Fatal(err)
	}
	var after bool
	if err := pool.QueryRow(ctx, "SELECT describe_after_download FROM iptv_sources WHERE addon_id = $1", source).Scan(&after); err != nil || after {
		t.Fatalf("an existing source describes its titles after each download: %v %v", after, err)
	}
	exec := func(statement string, args ...any) error {
		_, err := pool.Exec(ctx, statement, args...)
		return err
	}
	const insert = "INSERT INTO iptv_title_descriptions (addon_id, type, key, tmdb, imdb, named, outcome, tries, tried_at, next_try_at) VALUES "
	for _, refused := range []string{
		insert + "($1, 'channel', '1', '1', '', false, 'described', 1, now(), NULL)",
		insert + "($1, 'movie', '', '1', '', false, 'described', 1, now(), NULL)",
		insert + "($1, 'movie', '1', '1', '', false, 'unknown', 1, now(), NULL)",
		insert + "($1, 'movie', '1', '1', '', false, 'failed', 0, now(), now())",
	} {
		if err := exec(refused, source); err == nil {
			t.Errorf("kept %s", refused)
		}
	}
	if err := exec(insert+"($1, 'movie', '1', '1', '', false, 'failed', 1, now(), now())", source); err != nil {
		t.Fatal(err)
	}
	if err := exec("INSERT INTO iptv_description_requests (addon_id, requested_at) VALUES ($1, now())", source); err != nil {
		t.Fatal(err)
	}
	if err := exec(`INSERT INTO iptv_title_descriptions (addon_id, type, key, tmdb, imdb, named, outcome, unserved_generation, tries, tried_at,
		next_try_at) VALUES ($1, 'movie', '2', '2', '', false, 'failed', 0, 1, now(), now())`, source); err == nil {
		t.Error("kept a failure no addon served")
	}
	if err := exec("DELETE FROM addons WHERE id = $1", source); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM iptv_title_descriptions) + (SELECT count(*) FROM iptv_description_requests)").
		Scan(&left); err != nil || left != 0 {
		t.Errorf("rows left after their source: %d %v", left, err)
	}
}

// The changes of the addons that may describe titles are counted, once
// per change, so that the titles no addon served are due again: an addon
// installed, removed, turned on or off, its Used by changed, its users
// changed, a group or user deleted included, its manifest's resources
// changed. IPTV sources, renames and other manifest changes do not count.
func TestMetadataAddonChangesCountWhatMayServeTitles(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t)
	ctx := t.Context()
	generation := func() int64 {
		t.Helper()
		var n int64
		if err := pool.QueryRow(ctx, "SELECT generation FROM metadata_addon_changes").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	id := func(statement string) string {
		t.Helper()
		return scanID(t, pool, statement)
	}
	counts := func(what string, want bool, statement string, args ...any) {
		t.Helper()
		before := generation()
		if _, err := pool.Exec(ctx, statement, args...); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if changed := generation() != before; changed != want {
			t.Errorf("%s counted as a change: %v", what, changed)
		}
	}
	before := generation()
	source := id(`WITH a AS (INSERT INTO addons (kind, manifest_url, manifest, position)
		VALUES ('xtream', 'https://provider.example/', '{}', 1) RETURNING id)
		INSERT INTO iptv_sources (addon_id, movies) SELECT id, true FROM a RETURNING addon_id`)
	if generation() != before {
		t.Error("an IPTV source added counted as a change")
	}
	before = generation()
	addon := id(`INSERT INTO addons (kind, manifest_url, manifest, position)
		VALUES ('stremio', 'https://metadata.example/manifest.json', '{"resources": ["meta"], "types": ["movie"]}', 2) RETURNING id`)
	if generation() != before+1 {
		t.Error("an addon installed did not count as a change")
	}
	counts("an IPTV source turned off", false, "UPDATE addons SET enabled = false WHERE id = $1", source)
	counts("an addon renamed", false, "UPDATE addons SET name = 'Other' WHERE id = $1", addon)
	counts("a manifest of the same resources", false, `UPDATE addons SET manifest = manifest || '{"version": "2"}' WHERE id = $1`, addon)
	counts("a manifest serving other ids", true,
		`UPDATE addons SET manifest = jsonb_set(manifest, '{resources}', '[{"name": "meta", "idPrefixes": ["tt", "tmdb:"]}]') WHERE id = $1`, addon)
	counts("resources listed by name", true, `UPDATE addons SET manifest = manifest || '{"resources": ["meta"], "idPrefixes": ["tt"]}' WHERE id = $1`, addon)
	counts("the manifest's own prefixes serving other ids", true,
		`UPDATE addons SET manifest = manifest || '{"idPrefixes": ["tt", "tmdb:"]}' WHERE id = $1`, addon)
	counts("an addon turned off", true, "UPDATE addons SET enabled = false WHERE id = $1", addon)
	counts("an addon turned on", true, "UPDATE addons SET enabled = true WHERE id = $1", addon)
	counts("Used by limited", true, "UPDATE addons SET used_by = 'listed' WHERE id = $1", addon)
	group := id("INSERT INTO user_groups (name) VALUES ('Family') RETURNING id")
	user := id("INSERT INTO users (name, password_hash) VALUES ('sam', 'x') RETURNING id")
	counts("a group listed", true, "INSERT INTO addon_users (addon_id, group_id) VALUES ($1, $2)", addon, group)
	counts("a user listed", true, "INSERT INTO addon_users (addon_id, user_id) VALUES ($1, $2)", addon, user)
	counts("a listed group deleted", true, "DELETE FROM user_groups WHERE id = $1", group)
	counts("a listed user deleted", true, "DELETE FROM users WHERE id = $1", user)
	counts("an IPTV source's Used by", false, "UPDATE addons SET used_by = 'listed' WHERE id = $1", source)
	counts("an IPTV source's list", false, "INSERT INTO addon_users (addon_id, group_id) VALUES ($1, $2)", source,
		id("INSERT INTO user_groups (name) VALUES ('Friends') RETURNING id"))
	counts("an IPTV source removed", false, "DELETE FROM addons WHERE id = $1", source)
	counts("an addon removed", true, "DELETE FROM addons WHERE id = $1", addon)
	before = generation()
	folder := id(`INSERT INTO addons (kind, manifest_url, manifest, position)
		VALUES ('local', 'local://films', '{"resources": ["meta"], "types": ["movie"]}', 3) RETURNING id`)
	if generation() != before {
		t.Error("a local folder added counted as a change")
	}
	counts("a local folder turned off", false, "UPDATE addons SET enabled = false WHERE id = $1", folder)
	counts("a local folder removed", false, "DELETE FROM addons WHERE id = $1", folder)
}

// A Used by list saved and a listed user deleted meanwhile do not wait
// for each other on the count of changes: the deletion goes through, and
// the list then refuses the user.
func TestMetadataAddonChangesDoNotHoldBackOtherChanges(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t)
	ctx := t.Context()
	insert := `INSERT INTO addons (kind, manifest_url, manifest, position) VALUES ('stremio', $1, '{"resources": ["meta"]}', $2) RETURNING id`
	var saved, other string
	if err := pool.QueryRow(ctx, insert, "https://one.example/manifest.json", 1).Scan(&saved); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, insert, "https://two.example/manifest.json", 2).Scan(&other); err != nil {
		t.Fatal(err)
	}
	user := scanID(t, pool, "INSERT INTO users (name, password_hash) VALUES ('sam', 'x') RETURNING id")
	if _, err := pool.Exec(ctx, "INSERT INTO addon_users (addon_id, user_id) VALUES ($1, $2)", other, user); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "UPDATE addons SET used_by = 'listed' WHERE id = $1", saved); err != nil {
		t.Fatal(err)
	}
	waited, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if _, err := pool.Exec(waited, "DELETE FROM users WHERE id = $1", user); err != nil {
		t.Fatalf("the user's deletion while a list is saved: %v", err)
	}
	_, err = tx.Exec(ctx, "INSERT INTO addon_users (addon_id, user_id) VALUES ($1, $2)", saved, user)
	if pgErr := (*pgconn.PgError)(nil); !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Errorf("the deleted user listed: %v", err)
	}
}

// migratedPool is an empty database with every migration applied.
func migratedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	files, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations(files)
	if err != nil {
		t.Fatal(err)
	}
	pool := testdb.Empty(t)
	if err := migrate(t.Context(), pool, migrations); err != nil {
		t.Fatal(err)
	}
	return pool
}

// scanID runs statement, which returns an identifier.
func scanID(t *testing.T, pool *pgxpool.Pool, statement string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(t.Context(), statement).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
