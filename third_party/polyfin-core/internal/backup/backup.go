// Package backup backs Polyfin's database up into a folder with pg_dump,
// while the settings turn backups on: every day at the hour they choose and
// whenever an administrator asks. It keeps the newest backups there, sends
// them to the destinations an administrator adds (S3-compatible storage,
// SFTP and WebDAV servers), keeping the newest there too, and restores one
// (see Restore).
//
// A backup is pg_dump's custom format, which pg_restore restores into an
// empty database. It is written under a hidden temporary name and renamed
// once complete: a file named like a backup is always a whole one.
package backup

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/secrets"
)

// MinStaleAfter is the youngest age at which the last backup made is a
// problem while backups are on: two daily runs missed.
const MinStaleAfter = 48 * time.Hour

// StaleAfter is the age past which the last backup made is a problem
// while backups are on, for a schedule whose longest gap between two runs
// is gap (see tasks.LongestGap): two runs missed, never under
// MinStaleAfter.
func StaleAfter(gap time.Duration) time.Duration {
	return max(MinStaleAfter, 2*gap)
}

// TaskKey is the key of the backup task.
const TaskKey = "BackUpDatabase"

// DefaultTime is when the backup task runs every day by default, from
// midnight in the server's time zone.
const DefaultTime = 4 * time.Hour

// nameLayout is the time in a backup's name, polyfin-YYYYMMDD-HHMMSS.dump,
// or polyfin-YYYYMMDD-HHMMSS.dump.enc for an encrypted one.
const nameLayout = "20060102-150405"

// backupName matches the backups Polyfin makes every day, plain or
// encrypted, the only files it deletes to keep the newest; partialName
// matches a backup being written, which a crash may leave, a
// before-restore one too.
var (
	backupName  = regexp.MustCompile(`^polyfin-\d{8}-\d{6}\.dump(\.enc)?$`)
	partialName = regexp.MustCompile(`^\.polyfin-\d{8}-\d{6}(-before-restore)?\.dump(\.enc)?\.partial$`)
)

// maxErrorBytes bounds what is kept of pg_dump's error output: its last
// lines tell what failed.
const maxErrorBytes = 2000

// DB is where how backups went is recorded, and the destinations kept.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Config is what the service needs.
type Config struct {
	// Disabled is an immutable runtime guard for shared database deployments.
	Disabled bool
	// Folder gives the folder backups are written to while backups are
	// on, empty while they are off, read whenever it is used.
	Folder func() string
	// DatabaseURL is the database backed up, POLYFIN_DATABASE_URL. It
	// holds the password, which is never logged nor written on pg_dump's
	// command line: pg_dump gets it in PGPASSWORD.
	DatabaseURL string
	// PgDump is pg_dump's executable, PgRestore pg_restore's, a path or a
	// name looked up in PATH; empty is pg_dump and pg_restore.
	PgDump    string
	PgRestore string
	// DB records how the last backup went and keeps the destinations; nil
	// records nothing, and sends backups nowhere.
	DB DB
	// Secrets seals the destinations' passwords and keys; nil stores them
	// as they are.
	Secrets *secrets.Box
	// Settings gives BackupsKept and BackupPassphrase, read
	// when they are used: a passphrase encrypts the backups.
	Settings func() accounts.Settings
	// PassphraseUnreadable reports whether the settings hold a passphrase
	// the current key cannot decrypt, which BackupPassphrase then reads as
	// not set: backups fail rather than be written unencrypted. Nil is
	// never.
	PassphraseUnreadable func() bool
	// SetupFolder is the folder a backup sent from the setup page is
	// written to, backups being off then (see PrepareSetupUpload).
	SetupFolder string
	Logger      *slog.Logger
}

// Service makes the backups.
type Service struct {
	cfg Config
	now func() time.Time
	// runs keeps backups from being made, and sent, at the same time;
	// dumps keeps the folder to one pg_dump at a time, a backup before a
	// restore included, which so never waits on a destination.
	runs  sync.Mutex
	dumps sync.Mutex
	// unlocks keeps scrypt, which takes 128 MiB, to one key at a time.
	unlocks sync.Mutex
	// idle is how long a destination may move no byte (see
	// DefaultIdleTimeout).
	idle time.Duration
	// mu guards the backup prepared to be restored, and whether a restore
	// was started. A plan not started is dropped after planLifetime.
	mu           sync.Mutex
	plan         *Plan
	restoring    bool
	requests     chan Plan
	planLifetime time.Duration
}

