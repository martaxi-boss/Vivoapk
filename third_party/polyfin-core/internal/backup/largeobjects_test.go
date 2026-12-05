package backup

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/testdb"
)

// addLargeObjects makes in r's database two large objects, one with
// bytes and a comment, as someone might by hand: Polyfin makes none.
func addLargeObjects(t *testing.T, r *restoring) {
	t.Helper()
	if _, err := r.pool.Exec(t.Context(), `SELECT lo_from_bytea(4000001, 'some bytes'::bytea), lo_create(4000002);
		COMMENT ON LARGE OBJECT 4000001 IS 'made by hand'`); err != nil {
		t.Fatal(err)
	}
}

// dumpWithLargeObjects writes into r's folder, as name, a backup that
// holds the database's large objects, as Polyfin made them before it left
// them out.
func dumpWithLargeObjects(t *testing.T, r *restoring, name string) {
	t.Helper()
	conninfo, password, err := splitPassword(r.service.cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), r.service.cfg.PgDump, "--format=custom", "--no-password",
		"--file="+filepath.Join(r.dir, name), "--dbname="+conninfo)
	cmd.Env = environment(os.Environ(), password)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("pg_dump: %v %s", err, output)
	}
	if !holdsLargeObjects(t, r, name) {
		t.Fatalf("%s holds no large objects", name)
	}
}

// holdsLargeObjects tells whether the backup name in r's folder holds
// large objects.
func holdsLargeObjects(t *testing.T, r *restoring, name string) bool {
	t.Helper()
	list, err := r.service.pgRestore(t.Context(), "--list", filepath.Join(r.dir, name))
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(list)) {
		if largeObjectEntry(line) {
			return true
		}
	}
	return false
}

// A database holding large objects, which are not Polyfin's data, is
// backed up without them, and the log says so; the backup restores. An
// older backup holding them restores too, without them.
func TestLargeObjectsAreLeftOutOfBackupsAndRestores(t *testing.T) {
	t.Parallel()
	testdb.LockRestores(t)
	r := newRestoring(t)
	ctx := t.Context()
	addLargeObjects(t, r)
	if _, err := r.pool.Exec(ctx, "UPDATE settings SET server_name = 'Older'"); err != nil {
		t.Fatal(err)
	}
	older := "polyfin-20261001-030000.dump"
	dumpWithLargeObjects(t, r, older)
	if _, err := r.pool.Exec(ctx, "UPDATE settings SET server_name = 'Backed up'"); err != nil {
		t.Fatal(err)
	}
	name := r.backUp(t, time.Date(2026, 10, 1, 4, 0, 0, 0, time.Local))
	if holdsLargeObjects(t, r, name) {
		t.Error("the backup holds the large objects")
	}
	if !strings.Contains(r.logs.String(), "backups leave them out") || !strings.Contains(r.logs.String(), "count=2") {
		t.Errorf("logs: %s", r.logs)
	}

	for _, restored := range []struct{ file, serverName string }{{name, "Backed up"}, {older, "Older"}} {
		if _, err := r.pool.Exec(ctx, "UPDATE settings SET server_name = 'Changed since'"); err != nil {
			t.Fatal(err)
		}
		r.logs.Reset()
		plan, err := r.service.Prepare(ctx, nil, restored.file)
		if err != nil {
			t.Fatalf("%s: %v", restored.file, err)
		}
		plan.By = "root"
		if err := r.service.Restore(ctx, plan); err != nil {
			t.Fatalf("%s: %v", restored.file, err)
		}
		if r.count(t, "SELECT count(*) FROM settings WHERE server_name = $1", restored.serverName) != 1 {
			t.Errorf("%s: the settings are not the backup's", restored.file)
		}
		if leftOut := strings.Contains(r.logs.String(), "the restore leaves them out"); leftOut != (restored.file == older) {
			t.Errorf("%s: logs: %s", restored.file, r.logs)
		}
	}
	for _, entry := range fileNames(t, r.dir) {
		if restoreTemporary.MatchString(entry) {
			t.Errorf("left: %s", entry)
		}
	}
}

// A backup holding large objects is checked as any other: one holding the
// rows of a table Polyfin does not have is refused, and the database is
// left as it was.
func TestABackupHoldingLargeObjectsIsStillChecked(t *testing.T) {
	t.Parallel()
	testdb.LockRestores(t)
	r := newRestoring(t)
	ctx := t.Context()
	addLargeObjects(t, r)
	if _, err := r.pool.Exec(ctx, "CREATE TABLE added_by_hand (note text); INSERT INTO added_by_hand VALUES ('a row')"); err != nil {
		t.Fatal(err)
	}
	name := "polyfin-20261001-030000.dump"
	dumpWithLargeObjects(t, r, name)
	if _, err := r.pool.Exec(ctx, "UPDATE settings SET server_name = 'Changed since'"); err != nil {
		t.Fatal(err)
	}
	plan, err := r.service.Prepare(ctx, nil, name)
	if err != nil {
		t.Fatal(err)
	}
	plan.By = "root"
	if err := r.service.Restore(ctx, plan); !errors.Is(err, ErrNotABackup) || !strings.Contains(err.Error(), "added_by_hand") {
		t.Errorf("restored: %v", err)
	}
	if r.count(t, "SELECT count(*) FROM settings WHERE server_name = 'Changed since'") != 1 {
		t.Error("the refused restore changed the database")
	}
}

// The entries of pg_restore's list that are large objects are those
// pg_dump writes for them, and no others.
func TestLargeObjectEntries(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]bool{
		"6499; 2613 134276049 BLOB METADATA - 134276049..134276050 polyfin": true,
		"6500; 0 0 BLOBS - 134276049..134276050 polyfin":                    true,
		"3456; 2613 16385 BLOB - 16385 polyfin":                             true,
		"6501; 0 0 COMMENT - LARGE OBJECT 134276049 polyfin":                true,
		"6502; 0 0 ACL - LARGE OBJECT 134276049 polyfin":                    true,
		"6503; 0 0 SECURITY LABEL - LARGE OBJECT 134276049 polyfin":         true,
		"6504; 0 0 ACL - LARGE OBJECTS 134276049..134276050 polyfin":        true,
		"5880; 0 134275011 TABLE DATA public settings polyfin":              false,
		"5881; 0 0 COMMENT public TABLE settings polyfin":                   false,
		"5882; 0 0 ACL public TABLE blobs polyfin":                          false,
		"; BLOB - 16385 polyfin and more":                                   false,
		";     Dumped by pg_dump version: 18.6":                             false,
	} {
		if got := largeObjectEntry(line); got != want {
			t.Errorf("%q: %v, want %v", line, got, want)
		}
	}
}
