package cluster

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/database"
)

// migrate runs Polyfin's migrations on the database at url.
func migrate(t *testing.T, url string) {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
}

// execAll runs statements on the database at url, one by one.
func execAll(t *testing.T, url string, statements ...string) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)
	for _, statement := range statements {
		if _, err := conn.Exec(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
}

// refusedToServer checks that the server's role may not run statement:
// PostgreSQL refuses it for want of a privilege.
func refusedToServer(t *testing.T, c *Cluster, statement string) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, c.URL())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, statement)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.Code != "42501" {
		t.Errorf("%s: %v, want insufficient_privilege", statement, err)
	}
}

// ownerColumns are the catalogs of a database whose objects have an
// owner, with its column.
var ownerColumns = [][2]string{
	{"pg_class", "relowner"}, {"pg_proc", "proowner"}, {"pg_type", "typowner"}, {"pg_namespace", "nspowner"},
	{"pg_statistic_ext", "stxowner"}, {"pg_largeobject_metadata", "lomowner"}, {"pg_collation", "collowner"},
	{"pg_conversion", "conowner"}, {"pg_operator", "oprowner"}, {"pg_opclass", "opcowner"}, {"pg_opfamily", "opfowner"},
	{"pg_ts_config", "cfgowner"}, {"pg_ts_dict", "dictowner"}, {"pg_language", "lanowner"},
	{"pg_event_trigger", "evtowner"}, {"pg_foreign_data_wrapper", "fdwowner"}, {"pg_foreign_server", "srvowner"},
	{"pg_publication", "pubowner"},
}

// superusersLeft lists what the superuser still owns in the server's
// database, by sweeping every catalog with an owner: the database itself,
// and every object made after initdb (oid 16384 and up) but extensions
// and their members, an array type of a member included, which
// PostgreSQL gives no other owner, and the schemas of temporary tables,
// which PostgreSQL makes the superuser's.
func superusersLeft(t *testing.T, c *Cluster) []string {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, c.url(Database))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)
	sweep := "SELECT 'database' FROM pg_database WHERE datname = current_database() AND datdba = (SELECT oid FROM pg_roles WHERE rolname = $1)"
	for _, column := range ownerColumns {
		member, also := "o.oid", ""
		switch column[0] {
		case "pg_type":
			member = "o.oid, o.typelem"
		case "pg_namespace":
			also = ` AND o.nspname NOT LIKE 'pg\_temp\_%' AND o.nspname NOT LIKE 'pg\_toast\_temp\_%'`
		}
		sweep += fmt.Sprintf(` UNION ALL SELECT '%[1]s ' || o.oid FROM %[1]s o
			WHERE o.%[2]s = (SELECT oid FROM pg_roles WHERE rolname = $1) AND o.oid >= 16384%[4]s
				AND NOT EXISTS (SELECT FROM pg_depend d WHERE d.classid = '%[1]s'::regclass AND d.objid IN (%[3]s) AND d.deptype = 'e')`,
			column[0], column[1], member, also)
	}
	rows, _ := conn.Query(ctx, sweep, User)
	left, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return left
}