// New returns the backup service of cfg.
func New(cfg Config) *Service {
	if cfg.PgDump == "" {
		cfg.PgDump = "pg_dump"
	}
	if cfg.PgRestore == "" {
		cfg.PgRestore = "pg_restore"
	}
	return &Service{cfg: cfg, now: time.Now, idle: DefaultIdleTimeout, requests: make(chan Plan, 1), planLifetime: PlanLifetime}
}

// Dir is the folder backups are written to, empty while they are off.
func (s *Service) Dir() string {
	if s == nil || s.cfg.Disabled || s.cfg.Folder == nil {
		return ""
	}
	return s.cfg.Folder()
}

// Available reports whether backups are on.
func (s *Service) Available() bool {
	return s.Dir() != ""
}

// PgDump is pg_dump's executable.
func (s *Service) PgDump() string {
	return s.cfg.PgDump
}

// Status is how backups went.
type Status struct {
	// RanAt is when the last run started, nil before the first; Error is
	// why it failed, empty after a success.
	RanAt *time.Time
	Error string
	// MadeAt is when the last backup made started, nil before the first;
	// File is its name in the folder, Size its bytes.
	MadeAt *time.Time
	File   string
	Size   int64
}

// Problem reports whether an administrator should look at backups, at
// now: the last run failed, or the last backup made is older than
// staleAfter (see StaleAfter). Before the first run there is none.
func (st Status) Problem(now time.Time, staleAfter time.Duration) bool {
	if st.RanAt == nil {
		return false
	}
	return st.Error != "" || st.MadeAt == nil || now.Sub(*st.MadeAt) > staleAfter
}

// Status reads how the last backup went.
func (s *Service) Status(ctx context.Context) (Status, error) {
	var st Status
	if s == nil || s.cfg.DB == nil {
		return st, nil
	}
	err := s.cfg.DB.QueryRow(ctx, "SELECT ran_at, error, made_at, file, size FROM backup_status").
		Scan(&st.RanAt, &st.Error, &st.MadeAt, &st.File, &st.Size)
	if errors.Is(err, pgx.ErrNoRows) {
		return Status{}, nil
	}
	return st, err
}

// ErrOff fails a backup asked for while backups are off.
var ErrOff = errors.New("backups are off: turn them on under Settings › Backups")

// Run backs the database up into the backup folder, records how it went,
// then deletes the oldest backups there past the settings' BackupsKept,
// and sends the backups to the destinations (see send): a destination that
// fails is recorded there, and does not fail the run. It is the scheduled
// task; while backups are off, it fails with ErrOff.
func (s *Service) Run(ctx context.Context) error {
	s.runs.Lock()
	defer s.runs.Unlock()
	// The folder of the run is the one when it starts.
	dir := s.Dir()
	if dir == "" {
		return ErrOff
	}
	name, size, deleted, err := s.dumpAndPrune(ctx, dir)
	if ctx.Err() != nil {
		// A cancelled run leaves what the last one recorded.
		return ctx.Err()
	}
	if name == "" {
		return err
	}
	s.cfg.Logger.Info("The database was backed up", "file", name, "size", size)
	if len(deleted) > 0 {
		s.cfg.Logger.Info("Deleted old database backups", "files", deleted)
	}
	// The folder is left to a backup before a restore meanwhile: a
	// restore never waits on a destination.
	s.send(ctx, dir)
	if err != nil {
		return fmt.Errorf("the backup was made, but older ones could not be deleted: %w", err)
	}
	return nil
}

// dumpAndPrune makes a backup into dir, records how it went, and deletes
// the oldest past the settings' BackupsKept, the folder held meanwhile. It
// returns the backup's name, empty when it failed, its size, and the
// backups deleted.
func (s *Service) dumpAndPrune(ctx context.Context, dir string) (string, int64, []string, error) {
	s.dumps.Lock()
	defer s.dumps.Unlock()
	started := s.now()
	name, size, err := s.dump(ctx, dir, started, "")
	if ctx.Err() != nil {
		return "", 0, nil, ctx.Err()
	}
	s.record(ctx, started, name, size, err)
	if err != nil {
		return "", 0, nil, err
	}
	deleted, err := prune(dir, s.cfg.Settings().BackupsKept)
	return name, size, deleted, err
}

