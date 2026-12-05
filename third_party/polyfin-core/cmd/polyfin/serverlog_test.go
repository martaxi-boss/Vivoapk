package main

import (
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"testing"
)

// The server's log on standard error is the one System › Logs shows,
// line for line: the secrets of its records are hidden there too, and the
// setup code and the reset PIN, which administrators read there, stay.
func TestStandardErrorIsRedactedAsTheInAppLog(t *testing.T) {
	t.Parallel()
	stderr := &lockedBuffer{}
	log := newServerLog(stderr, slog.LevelInfo)
	log.logger.Warn("An addon could not be read", "error", &url.Error{Op: "Get", URL: "https://addon.example/DEBRID-key-1/manifest.json", Err: errors.New("EOF")})
	log.logger.Warn("PGPASSWORD stays in the environment of the programs Polyfin runs",
		"error", errors.New(`parse "postgresql://polyfin:PG-pass-2@db:5432/polyfin": invalid port`))
	log.logger.Info("A request failed", "header", "Authorization: Bearer TOKEN-3", "form", "client_secret=CS-4&code=AUTHCODE-5")
	log.logger.Warn("No administrator yet: open /admin/ and create one with this setup code", "setup_code", "ABCD-EFGH")
	log.logger.Info("A password reset PIN was made", "user", "root", "pin", "12-34-56")

	written := stderr.String()
	if written != string(log.recent.Contents()) {
		t.Errorf("standard error:\n%s\nSystem › Logs:\n%s", written, log.recent.Contents())
	}
	for _, secret := range []string{"DEBRID-key-1", "PG-pass-2", "TOKEN-3", "CS-4", "AUTHCODE-5"} {
		if strings.Contains(written, secret) {
			t.Errorf("standard error holds %q:\n%s", secret, written)
		}
	}
	for _, kept := range []string{"https://addon.example/", "setup_code=ABCD-EFGH", "pin=12-34-56", "level=WARN"} {
		if !strings.Contains(written, kept) {
			t.Errorf("standard error lost %q:\n%s", kept, written)
		}
	}
	if lines := strings.Count(written, "\n"); lines != 5 {
		t.Errorf("%d lines on standard error:\n%s", lines, written)
	}
}

// POLYFIN_LOG_LEVEL's warn keeps the records below it off standard error,
// for a container whose output is collected: System › Logs keeps them all,
// at info, and at debug with the detailed log. Standard error still reads
// as System › Logs for what it writes, through loggers with their own
// attributes and groups too. error keeps warnings off it as well.
func TestPolyfinLogLevelKeepsStandardErrorToWarningsAndErrors(t *testing.T) {
	t.Parallel()
	stderr := &lockedBuffer{}
	log := newServerLog(stderr, slog.LevelWarn)
	tasks := log.logger.With("task", "refresh").WithGroup("catalog")
	log.logger.Debug("A detail no one asked for")
	log.logger.Info("Polyfin started", "address", "127.0.0.1:8096")
	tasks.Info("A catalog was refreshed", "id", "made-up")
	tasks.Warn("A catalog could not be read", "error", &url.Error{Op: "Get", URL: "https://addon.example/DEBRID-key-1/manifest.json", Err: errors.New("EOF")})
	log.logger.Error("Polyfin could not reach its database")
	log.level.Set(slog.LevelDebug)
	log.logger.Debug("A detail of the detailed log")

	written, kept := stderr.String(), string(log.recent.Contents())
	for _, want := range []string{
		`level=WARN msg="A catalog could not be read" task=refresh catalog.error=`,
		`level=ERROR msg="Polyfin could not reach its database"`,
	} {
		if !strings.Contains(written, want) || !strings.Contains(kept, want) {
			t.Errorf("%q on standard error: %t, in System › Logs: %t", want, strings.Contains(written, want), strings.Contains(kept, want))
		}
	}
	for _, info := range []string{`msg="Polyfin started"`, `msg="A catalog was refreshed" task=refresh catalog.id=made-up`, `msg="A detail of the detailed log"`} {
		if strings.Contains(written, info) || !strings.Contains(kept, info) {
			t.Errorf("%q on standard error: %t, in System › Logs: %t; want it in System › Logs only", info, strings.Contains(written, info), strings.Contains(kept, info))
		}
	}
	if strings.Contains(kept, "A detail no one asked for") || strings.Contains(kept, "DEBRID-key-1") || strings.Contains(written, "DEBRID-key-1") {
		t.Errorf("a debug record before the detailed log, or a secret:\n%s", kept)
	}
	if lines := strings.Count(written, "\n"); lines != 2 {
		t.Errorf("%d lines on standard error, want the warning and the error:\n%s", lines, written)
	}
	if lines := strings.Count(kept, "\n"); lines != 5 {
		t.Errorf("%d lines in System › Logs, want each record once:\n%s", lines, kept)
	}

	quieter := &lockedBuffer{}
	errorsOnly := newServerLog(quieter, slog.LevelError)
	errorsOnly.logger.Warn("A catalog could not be read")
	errorsOnly.logger.Error("Polyfin could not reach its database")
	if written := quieter.String(); strings.Contains(written, "level=WARN") || !strings.Contains(written, "level=ERROR") {
		t.Errorf("standard error at error:\n%s", written)
	}
}

// The setup code reaches standard error whatever POLYFIN_LOG_LEVEL: a new
// server's administrator reads it there, from the container's output or
// Polyfin Desktop, before anyone can open System › Logs. It is kept there
// once too, and the other warnings still follow the level.
func TestTheSetupCodeReachesStandardErrorAtEveryLevel(t *testing.T) {
	t.Parallel()
	const setupCode = `setup_code=ABCD-EFGH`
	for _, level := range []slog.Level{slog.LevelInfo, slog.LevelWarn, slog.LevelError} {
		stderr := &lockedBuffer{}
		log := newServerLog(stderr, level)
		log.logger.Warn("A catalog could not be read")
		log.setupCode("ABCD-EFGH")
		written, kept := stderr.String(), string(log.recent.Contents())
		if strings.Count(written, setupCode) != 1 || strings.Count(kept, setupCode) != 1 {
			t.Errorf("at %s, the setup code on standard error %d times, in System › Logs %d times, want once each:\n%s",
				level, strings.Count(written, setupCode), strings.Count(kept, setupCode), written)
		}
		if warned := strings.Contains(written, "A catalog could not be read"); warned != (level <= slog.LevelWarn) || !strings.Contains(kept, "A catalog could not be read") {
			t.Errorf("at %s, another warning on standard error: %t, in System › Logs: %t", level, warned, strings.Contains(kept, "A catalog could not be read"))
		}
	}
}
