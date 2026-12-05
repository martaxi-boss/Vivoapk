package database

import (
	"io/fs"
	"slices"
	"testing"

	"github.com/moodiness/polyfin/internal/testdb"
)

// A title kept before names were cut may have a name past what an index
// entry takes: the index of title names is made all the same, without it,
// and a title so named is still kept once the index is made, as a restore
// loads it.
func TestTitleNameIndexLeavesOverlongNamesOut(t *testing.T) {
	t.Parallel()
	files, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations(files)
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(migrations, func(m migration) bool { return m.name == "title_name_index" })
	if at < 0 {
		t.Fatal("no title_name_index migration")
	}
	pool := testdb.Empty(t)
	ctx := t.Context()
	if err := migrate(ctx, pool, migrations[:at]); err != nil {
		t.Fatal(err)
	}
	// Hexadecimal digests barely compress: the name stays past the bound
	// of an index entry once compressed.
	const overlong = `INSERT INTO items (id, key, kind, data)
		SELECT gen_random_uuid(), $1, 'movie', jsonb_build_object('meta', jsonb_build_object('name', string_agg(md5(i::text), '')))
		FROM generate_series(1, 200) AS i`
	if _, err := pool.Exec(ctx, overlong, "movie|before"); err != nil {
		t.Fatal(err)
	}
	if err := migrate(ctx, pool, migrations); err != nil {
		t.Fatalf("the migration fails: %v", err)
	}
	if got := itemsIndexes(t, ctx, pool); !slices.Contains(got, "items_title_name") {
		t.Errorf("no index items_title_name: %v", got)
	}
	if _, err := pool.Exec(ctx, overlong, "movie|after"); err != nil {
		t.Errorf("a title with an overlong name is not kept: %v", err)
	}
}