// The server signs in as a role of its own, which owns its database, may
// migrate it, pg_trgm included, and may neither run programs nor read or
// write the machine's files. Its password is in no file of the data
// folder, and its database's settings do not reach the superuser's
// sessions.
func TestServerRoleIsNoSuperuser(t *testing.T) {
	t.Parallel()
	bin := postgresBin(t)
	data := t.TempDir()
	ctx := context.Background()
	c := newCluster(t, bin, data)
	if _, err := c.Prepare(ctx); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if err := c.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	stopAtEnd(t, c)
	if got := query(t, c.URL(), "SELECT current_user || ' ' || rolsuper || ' ' || rolcreatedb || ' ' || rolcreaterole FROM pg_roles WHERE rolname = current_user"); got != "polyfin_server false false false" {
		t.Errorf("role = %q", got)
	}
	if got := query(t, c.URL(), "SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname = current_database()"); got != ServerUser {
		t.Errorf("database owner = %q", got)
	}
	migrate(t, c.URL())
	if got := query(t, c.URL(), "SELECT count(*)::text FROM pg_extension WHERE extname = 'pg_trgm'"); got != "1" {
		t.Errorf("pg_trgm extensions = %s", got)
	}
	if left := superusersLeft(t, c); len(left) > 0 {
		t.Errorf("the superuser owns %v", left)
	}
	refusedToServer(t, c, "COPY (SELECT 1) TO PROGRAM 'true'")
	refusedToServer(t, c, "CREATE TEMP TABLE t (line text); COPY t FROM PROGRAM 'true'")
	refusedToServer(t, c, "SELECT pg_read_file('PG_VERSION')")
	refusedToServer(t, c, "COPY (SELECT 1) TO '"+filepath.Join(data, "out")+"'")
	refusedToServer(t, c, "CREATE ROLE other LOGIN")
	refusedToServer(t, c, "ALTER ROLE polyfin_server SUPERUSER")

	if err := filepath.WalkDir(data, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.Contains(content, []byte(c.serverPassword)) {
			t.Errorf("%s holds the server's password", path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	execAll(t, c.URL(), "ALTER DATABASE polyfin SET search_path = public, pg_catalog")
	if got := query(t, c.url(Database), "SHOW search_path"); got != "pg_catalog" {
		t.Errorf("the superuser's search_path = %q", got)
	}
}

// A cluster made before the server had a role of its own, whose tables,
// sequences, views, functions, types, schemas, extended statistics and
// large objects are the superuser's, gives them to the server's role as
// it starts, and the server signs in as that role from then on, its data
// kept.
func TestClusterMadeBeforeItsServerRoleIsHandedOver(t *testing.T) {
	t.Parallel()
	bin := postgresBin(t)
	data := t.TempDir()
	ctx := context.Background()
	old := newCluster(t, bin, data)
	if _, err := old.Prepare(ctx); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if err := old.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	// As older versions left it: the database and everything in it the
	// superuser's, migrated by it with the default search_path, and no
	// other role.
	superuser := old.address(User, old.password, Database, "")
	execAll(t, old.url("postgres"), "ALTER DATABASE polyfin OWNER TO polyfin")
	migrate(t, superuser)
	execAll(t, superuser,
		"CREATE SCHEMA extra",
		"CREATE TABLE extra.notes (id serial PRIMARY KEY, body text)",
		"INSERT INTO extra.notes (body) VALUES ('kept')",
		"CREATE TABLE public.counts (id bigint GENERATED ALWAYS AS IDENTITY, n int)",
		"CREATE SEQUENCE public.loose",
		"CREATE VIEW public.one AS SELECT 1 AS n",
		"CREATE MATERIALIZED VIEW public.two AS SELECT 2 AS n",
		"CREATE TYPE public.mood AS ENUM ('calm')",
		"CREATE TYPE public.pair AS (a int, b int)",
		"CREATE TYPE public.span AS RANGE (subtype = int4)",
		"CREATE DOMAIN public.positive AS int CHECK (VALUE > 0)",
		"CREATE FUNCTION public.three() RETURNS int LANGUAGE sql AS 'SELECT 3'",
		"CREATE PROCEDURE public.nothing() LANGUAGE sql AS 'SELECT 1'",
		"CREATE TABLE public.parted (id int) PARTITION BY RANGE (id)",
		"CREATE TABLE public.parted_low PARTITION OF public.parted FOR VALUES FROM (0) TO (10)",
		"CREATE STATISTICS public.counts_n (ndistinct) ON id, n FROM public.counts",
		"SELECT lo_from_bytea(424242, 'blob')")
	execAll(t, old.url("postgres"), "DROP ROLE polyfin_server")
	if left := superusersLeft(t, old); len(left) == 0 {
		t.Fatal("the older cluster holds nothing of the superuser's")
	}
	if err := old.Stop(ctx); err != nil {
		t.Fatalf("Stop: %v", err)
	}

	c := newCluster(t, bin, data)
	if _, err := c.Prepare(ctx); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if err := c.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	stopAtEnd(t, c)
	if left := superusersLeft(t, c); len(left) > 0 {
		t.Errorf("the superuser still owns %v", left)
	}
	if got := query(t, c.URL(), "SELECT current_user || ' ' || rolsuper FROM pg_roles WHERE rolname = current_user"); got != "polyfin_server false" {
		t.Errorf("role = %q", got)
	}
	if got := query(t, c.URL(), "SELECT body FROM extra.notes"); got != "kept" {
		t.Errorf("note = %q", got)
	}
	migrate(t, c.URL())
	execAll(t, c.URL(),
		"INSERT INTO extra.notes (body) VALUES ('new')",
		"INSERT INTO public.counts (n) VALUES (1)",
		"SELECT nextval('public.loose'), public.three(), 'calm'::public.mood, (1, 2)::public.pair, '[1,2)'::public.span, 1::public.positive",
		"CALL public.nothing()",
		"REFRESH MATERIALIZED VIEW public.two",
		"INSERT INTO public.parted VALUES (1)",
		// Polyfin's migrations make extended statistics; pg_dump reads
		// large objects.
		"ALTER STATISTICS public.items_title_imdb_values SET STATISTICS 500",
		"ALTER STATISTICS public.counts_n SET STATISTICS 500",
		"SELECT lo_get(424242)",
		// What a restore does: triggers set aside, tables emptied.
		"ALTER TABLE public.users DISABLE TRIGGER USER",
		"ALTER TABLE public.users ENABLE TRIGGER USER",
		"TRUNCATE public.users, extra.notes RESTART IDENTITY CASCADE",
		"DROP SCHEMA extra CASCADE",
		"DROP VIEW public.one",
		"DROP TYPE public.mood")
	refusedToServer(t, c, "COPY (SELECT 1) TO PROGRAM 'true'")
}