// ErrUnreadablePassphrase fails a backup while the settings hold a backup
// passphrase the current key cannot decrypt: it is not written
// unencrypted.
var ErrUnreadablePassphrase = errors.New("the backup passphrase cannot be decrypted with POLYFIN_SECRET_KEY: " +
	"enter it again under Settings › Backups, or set the key it was saved with")

// dump writes a backup started at started into dir, its name ending with
// suffix, and returns its name and size. While the settings hold a backup
// passphrase, pg_dump's output is encrypted with it as it is written, and
// the name ends with .dump.enc.
func (s *Service) dump(ctx context.Context, dir string, started time.Time, suffix string) (string, int64, error) {
	if s.cfg.Disabled { return "",0,ErrOff }
	if s.cfg.PassphraseUnreadable != nil && s.cfg.PassphraseUnreadable() {
		return "", 0, ErrUnreadablePassphrase
	}
	passphrase := s.cfg.Settings().BackupPassphrase
	base := "polyfin-" + started.Format(nameLayout) + suffix + ".dump"
	name := base
	if passphrase != "" {
		name += encryptedExtension
	}
	// A backup of the same second, plain or encrypted, stays.
	for _, existing := range []string{base, base + encryptedExtension} {
		if _, err := os.Lstat(filepath.Join(dir, existing)); !errors.Is(err, fs.ErrNotExist) {
			return "", 0, fmt.Errorf("%s already exists", existing)
		}
	}
	final := filepath.Join(dir, name)
	removePartials(dir, s.cfg.Logger)
	conninfo, password, err := splitPassword(s.cfg.DatabaseURL)
	if err != nil {
		return "", 0, err
	}
	partial := filepath.Join(dir, "."+name+".partial")
	// Large objects are left out: Polyfin makes none, and a restore takes
	// none from a backup (see restore).
	args := []string{"--format=custom", "--no-password", "--no-large-objects"}
	var sealed *sealedFile
	if passphrase == "" {
		// The file is Polyfin's own from its first byte: pg_dump, which
		// would make it for whoever the umask lets read, opens and
		// empties the one it finds, whose mode stays. It is given the
		// file's name, not the file as its standard output: there it
		// appends the table of contents it rewrites once the data is
		// written, instead of writing it over the first.
		if err := createEmpty(partial); err != nil {
			return "", 0, err
		}
		args = append(args, "--file="+partial)
	} else if sealed, err = createSealed(partial, passphrase); err != nil {
		return "", 0, err
	}
	cmd := exec.CommandContext(ctx, s.cfg.PgDump, append(args, "--dbname="+conninfo)...)
	cmd.Env = environment(os.Environ(), password)
	if sealed != nil {
		// pg_dump writes to its standard output, which is encrypted on
		// its way to the file: the dump is never on disk unencrypted.
		cmd.Stdout = sealed
	}
	output := &tail{}
	cmd.Stderr = output
	cmd.WaitDelay = 10 * time.Second
	err = cmd.Run()
	if sealed != nil {
		if closeErr := sealed.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		_ = os.Remove(partial)
		message := strings.TrimSpace(string(output.data))
		if password != "" {
			message = strings.ReplaceAll(message, password, "********")
		}
		if message != "" {
			return "", 0, fmt.Errorf("pg_dump failed (%w): %s", err, message)
		}
		return "", 0, fmt.Errorf("pg_dump failed: %w", err)
	}
	// A backup holds password hashes and the keys of addons and services:
	// only its owner reads it.
	err = os.Chmod(partial, 0o600)
	var info fs.FileInfo
	if err == nil {
		info, err = os.Stat(partial)
	}
	if err == nil {
		err = os.Rename(partial, final)
	}
	if err != nil {
		_ = os.Remove(partial)
		return "", 0, err
	}
	syncDir(dir)
	s.warnLargeObjects(ctx)
	return name, info.Size(), nil
}

