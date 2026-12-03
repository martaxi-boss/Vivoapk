// Command polyfin-desktop is Polyfin Desktop: Polyfin without Docker, on
// Windows, macOS and Linux. An icon in the tray, or the menu bar on macOS,
// starts the database and the server in the background, shows whether
// they run, opens the admin app, the web player and the log folder, and
// quits, stopping them. See docs/desktop.md.
//
// With -headless it runs without the icon, the browser and the login
// item, until it is interrupted: for tests and smokes.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/moodiness/polyfin/internal/desktop"
	"github.com/moodiness/polyfin/internal/desktop/app"
	"github.com/moodiness/polyfin/internal/desktop/keystore"
	"github.com/moodiness/polyfin/internal/desktop/loginitem"
	"github.com/moodiness/polyfin/internal/desktop/tools"
	"github.com/moodiness/polyfin/internal/desktop/update"
	"github.com/moodiness/polyfin/internal/folderlock"
)

// version is set at build time with -ldflags "-X main.version=…": the
// server's version, which the app ships.
var version = "dev"

// DatabasePortVariable gives the cluster a fixed port.
const DatabasePortVariable = "POLYFIN_DESKTOP_DATABASE_PORT"

// quitWait bounds the stop of the server and the database when the app
// quits.
const quitWait = 3 * time.Minute

// quitCommandWait bounds the wait of -quit: the app's stop, and a minute
// more for the app to take the request and end.
const quitCommandWait = quitWait + time.Minute

// The exit codes of -quit, besides 0 once the app has quit, 1 for an
// error and 2 for wrong arguments.
const (
	exitNotRunning   = 3
	exitStillRunning = 4
)

func main() {
	headless := flag.Bool("headless", false, "run without the tray icon, the browser and the login item, until interrupted")
	background := flag.Bool(strings.TrimPrefix(loginitem.Arg, "--"), false, "started with the computer: open no browser")
	showVersion := flag.Bool("version", false, "print the version")
	importKey := flag.String("import-secret-key", "", "store the secret key of the file, another server's, in place of this data folder's, then exit")
	quitRunning := flag.Bool("quit", false, "ask the app running on the data folder to quit, as Quit Polyfin does, and wait until it has: exit code 0 once it has quit, 3 when none runs, 4 when it still runs after 4 minutes")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	if *importKey != "" {
		if err := importSecretKey(*importKey); err != nil {
			fmt.Fprintln(os.Stderr, "polyfin-desktop:", err)
			os.Exit(1)
		}
		return
	}
	if *quitRunning {
		os.Exit(requestQuit())
	}
	if err := run(*headless, *background); err != nil {
		fmt.Fprintln(os.Stderr, "polyfin-desktop:", err)
		os.Exit(1)
	}
}

