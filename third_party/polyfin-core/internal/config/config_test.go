package config

import (
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

// database is the one variable every configuration needs.
const database = "postgresql://polyfin@db/polyfin"

// with is the variables of values, with the database URL.
func with(values map[string]string) func(string) string {
	all := map[string]string{"POLYFIN_DATABASE_URL": database}
	for name, value := range values {
		all[name] = value
	}
	return env(all)
}

func TestLoadAcceptsExplicitSettings(t *testing.T) {
	t.Parallel()
	// The first GPU method of this system, nvenc on Linux and Windows,
	// videotoolbox on macOS.
	method := accounts.HardwareAccelerations[1]
	cfg, err := Load(with(map[string]string{
		"POLYFIN_LISTEN":       "[::1]:9000",
		"POLYFIN_LOG_LEVEL":    "DEBUG",
		"POLYFIN_HWACCEL":      " " + strings.ToUpper(method) + " ",
		"POLYFIN_VAAPI_DEVICE": "/dev/dri/renderD129",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != "[::1]:9000" || !cfg.Environment.DetailedLog || cfg.Environment.Hardware != method ||
		cfg.Environment.VAAPIDevice != "/dev/dri/renderD129" || len(cfg.Warnings) != 0 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	// Without a choice, the settings keep theirs, and the log is at info.
	if cfg, err := Load(with(nil)); err != nil || cfg.Environment.Hardware != "" || cfg.Environment.DetailedLog || cfg.LogLevel != slog.LevelInfo {
		t.Errorf("without variables: %+v, %v, %v", cfg.Environment, cfg.LogLevel, err)
	}
	// Another level than debug leaves the detailed log as it is, and is the
	// log's level, read at each start.
	for level, want := range map[string]slog.Level{"info": slog.LevelInfo, "warn": slog.LevelWarn, " ERROR ": slog.LevelError} {
		if cfg, err := Load(with(map[string]string{"POLYFIN_LOG_LEVEL": level})); err != nil || cfg.Environment.DetailedLog || cfg.LogLevel != want ||
			len(cfg.Warnings) != 0 || len(cfg.Retired) != 0 {
			t.Errorf("%q: %+v, %v, %v, retired %v", level, cfg.Environment, cfg.LogLevel, err, cfg.Retired)
		}
	}
	// A level with an offset, which slog reads, is refused as any other
	// value: it would keep every record off standard error. The level
	// stays info.
	for _, level := range []string{"info+1", "error+100", "warn-2", "debug-4"} {
		if cfg, err := Load(with(map[string]string{"POLYFIN_LOG_LEVEL": level})); err != nil || cfg.Environment.DetailedLog || cfg.LogLevel != slog.LevelInfo ||
			len(cfg.Warnings) != 1 || !strings.Contains(cfg.Warnings[0].Error(), "POLYFIN_LOG_LEVEL") {
			t.Errorf("%q: %+v, %v, warnings %v, %v", level, cfg.Environment, cfg.LogLevel, cfg.Warnings, err)
		}
	}
}

func TestFontsComeFromTheSystemFolderUnlessSet(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{"": "/usr/share/fonts", " /fonts ": "/fonts"} {
		cfg, err := Load(with(map[string]string{"POLYFIN_FONTS_DIR": value}))
		if err != nil || cfg.FontsDir != want {
			t.Errorf("POLYFIN_FONTS_DIR %q: %q, %v", value, cfg.FontsDir, err)
		}
	}
}

func TestWebClientComesFromTheImageFolderUnlessSet(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{"": DefaultWebDir, " /srv/jellyfin-web ": "/srv/jellyfin-web"} {
		cfg, err := Load(with(map[string]string{"POLYFIN_WEB_DIR": value}))
		if err != nil || cfg.WebDir != want {
			t.Errorf("POLYFIN_WEB_DIR %q: %q, %v", value, cfg.WebDir, err)
		}
	}
}

// Discovery listens on Jellyfin's port unless another is set; a value that
// is not a port stops the start.
func TestDiscoveryPortIsJellyfinsUnlessSet(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]int{"": 7359, " 18420 ": 18420, "65535": 65535} {
		cfg, err := Load(with(map[string]string{"POLYFIN_DISCOVERY_PORT": value}))
		if err != nil || cfg.DiscoveryPort != want {
			t.Errorf("POLYFIN_DISCOVERY_PORT %q: %d, %v", value, cfg.DiscoveryPort, err)
		}
	}
	for _, value := range []string{"0", "65536", "-1", "port"} {
		if _, err := Load(with(map[string]string{"POLYFIN_DISCOVERY_PORT": value})); err == nil ||
			!strings.Contains(err.Error(), "POLYFIN_DISCOVERY_PORT") {
			t.Errorf("POLYFIN_DISCOVERY_PORT %q: %v", value, err)
		}
	}
}

// Find tuners asks HDHomeRun's port unless another is set, by broadcast
// unless addresses are given: a host alone is asked on that port.
func TestTunerDiscoveryFollowsItsVariables(t *testing.T) {
	t.Parallel()
	cfg, err := Load(with(map[string]string{}))
	if err != nil || cfg.HDHomeRunPort != 65001 || cfg.HDHomeRunAddresses != nil {
		t.Errorf("defaults: %d %q %v", cfg.HDHomeRunPort, cfg.HDHomeRunAddresses, err)
	}
	cfg, err = Load(with(map[string]string{"POLYFIN_HDHOMERUN_PORT": "18920", "POLYFIN_HDHOMERUN_ADDRESSES": " 192.168.1.20, tuner.lan:18921,,[::1]:5 "}))
	if err != nil || cfg.HDHomeRunPort != 18920 || !slices.Equal(cfg.HDHomeRunAddresses, []string{"192.168.1.20:18920", "tuner.lan:18921", "[::1]:5"}) {
		t.Errorf("set: %d %q %v", cfg.HDHomeRunPort, cfg.HDHomeRunAddresses, err)
	}
	for variable, value := range map[string]string{"POLYFIN_HDHOMERUN_PORT": "0", "POLYFIN_HDHOMERUN_ADDRESSES": "http://192.168.1.20"} {
		if _, err := Load(with(map[string]string{variable: value})); err == nil || !strings.Contains(err.Error(), variable) {
			t.Errorf("%s %q: %v", variable, value, err)
		}
	}
}

func TestLoadReportsEveryInvalidSetting(t *testing.T) {
	t.Parallel()
	_, err := Load(env(map[string]string{
		"POLYFIN_LISTEN":   "8096",
		"POLYFIN_DATA_DIR": "data",
	}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"POLYFIN_DATABASE_URL", "POLYFIN_LISTEN", "POLYFIN_DATA_DIR"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
}

// The variables copied into the settings never stop the start: a value
// that is not valid is left out, with a warning.
func TestCopiedVariablesOnlyWarn(t *testing.T) {
	t.Parallel()
	invalid := map[string]string{
		"POLYFIN_LOG_LEVEL":      "verbose",
		"POLYFIN_CACHE_SIZE":     "lots",
		"POLYFIN_HWACCEL":        "opencl",
		"POLYFIN_SEGMENTS":       "theintrodb,other",
		"POLYFIN_VAAPI_DEVICE":   "/dev/dri/card0",
		"POLYFIN_RECORDINGS_DIR": "recordings",
		"POLYFIN_BACKUP_DIR":     "/backups\x01",
	}
	cfg, err := Load(with(invalid))
	if err != nil {
		t.Fatal(err)
	}
	if e := cfg.Environment; e.Hardware != "" || e.Segments != nil || e.CacheSizeGB != 0 || e.DetailedLog || e.VAAPIDevice != "" ||
		e.RecordingsFolder != "" || e.BackupFolder != "" {
		t.Errorf("invalid values copied: %+v", e)
	}
	for name := range invalid {
		if !slices.ContainsFunc(cfg.Warnings, func(err error) bool { return strings.HasPrefix(err.Error(), name+":") }) {
			t.Errorf("no warning for %s: %v", name, cfg.Warnings)
		}
	}
	if len(cfg.Warnings) != len(invalid) {
		t.Errorf("warnings: %v", cfg.Warnings)
	}
}

// The variables Polyfin no longer reads are listed when they are set, with
// the section of the settings that holds them now.
func TestRetiredVariablesAreListed(t *testing.T) {
	t.Parallel()
	cfg, err := Load(with(map[string]string{"POLYFIN_CACHE_SIZE": "20GB", "POLYFIN_BACKUP_DIR": "/backups", "POLYFIN_HWACCEL": "nvenc"}))
	if err != nil {
		t.Fatal(err)
	}
	want := []Retired{{"POLYFIN_CACHE_SIZE", "Settings › Playback"}, {"POLYFIN_BACKUP_DIR", "Settings › Backups"}}
	if !slices.Equal(cfg.Retired, want) {
		t.Errorf("retired: %v, want %v", cfg.Retired, want)
	}
	if cfg, _ := Load(with(nil)); len(cfg.Retired) != 0 {
		t.Errorf("retired without variables: %v", cfg.Retired)
	}
}

func TestSegmentDatabasesKeepTheOrderOfPreference(t *testing.T) {
	t.Parallel()
	for text, want := range map[string][]string{
		" IntroDB , theintrodb ":            {"introdb", "theintrodb"},
		"PublicMetaDB,introdb,publicmetadb": {"publicmetadb", "introdb"},
		"introdb,introdb":                   {"introdb"},
		"SkipDB,theintrodb":                 {"skipdb", "theintrodb"},
	} {
		cfg, err := Load(with(map[string]string{"POLYFIN_SEGMENTS": text}))
		if err != nil || !slices.Equal(cfg.Environment.Segments, want) {
			t.Errorf("%q: %v, %v; want %v", text, cfg.Environment.Segments, err, want)
		}
	}
	// Not set is nil, none an empty list.
	if cfg, _ := Load(with(nil)); cfg.Environment.Segments != nil {
		t.Errorf("not set: %#v", cfg.Environment.Segments)
	}
	if cfg, _ := Load(with(map[string]string{"POLYFIN_SEGMENTS": "none"})); cfg.Environment.Segments == nil || len(cfg.Environment.Segments) != 0 {
		t.Errorf("none: %#v", cfg.Environment.Segments)
	}
	// Turning the databases off cannot be mixed with naming one.
	if cfg, _ := Load(with(map[string]string{"POLYFIN_SEGMENTS": "none,introdb"})); cfg.Environment.Segments != nil || len(cfg.Warnings) != 1 {
		t.Error("none with a database was accepted")
	}
}

func TestCacheSizesReadAsPeopleWriteThem(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]int{
		"":            0,
		"20GB":        20,
		"500 mb":      1,
		"1.5TB":       1500,
		"8GiB":        9,
		"10g":         11,
		"21474836480": 21,
	} {
		cfg, err := Load(with(map[string]string{"POLYFIN_CACHE_SIZE": text}))
		if err != nil || cfg.Environment.CacheSizeGB != want || len(cfg.Warnings) != 0 {
			t.Errorf("%q: %d %v %v, want %d", text, cfg.Environment.CacheSizeGB, err, cfg.Warnings, want)
		}
	}
	for _, text := range []string{"10XB", "-1GB", "100MB", "GB", "3TB"} {
		if cfg, err := Load(with(map[string]string{"POLYFIN_CACHE_SIZE": text})); err != nil || cfg.Environment.CacheSizeGB != 0 || len(cfg.Warnings) != 1 {
			t.Errorf("%q: %d %v %v", text, cfg.Environment.CacheSizeGB, err, cfg.Warnings)
		}
	}
}

func TestLoadRejectsUnusablePorts(t *testing.T) {
	t.Parallel()
	for _, listen := range []string{":0", ":65536", ":http", "host:"} {
		if _, err := Load(with(map[string]string{"POLYFIN_LISTEN": listen})); err == nil {
			t.Errorf("POLYFIN_LISTEN=%q was accepted", listen)
		}
	}
}

// Polyfin keeps its files in POLYFIN_DATA_DIR, by default a folder of its
// user's own (see TestTheDefaultDataFolderIsTheUsersOwn).
func TestDataFolder(t *testing.T) {
	t.Parallel()
	cfg, err := Load(with(nil))
	if err != nil || !filepath.IsAbs(cfg.DataDir) {
		t.Errorf("default: %q %v", cfg.DataDir, err)
	}
	cfg, err = Load(with(map[string]string{"POLYFIN_DATA_DIR": " " + systemPath("/data/") + " "}))
	if err != nil || cfg.DataDir != systemPath("/data") || cfg.MoveDataDirTo != "" {
		t.Errorf("set: %q, to move to %q, %v", cfg.DataDir, cfg.MoveDataDirTo, err)
	}
	for _, relative := range []string{"data", "./data"} {
		if _, err := Load(with(map[string]string{"POLYFIN_DATA_DIR": relative})); err == nil || !strings.Contains(err.Error(), "POLYFIN_DATA_DIR") {
			t.Errorf("%q: %v", relative, err)
		}
	}
}

// POLYFIN_DATABASE=embedded stands in for the URL; with a URL too, or
// with another value, the configuration is refused.
func TestEmbeddedDatabaseReplacesTheURL(t *testing.T) {
	t.Parallel()
	cfg, err := Load(env(map[string]string{"POLYFIN_DATABASE": " embedded "}))
	if err != nil || !cfg.Embedded || cfg.DatabaseURL != "" {
		t.Fatalf("embedded: %+v, %v", cfg, err)
	}
	if cfg, err := Load(with(nil)); err != nil || cfg.Embedded {
		t.Errorf("URL alone: embedded %v, %v", cfg.Embedded, err)
	}
	for name, values := range map[string]map[string]string{
		"both":        {"POLYFIN_DATABASE": "embedded", "POLYFIN_DATABASE_URL": database},
		"other value": {"POLYFIN_DATABASE": "postgresql"},
		"neither":     {},
	} {
		_, err := Load(env(values))
		if err == nil || !strings.Contains(err.Error(), "POLYFIN_DATABASE") {
			t.Errorf("%s: %v, want an error about POLYFIN_DATABASE", name, err)
		}
	}
}