// warnLargeObjects logs that the database holds large objects, which no
// backup holds: Polyfin makes none.
func (s *Service) warnLargeObjects(ctx context.Context) {
	// Only a backup that completed is followed by the count.
	if s.cfg.DB == nil || ctx.Err() != nil {
		return
	}
	var count int64
	if err := s.cfg.DB.QueryRow(ctx, "SELECT count(*) FROM pg_catalog.pg_largeobject_metadata").Scan(&count); err != nil {
		s.cfg.Logger.Warn("Could not check the database for large objects, which backups leave out", "error", err)
	} else if count > 0 {
		s.cfg.Logger.Warn("The database holds large objects, which are not Polyfin's data: backups leave them out", "count", count)
	}
}

// createEmpty creates the file at path, empty and readable only by its
// owner; it fails when there is one already.
func createEmpty(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	return f.Close()
}

// sealedFile is a new file an encrypted backup is written to.
type sealedFile struct {
	file     *os.File
	buffered *bufio.Writer
	io.WriteCloser
}

// createSealed creates the file at path, readable only by its owner, and
// returns what encrypts with passphrase what is written to it. Close
// seals the last chunk, and writes the file to disk.
func createSealed(path, passphrase string) (*sealedFile, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	buffered := bufio.NewWriterSize(f, chunkSize+16)
	encrypter, err := newEncrypter(buffered, passphrase)
	if err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return nil, err
	}
	return &sealedFile{file: f, buffered: buffered, WriteCloser: encrypter}, nil
}

func (s *sealedFile) Close() error {
	err := s.WriteCloser.Close()
	if err == nil {
		err = s.buffered.Flush()
	}
	if err == nil {
		err = s.file.Sync()
	}
	if closeErr := s.file.Close(); err == nil {
		err = closeErr
	}
	return err
}

// record saves how the run started at started went: a failure keeps the
// last backup made.
func (s *Service) record(ctx context.Context, started time.Time, name string, size int64, failure error) {
	if s.cfg.DB == nil {
		return
	}
	var err error
	if failure != nil {
		_, err = s.cfg.DB.Exec(ctx, `INSERT INTO backup_status (ran_at, error) VALUES ($1, $2)
			ON CONFLICT (singleton) DO UPDATE SET ran_at = excluded.ran_at, error = excluded.error`, started, failure.Error())
	} else {
		_, err = s.cfg.DB.Exec(ctx, `INSERT INTO backup_status (ran_at, error, made_at, file, size) VALUES ($1, '', $1, $2, $3)
			ON CONFLICT (singleton) DO UPDATE SET ran_at = excluded.ran_at, error = '', made_at = excluded.made_at,
				file = excluded.file, size = excluded.size`, started, name, size)
	}
	if err != nil {
		s.cfg.Logger.Warn("Could not record how the database backup went", "error", err)
	}
}

// environment is pg_dump's environment: the server's, without Polyfin's
// own variables, which pg_dump does not read and which hold the database
// URL, with the password in PGPASSWORD when the URL gives one.
func environment(environ []string, password string) []string {
	result := make([]string, 0, len(environ)+1)
	for _, entry := range environ {
		if strings.HasPrefix(entry, "POLYFIN_") || (password != "" && strings.HasPrefix(entry, "PGPASSWORD=")) {
			continue
		}
		result = append(result, entry)
	}
	if password != "" {
		result = append(result, "PGPASSWORD="+password)
	}
	return result
}

// prune deletes the oldest of Polyfin's backups in dir past the keep
// newest, and returns the names of those deleted. Other files are left
// alone, even those named almost like a backup.
func prune(dir string, keep int) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var backups []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && backupName.MatchString(entry.Name()) {
			backups = append(backups, entry.Name())
		}
	}
	// The names sort as the times they hold.
	slices.Sort(backups)
	var deleted []string
	var errs []error
	for _, name := range backups[:max(len(backups)-keep, 0)] {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			errs = append(errs, err)
			continue
		}
		deleted = append(deleted, name)
	}
	return deleted, errors.Join(errs...)
}

// removePartials deletes the backups a crash left half written: a run
// never overlaps another.
func removePartials(dir string, logger *slog.Logger) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() && partialName.MatchString(entry.Name()) {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
				logger.Warn("Could not delete an unfinished database backup", "file", entry.Name(), "error", err)
			}
		}
	}
}

// syncDir makes a rename in dir durable, where the system allows it.
func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
}

// tail keeps the last maxErrorBytes written to it.
type tail struct{ data []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.data = append(t.data, p...)
	if extra := len(t.data) - maxErrorBytes; extra > 0 {
		t.data = t.data[extra:]
	}
	return len(p), nil
}
