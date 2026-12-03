package database

import (
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/testdb"
)

// madeSchema describes how the pool's database is made: its columns,
// constraints, indexes, triggers and functions, and the migrations it
// records.
func madeSchema(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, _ := pool.Query(t.Context(), `
		SELECT concat_ws(' ', 'column', table_name, ordinal_position, column_name, data_type, column_default, is_nullable, is_identity, is_generated)
		FROM information_schema.columns WHERE table_schema = 'public'
		UNION ALL
		SELECT concat_ws(' ', 'constraint', conrelid::regclass, conname, convalidated, pg_get_constraintdef(oid)) FROM pg_constraint
		WHERE connamespace = 'public'::regnamespace
		UNION ALL
		SELECT indexdef FROM pg_indexes WHERE schemaname = 'public'
		UNION ALL
		SELECT pg_get_triggerdef(t.oid) FROM pg_trigger t JOIN pg_class r ON r.oid = t.tgrelid
		WHERE r.relnamespace = 'public'::regnamespace AND NOT t.tgisinternal
		UNION ALL
		SELECT concat_ws(' ', 'function', p.oid::regprocedure, md5(p.prosrc)) FROM pg_proc p WHERE p.pronamespace = 'public'::regnamespace
			AND NOT EXISTS (SELECT FROM pg_depend d WHERE d.classid = 'pg_proc'::regclass AND d.objid = p.oid AND d.deptype = 'e')
		UNION ALL
		SELECT concat_ws(' ', 'sequence', sequencename, start_value, increment_by, last_value) FROM pg_sequences WHERE schemaname = 'public'
		UNION ALL
		SELECT concat_ws(' ', 'migration', version, name, checksum) FROM schema_migrations
		ORDER BY 1`)
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

// shippedChecksums are the migrations this build ships, as a database
// that applied them all records them.
func shippedChecksums(t *testing.T) ([]migration, map[int]string) {
	t.Helper()
	migrations, err := shippedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	applied := map[int]string{}
	for _, m := range migrations {
		applied[m.version] = m.checksum
	}
	return migrations, applied
}

// MigrateAs reconstructs only the checksummed upstream schema described
// by a backup. VivoAPK's independent commercial ledger is applied by
// Migrate after that schema exists; commercial runtime backup/restore
// remains blocked. Compare both stages rather than hiding extra objects.
func TestMigrateAsMakesTheSchemaMigrateMakes(t *testing.T) {
	t.Parallel()
	// One transaction makes every table: it holds as many locks as a
	// restore does.
	testdb.LockRestores(t)
	ctx := t.Context()
	migrations, applied := shippedChecksums(t)
	fingerprint, err := Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	// The copy other packages' tests take of a database Migrate made.
	migrated, once := testdb.Copy(t, fingerprint[:16], migrateShipped), testdb.Empty(t)
	if err := pgx.BeginFunc(ctx, once, func(tx pgx.Tx) error { return MigrateAs(ctx, tx, applied) }); err != nil {
		t.Fatal(err)
	}
	upstream := testdb.Empty(t)
	if err := (migrator{logger: quiet}).migrate(ctx, upstream, migrations); err != nil {
		t.Fatal(err)
	}
	compare := func(stage string, want, got []string) {
		t.Helper()
		if len(want) < 1000 {
			t.Fatalf("%s: expected schema is described in only %d lines", stage, len(want))
		}
		for _, line := range got {
			if !slices.Contains(want, line) {
				t.Errorf("%s: made in one transaction only: %s", stage, line)
			}
		}
		for _, line := range want {
			if !slices.Contains(got, line) {
				t.Errorf("%s: made by regular migration only: %s", stage, line)
			}
		}
	}
	compare("upstream only", madeSchema(t, upstream), madeSchema(t, once))
	var commercialLedger bool
	if err := once.QueryRow(ctx, "SELECT to_regclass('vivoapk_schema_migrations') IS NOT NULL").Scan(&commercialLedger); err != nil || commercialLedger {
		t.Fatalf("MigrateAs unexpectedly made the commercial ledger: %v, %v", commercialLedger, err)
	}
	// Complete the separate commercial migrations, then require exact
	// equality with a database initialized by normal VivoAPK startup.
	if err := Migrate(ctx, once, quiet); err != nil {
		t.Fatal(err)
	}
	compare("complete VivoAPK", madeSchema(t, migrated), madeSchema(t, once))
	ledger := func(pool *pgxpool.Pool) []string {
		t.Helper()
		rows, err := pool.Query(ctx, "SELECT checksum FROM vivoapk_schema_migrations ORDER BY version")
		if err != nil {
			t.Fatal(err)
		}
		checksums, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return checksums
	}
	wantLedger := make([]string, len(vivoapkMigrations))
	for i, sql := range vivoapkMigrations {
		wantLedger[i] = vivoapkChecksum(sql)
	}
	if !slices.Equal(ledger(migrated), wantLedger) || !slices.Equal(ledger(once), wantLedger) {
		t.Fatal("commercial migration ledger differs from shipped checksums")
	}
	if err := Migrate(ctx, once, quiet); err != nil {
		t.Fatalf("repeat Migrate: %v", err)
	}
	compare("idempotent VivoAPK", madeSchema(t, migrated), madeSchema(t, once))
	if !slices.Equal(ledger(once), wantLedger) {
		t.Fatal("repeat Migrate changed the commercial migration ledger")
	}
	if _, err := once.Exec(ctx, "UPDATE vivoapk_schema_migrations SET checksum = 'changed' WHERE version = 1"); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, once, quiet); err == nil {
		t.Fatal("Migrate accepted an edited commercial migration checksum")
	}
}

