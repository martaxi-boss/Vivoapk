package backup

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/testdb"
	"github.com/moodiness/polyfin/internal/testdb/migrated"
)

// A backup holding a title kept before names were cut, with a name past
// what an index entry takes, restores: its rows are loaded once the
// schema is made, indexes and all.
func TestABackupHoldingAnOverlongTitleNameRestores(t *testing.T) {
	t.Parallel()
	testdb.LockRestores(t)
	pool := migrated.New(t)
	ctx := t.Context()
	pgRestore, write := scriptedPgRestore(t, pool)
	logs, dir := &bytes.Buffer{}, t.TempDir()
	service := New(Config{Folder: func() string { return dir }, DatabaseURL: testdb.CopyURL(t, pool), PgRestore: pgRestore, DB: pool,
		Secrets: newBox(t, testKey), Settings: func() accounts.Settings { return accounts.Settings{BackupsKept: 7} },
		Logger: slog.New(slog.NewTextHandler(logs, nil))})
	file := filepath.Join(t.TempDir(), "polyfin-20261001-040000.dump")
	if err := os.WriteFile(file, []byte(fakeDump), 0o600); err != nil {
		t.Fatal(err)
	}
	// Hexadecimal digests barely compress: the name stays past the bound
	// of an index entry once compressed.
	var name strings.Builder
	for i := range 100 {
		sum := sha256.Sum256([]byte(strconv.Itoa(i)))
		name.WriteString(hex.EncodeToString(sum[:]))
	}
	write(migrationsBlock(t, pool) + "COPY public.items (id, key, kind, data) FROM stdin;\n" +
		"6f1c2a4e-3b5d-4e7f-8a9b-0c1d2e3f4a5b\tmovie|tt0000001\tmovie\t{\"meta\": {\"id\": \"tt0000001\", \"name\": \"" + name.String() + "\"}}\n\\.\n")
	if err := service.Restore(ctx, Plan{File: filepath.Base(file), path: file, By: "root"}); err != nil {
		t.Fatalf("the restore ends with %v\n%s", err, logs)
	}
	var restored int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM items WHERE key = 'movie|tt0000001'").Scan(&restored); err != nil || restored != 1 {
		t.Errorf("%d titles restored: %v", restored, err)
	}
}