func run(headless, background bool) error {
	folders, err := desktop.FindFolders()
	if err != nil {
		return err
	}
	install, err := desktop.FindInstall()
	if err != nil {
		return err
	}
	if err := folders.Make(); err != nil {
		return err
	}
	app.RotateLogs(folders.Log())
	logFile, err := os.OpenFile(filepath.Join(folders.Log(), "desktop.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer logFile.Close()
	var out io.Writer = logFile
	if headless {
		out = io.MultiWriter(logFile, os.Stderr)
	}
	logger := slog.New(slog.NewTextHandler(out, nil))
	trayRefused := logLibraries(logger)

	release, err := folderlock.Lock(folders.Lock())
	if errors.Is(err, folderlock.ErrHeld) {
		// Opening the app again opens the admin app.
		logger.Info("Polyfin Desktop already runs: opening the admin app")
		if !headless {
			return desktop.Open(app.AdminURL())
		}
		return err
	}
	if err != nil {
		return err
	}
	defer release()
	// polyfin-desktop -quit asks this app to quit, and the admin app to
	// install the update it offers.
	quitRequested, stopListening, err := app.ListenQuit(folders)
	if err != nil {
		return err
	}
	defer stopListening()
	installRequested, stopInstallListening, err := app.ListenInstall(folders)
	if err != nil {
		return err
	}
	defer stopInstallListening()

	manifest, err := toolsManifest()
	if err != nil {
		return err
	}
	port := 0
	if text := os.Getenv(DatabasePortVariable); text != "" {
		if port, err = strconv.Atoi(text); err != nil || port <= 0 || port > 65535 {
			return fmt.Errorf("%s is not a port: %q", DatabasePortVariable, text)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	options := app.Options{
		Version: version, Install: install, Folders: folders, Keys: keystore.System{}, Tools: manifest, DatabasePort: port,
		OpenSetup: !headless && !background, Open: desktop.Open, Executable: exe, Logger: logger,
		Updates: &update.Checker{Version: version, GOARCH: runtime.GOARCH, Kind: update.KindOf(runtime.GOOS, os.Getenv)},
	}
	if !headless {
		if options.Login, err = loginitem.New(exe); err != nil {
			logger.Warn("Start with the computer is unavailable", "error", err)
		}
	}
	logger.Info("Polyfin Desktop starts", "version", version, "data", folders.Data, "install", install.Dir)
	asked := requests{quit: quitRequested, install: installRequested}
	var relaunch *exec.Cmd
	if headless {
		relaunch = runHeadless(options, logger, asked)
	} else {
		relaunch = runTray(options, logger, asked, trayRefused)
	}
	stopInstallListening()
	stopListening()
	release()
	if relaunch != nil {
		return startAfterQuit(relaunch)
	}
	return nil
}

// requests are what other programs ask the app: polyfin-desktop -quit to
// quit, and the server, for the admin app, to install the update the app
// offers, by its version.
type requests struct {
	quit    <-chan struct{}
	install <-chan string
}

// importSecretKey stores the key of file in place of the data folder's,
// while the app does not run: the server would keep using the old one.
func importSecretKey(file string) error {
	folders, err := desktop.FindFolders()
	if err != nil {
		return err
	}
	if err := folders.Make(); err != nil {
		return err
	}
	release, err := folderlock.Lock(folders.Lock())
	if err != nil {
		if errors.Is(err, folderlock.ErrHeld) {
			return errors.New("quit Polyfin Desktop first")
		}
		return err
	}
	defer release()
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if err := keystore.Replace(keystore.System{}, keystore.Account(folders.Data), strings.TrimSpace(string(data))); err != nil {
		return err
	}
	fmt.Println("The secret key is stored: Polyfin uses it from its next start.")
	return nil
}

// toolsManifest is the pinned downloads of this system, or those of the
// manifest ManifestVariable names.
func toolsManifest() (tools.Manifest, error) {
	if file := os.Getenv(tools.ManifestVariable); file != "" {
		return tools.Load(file)
	}
	manifest, ok := tools.Pinned(runtime.GOOS, runtime.GOARCH)
	if !ok {
		return tools.Manifest{}, fmt.Errorf("no FFmpeg build is pinned for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	return manifest, nil
}

// runHeadless runs until an interrupt, or a request to quit, then stops
// everything. An install the admin app asks for is installed as the
// tray's Install Polyfin <version> does: it returns what to start once the
// app has quit, nil when nothing is.
func runHeadless(options app.Options, logger *slog.Logger, asked requests) *exec.Cmd {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var mu sync.Mutex
	var last app.Phase
	options.Changed = func(s app.Status) {
		mu.Lock()
		defer mu.Unlock()
		if s.Phase != last {
			last = s.Phase
			logger.Info("Polyfin Desktop", "phase", s.Phase, "percent", s.Percent)
		}
	}
	a := app.New(options)
	a.Start()
	for {
		select {
		case <-ctx.Done():
			logger.Info("Quitting")
		case <-asked.quit:
			logger.Info("Quitting, as polyfin-desktop -quit asked")
		case version := <-asked.install:
			if !offers(a, version, logger) {
				continue
			}
			// A failure is logged, and Polyfin runs on.
			relaunch, err := a.InstallUpdate(ctx)
			if err != nil {
				continue
			}
			quit(a)
			logger.Info("Polyfin Desktop quit to start the new version")
			return relaunch
		case previous := <-a.RolledBack():
			quit(a)
			logger.Info("Polyfin Desktop quit to start the previous version")
			return previous
		}
		quit(a)
		logger.Info("Polyfin Desktop quit")
		return nil
	}
}

// offers tells whether the app offers version while Polyfin runs, as the
// tray's Install Polyfin <version> shows it, for an install the admin app
// asks: one of another version, or while Polyfin does not run, is
// ignored.
func offers(a *app.App, version string, logger *slog.Logger) bool {
	s := a.Status()
	if s.Offer == nil || s.Offer.Version != version || s.Phase != app.Running {
		logger.Warn("The admin app asked to install a version that is not offered now", "version", version)
		return false
	}
	logger.Info("Installing the new version, as the admin app asked", "version", version)
	return true
}

// logLibraries sends what libraries write with the standard log package,
// such as the tray's errors, to the app's log as warnings: an app without
// a console has nowhere else to show them. The channel it returns is
// closed once the tray's library writes that it gave up on the icon.
func logLibraries(logger *slog.Logger) <-chan struct{} {
	h := &libraryHandler{Handler: logger.Handler(), refused: make(chan struct{}), once: &sync.Once{}}
	slog.SetDefault(slog.New(h))
	slog.SetLogLoggerLevel(slog.LevelWarn)
	return h.refused
}

// trayRefusals begin the lines the tray's library writes on Windows when
// it cannot make the icon. It then returns before the icon's onReady, and
// never tries again: the icon will not show.
var trayRefusals = []string{"systray error: unable to init instance:", "systray error: unable to create menu:"}

// libraryHandler passes the libraries' lines on, and closes refused at the
// first of trayRefusals.
type libraryHandler struct {
	slog.Handler
	refused chan struct{}
	once    *sync.Once
}

func (h *libraryHandler) Handle(ctx context.Context, r slog.Record) error {
	for _, refusal := range trayRefusals {
		if strings.HasPrefix(r.Message, refusal) {
			h.once.Do(func() { close(h.refused) })
		}
	}
	return h.Handler.Handle(ctx, r)
}

func (h *libraryHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &libraryHandler{Handler: h.Handler.WithAttrs(attrs), refused: h.refused, once: h.once}
}

func (h *libraryHandler) WithGroup(name string) slog.Handler {
	return &libraryHandler{Handler: h.Handler.WithGroup(name), refused: h.refused, once: h.once}
}

// quit stops the server and the database, waiting for them.
func quit(a *app.App) {
	ctx, cancel := context.WithTimeout(context.Background(), quitWait)
	defer cancel()
	a.Stop(ctx)
}

// requestQuit asks the app running on the data folder to quit, and waits
// until it has, returning the exit code of -quit.
func requestQuit() int {
	folders, err := desktop.FindFolders()
	if err != nil {
		fmt.Fprintln(os.Stderr, "polyfin-desktop:", err)
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), quitCommandWait)
	defer cancel()
	err = app.RequestQuit(ctx, folders)
	switch {
	case err == nil:
		fmt.Println("Polyfin Desktop has quit.")
		return 0
	case errors.Is(err, app.ErrNotRunning):
		fmt.Fprintln(os.Stderr, "polyfin-desktop:", err)
		return exitNotRunning
	case errors.Is(err, app.ErrStillRunning):
		fmt.Fprintln(os.Stderr, "polyfin-desktop:", err)
		return exitStillRunning
	}
	fmt.Fprintln(os.Stderr, "polyfin-desktop:", err)
	return 1
}

// startAfterQuit starts the new app, or the system's package installer,
// once this one let its data folder go.
func startAfterQuit(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