// MigrateAs applies the migrations it is told a database applied, and no
// other: Migrate applies the rest afterwards. Migrations this build does
// not ship as told are refused, and a failure leaves nothing.
func TestMigrateAsAppliesTheMigrationsToldOnly(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	migrations, applied := shippedChecksums(t)
	first := map[int]string{}
	for _, m := range migrations[:3] {
		first[m.version] = m.checksum
	}
	pool := testdb.Empty(t)
	recorded := func() []string {
		t.Helper()
		rows, _ := pool.Query(ctx, "SELECT name FROM schema_migrations ORDER BY version")
		names, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return names
	}
	made := func() bool {
		t.Helper()
		var made bool
		if err := pool.QueryRow(ctx, "SELECT to_regclass('schema_migrations') IS NOT NULL").Scan(&made); err != nil {
			t.Fatal(err)
		}
		return made
	}

	failed := errors.New("the restore fails")
	for _, refused := range []struct {
		told map[int]string
		want error
	}{{map[int]string{len(migrations) + 1: "x"}, ErrNewerSchema}, {map[int]string{1: "edited"}, ErrChangedMigration}} {
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return MigrateAs(ctx, tx, refused.told) }); !errors.Is(err, refused.want) {
			t.Errorf("%v: %v, want %v", refused.told, err, refused.want)
		}
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := MigrateAs(ctx, tx, first); err != nil {
			return err
		}
		return failed
	}); !errors.Is(err, failed) {
		t.Fatal(err)
	}
	if made() {
		t.Fatal("a transaction that failed left its schema")
	}

	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return MigrateAs(ctx, tx, first) }); err != nil {
		t.Fatal(err)
	}
	want := []string{migrations[0].name, migrations[1].name, migrations[2].name}
	if got := recorded(); !slices.Equal(got, want) {
		t.Errorf("migrations applied: %q, want %q", got, want)
	}
	if err := Migrate(ctx, pool, quiet); err != nil {
		t.Fatal(err)
	}
	if got := recorded(); len(got) != len(applied) {
		t.Errorf("Migrate went on to %d migrations of %d", len(got), len(applied))
	}
}
