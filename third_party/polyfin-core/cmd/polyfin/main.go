// Command polyfin runs the Polyfin server.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/activity"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/admin"
	"github.com/moodiness/polyfin/internal/anime"
	"github.com/moodiness/polyfin/internal/appimport"
	"github.com/moodiness/polyfin/internal/appimport/nuvio"
	stremioimport "github.com/moodiness/polyfin/internal/appimport/stremio"
	"github.com/moodiness/polyfin/internal/audiosegments"
	"github.com/moodiness/polyfin/internal/backup"
	"github.com/moodiness/polyfin/internal/bandwidth"
	"github.com/moodiness/polyfin/internal/boxset"
	"github.com/moodiness/polyfin/internal/collections"
	"github.com/moodiness/polyfin/internal/commercials"
	"github.com/moodiness/polyfin/internal/config"
	"github.com/moodiness/polyfin/internal/crashes"
	"github.com/moodiness/polyfin/internal/database"
	"github.com/moodiness/polyfin/internal/desktop/tools"
	"github.com/moodiness/polyfin/internal/discovery"
	"github.com/moodiness/polyfin/internal/dlna"
	"github.com/moodiness/polyfin/internal/forwarded"
	"github.com/moodiness/polyfin/internal/hls"
	"github.com/moodiness/polyfin/internal/homerows"
	"github.com/moodiness/polyfin/internal/importlinks"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/jellyfin"
	"github.com/moodiness/polyfin/internal/jellyfinimport"
	"github.com/moodiness/polyfin/internal/letterboxd"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/localfiles"
	"github.com/moodiness/polyfin/internal/logs"
	"github.com/moodiness/polyfin/internal/loudness"
	"github.com/moodiness/polyfin/internal/lyrics"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/mediasegments"
	"github.com/moodiness/polyfin/internal/megaott"
	"github.com/moodiness/polyfin/internal/metrics"
	"github.com/moodiness/polyfin/internal/moonfin"
	"github.com/moodiness/polyfin/internal/notifications"
	"github.com/moodiness/polyfin/internal/ocr"
	"github.com/moodiness/polyfin/internal/pace"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/playlists"
	"github.com/moodiness/polyfin/internal/plays"
	"github.com/moodiness/polyfin/internal/preferences"
	"github.com/moodiness/polyfin/internal/process"
	"github.com/moodiness/polyfin/internal/quickconnect"
	"github.com/moodiness/polyfin/internal/ratings"
	"github.com/moodiness/polyfin/internal/recordings"
	"github.com/moodiness/polyfin/internal/reminders"
	"github.com/moodiness/polyfin/internal/remuxdb"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/server"
	"github.com/moodiness/polyfin/internal/silo"
	"github.com/moodiness/polyfin/internal/smartlists"
	"github.com/moodiness/polyfin/internal/source"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/tasks"
	"github.com/moodiness/polyfin/internal/taste"
	"github.com/moodiness/polyfin/internal/themecopy"
	"github.com/moodiness/polyfin/internal/throttle"
	"github.com/moodiness/polyfin/internal/thumbnails"
	"github.com/moodiness/polyfin/internal/tmdb"
	"github.com/moodiness/polyfin/internal/torrent"
	"github.com/moodiness/polyfin/internal/trackers"
	"github.com/moodiness/polyfin/internal/updates"
	"github.com/moodiness/polyfin/internal/updatetool"
	"github.com/moodiness/polyfin/internal/userdata"
	"github.com/moodiness/polyfin/internal/virtualtv"
	"github.com/moodiness/polyfin/internal/watchlist"
	"github.com/moodiness/polyfin/internal/workfolder"
	webui "github.com/moodiness/polyfin/web"
)

// version is set at build time with -ldflags "-X main.version=…".
var version = "dev"

const (
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 15 * time.Second
	// Failed password and setup code attempts allowed per client address.
	signInFailures = 10
	signInWindow   = 15 * time.Minute
)

const usage = `Usage: polyfin [command]

Commands:
  serve        Start the server (default)
  healthcheck  Exit 0 when the server at POLYFIN_LISTEN answers /healthz within 3 seconds, 1 otherwise
  version      Print the version
  help         Show this help

Environment:
  POLYFIN_DATABASE_URL  PostgreSQL URL (required, unless POLYFIN_DATABASE is embedded)
  POLYFIN_DATABASE      embedded: run PostgreSQL 18 in the folder postgresql of POLYFIN_DATA_DIR, with the server programs found in PATH, instead of POLYFIN_DATABASE_URL (default: none)
  POLYFIN_SECRET_KEY    key the stored keys and tokens are encrypted with: 32 bytes in base64, from openssl rand -base64 32 (default: none, stored unencrypted)
  POLYFIN_DATA_DIR      absolute path of the folder Polyfin keeps its files in: the cache, and the default recordings and backups folders (default: polyfin-server in the configuration folder of the user Polyfin runs as)
  POLYFIN_LISTEN        HTTP address (default :8096)
  POLYFIN_FFPROBE       ffprobe executable (default ffprobe, from PATH)
  POLYFIN_FFMPEG        FFmpeg executable (default ffmpeg, from PATH)
  POLYFIN_TESSERACT     Tesseract executable picture subtitles are read into text with (default tesseract, from PATH)
  POLYFIN_TESSDATA_DIR  folder of Tesseract .traineddata files for languages Tesseract's own data lacks (default: none)
  POLYFIN_FONTS_DIR     fallback fonts for subtitles and generated images (default /usr/share/fonts)
  POLYFIN_WEB_DIR       jellyfin-web, served at /web/ (default /usr/share/polyfin/jellyfin-web)

Every other option is a setting of the admin app.
`

// exitRestart is the exit code of a restart asked in the admin app,
// EX_TEMPFAIL: not 0, so that a restart policy that restarts only what
// failed starts Polyfin again.
const exitRestart = 75

// errRestart is serve's end when an administrator restarted Polyfin.
var errRestart = errors.New("restart")

func main() {
	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	switch command {
	case "serve":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		// The environment Polyfin is started with: runServe takes the
		// variables that hold its credentials out of it, and a start
		// again gives the new Polyfin all of it.
		environ := os.Environ()
		code, again := runServeConfigured(ctx, os.Getenv, environ, true)
		stop()
		if again {
			err := startAgain(environ)
			fmt.Fprintln(os.Stderr, "polyfin: start again after the restore:", err)
			code = 1
		}
		if code != 0 {
			os.Exit(code)
		}
	case "healthcheck":
		if err := healthcheck(os.Getenv, healthcheckTimeout); err != nil {
			fmt.Fprintln(os.Stderr, "polyfin: healthcheck:", err)
			os.Exit(1)
		}
	case "version":
		fmt.Println(version)
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "polyfin: unknown command %q\n\n%s", command, usage)
		os.Exit(2)
	}
}

// runServe runs polyfin serve until it stops, with the database it runs
// itself when POLYFIN_DATABASE is embedded, and returns the exit code,
// and whether to start again after a restore. Its own database is stopped
// before it returns: after the restore, and before a start again. environ
// is the environment this process was started with, in os.Environ's form.
// runServe retains the original entrypoint for upstream unit tests.
func runServe(ctx context.Context, getenv func(string) string, environ []string) (code int, again bool) {
	return runServeConfigured(ctx, getenv, environ, false)
}

// The compiled executable always requires the commercial adapter.
func runServeConfigured(ctx context.Context, getenv func(string) string, environ []string, commercial bool) (code int, again bool) {
	cfg, err := config.Load(getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "polyfin:", logs.Redact(err.Error()))
		return 1, false
	}
	var resolver *megaott.Resolver
	if commercial {
		resolver, err = loadVivoAPK(cfg, getenv)
		if err != nil {
			fmt.Fprintln(os.Stderr, "vivoapk:", err)
			return 1, false
		}
	}
	log := newServerLog(os.Stderr, cfg.LogLevel)
	// The configuration is read: the variables that hold Polyfin's
	// credentials leave its environment before it runs any program, so
	// that FFmpeg, ffprobe and Tesseract, which read what sources send,
	// and every other program it runs, inherit none of them.
	forgetCredentials(environ)
	if carried, err := carryPassword(cfg.DatabaseURL, environ); err != nil {
		log.logger.Warn("PGPASSWORD stays in the environment of the programs Polyfin runs", "error", err)
	} else {
		cfg.DatabaseURL = carried
	}
	if cfg.Embedded {
		db, err := startEmbedded(ctx, getenv("PATH"), cfg.DataDir, log.logger)
		if err != nil {
			if ctx.Err() != nil && errors.Is(err, context.Canceled) {
				return 0, false
			}
			fmt.Fprintln(os.Stderr, "polyfin:", logs.Redact(err.Error()))
			return 1, false
		}
		defer db.stop()
		cfg.DatabaseURL = db.url()
	}
	var restore pendingRestore
	err = serve(ctx, cfg, environ, &restore, log, resolver)
	// A restart from the admin app exits once Polyfin has stopped, as
	// on a signal, with exitRestart: Docker's restart policies, on-failure
	// included, systemd's Restart=on-failure and Polyfin Desktop start a
	// process that failed again, where 0 would leave on-failure down.
	if errors.Is(err, errRestart) {
		fmt.Fprintln(os.Stderr, "polyfin: stopped to restart, as an administrator asked: exit code", exitRestart)
		return exitRestart, false
	}
	// A stop requested while waiting for PostgreSQL is not a failure.
	interrupted := ctx.Err() != nil && errors.Is(err, context.Canceled)
	// Polyfin stopped to restore a backup: it starts again afterwards,
	// unless asked to stop meanwhile.
	if commercial && restore.plan != nil {
		fmt.Fprintln(os.Stderr,"vivoapk: database restore is disabled for shared PostgreSQL")
		return 1,false
	}
	restart := err == nil && restore.plan != nil && ctx.Err() == nil
	if restart {
		restoreBackup(ctx, restore)
		restart = ctx.Err() == nil
	}
	if err != nil && !interrupted {
		fmt.Fprintln(os.Stderr, "polyfin:", logs.Redact(err.Error()))
		return 1, false
	}
	return 0, restart
}

// forgetCredentials takes the variables of environ that hold a credential
// of Polyfin's (see config.Credentials) out of this process's environment,
// which the programs it runs inherit.
func forgetCredentials(environ []string) {
	for _, name := range config.Credentials(environ) {
		_ = os.Unsetenv(name)
	}
	forgetVivoAPKCredentials(environ)
}

// serverLog is the server's log: its records, at level, which follows the
// settings' detailed log once they are loaded, go to recent, the lines
// administrators read in System › Logs and from Jellyfin apps, and to
// standard error, both redacted alike (see logs.NewEchoingRing), unless
// POLYFIN_LOG_LEVEL keeps them off it (see newServerLog).
type serverLog struct {
	logger *slog.Logger
	// echoed writes its records to standard error too, whatever
	// POLYFIN_LOG_LEVEL: the setup code, which System › Logs cannot show
	// before an administrator exists, and which Docker users and Polyfin
	// Desktop read there.
	echoed *slog.Logger
	level  *slog.LevelVar
	recent *logs.Ring
}

// newServerLog makes the server's log, at the info level, writing to
// stderr the records at stderrLevel or above: POLYFIN_LOG_LEVEL's warn
// or error leaves the others to System › Logs, for a container whose
// output is collected. Its info or debug writes every record kept there.
func newServerLog(stderr io.Writer, stderrLevel slog.Level) serverLog {
	level := new(slog.LevelVar)
	recent := logs.NewEchoingRing(logs.Capacity, stderr)
	options := &slog.HandlerOptions{Level: level}
	echoed := slog.NewTextHandler(recent, options)
	var handler slog.Handler = echoed
	if stderrLevel > slog.LevelInfo {
		handler = echoedFrom{kept: slog.NewTextHandler(recent.Unechoed(), options), echoed: echoed, level: stderrLevel}
	}
	return serverLog{logger: slog.New(handler), echoed: slog.New(echoed), level: level, recent: recent}
}

// setupCode logs a new server's setup code, on standard error whatever
// POLYFIN_LOG_LEVEL: it is where the code is read before anyone can open
// System › Logs, which keeps it too.
func (l serverLog) setupCode(code string) {
	l.echoed.Warn("No administrator yet: open /admin/ and create one with this setup code", "setup_code", code)
}

// echoedFrom handles a record with echoed, which writes it to the ring and
// standard error, at level or above, and with kept, which writes it to the
// ring alone, below it: each record is formatted and redacted once.
type echoedFrom struct {
	kept, echoed slog.Handler
	level        slog.Level
}

func (h echoedFrom) Enabled(ctx context.Context, level slog.Level) bool {
	return h.kept.Enabled(ctx, level)
}

func (h echoedFrom) Handle(ctx context.Context, record slog.Record) error {
	if record.Level >= h.level {
		return h.echoed.Handle(ctx, record)
	}
	return h.kept.Handle(ctx, record)
}

func (h echoedFrom) WithAttrs(attrs []slog.Attr) slog.Handler {
	return echoedFrom{kept: h.kept.WithAttrs(attrs), echoed: h.echoed.WithAttrs(attrs), level: h.level}
}

func (h echoedFrom) WithGroup(name string) slog.Handler {
	return echoedFrom{kept: h.kept.WithGroup(name), echoed: h.echoed.WithGroup(name), level: h.level}
}

// serve runs Polyfin until ctx ends, until an administrator restores a
// backup, or restarts Polyfin: restore then holds what Restore needs, once
// every part of Polyfin has stopped, and errRestart tells a restart.
// environ is the environment this process was started with, which the
// admin app lists the variables of.
func serve(ctx context.Context, cfg config.Config, environ []string, restore *pendingRestore, log serverLog, commercial ...*megaott.Resolver) error {
	var resolver *megaott.Resolver
	if len(commercial) != 0 {
		resolver = commercial[0]
	}
	started := time.Now()
	// Everything Polyfin runs in the background ends with ctx, or when it
	// stops to restore a backup.
	ctx, stopAll := context.WithCancel(ctx)
	defer stopAll()
	level, recent, logger := log.level, log.recent, log.logger
	for _, warning := range cfg.Warnings {
		logger.Warn("A variable copied into the settings has a value that is not valid: it is not copied", "error", warning)
	}
	for _, retired := range cfg.Retired {
		logger.Info(retired.Name+" is no longer read: its value is a setting, under "+retired.Section, "variable", retired.Name)
	}
	// Before anything is cached: Go's soft memory limit, from the
	// container's, and the memory caches' budgets that follow it.
	limitMemory(logger)
	// The programs Polyfin runs, FFmpeg above all, end with it even when it
	// is killed (see process.KillChildrenOnExit).
	if err := process.KillChildrenOnExit(); err != nil {
		logger.Warn("The programs Polyfin runs may outlive it if it is killed", "error", err)
	}
	// The data folder is made for Polyfin's user alone. The default one
	// of earlier versions is not used when another account made it or can
	// write into it; a folder that was chosen is, and its fault is told.
	dataFolderFault, err := prepareDataFolder(cfg, logger)
	if err != nil {
		return err
	}
	// A crash of this run is written to the data folder too, for the next
	// start to tell; the last run's, if any, is told once the notifications
	// are made, below.
	crashed, err := crashes.Watch(cfg.DataDir)
	if err != nil {
		logger.Warn("A crash of Polyfin would not be kept", "error", err)
	}
	adminApp, err := webui.Assets()
	if err != nil {
		return err
	}

	pool, err := database.Connect(ctx, cfg.DatabaseURL, logger)
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()
	if resolver != nil {
		if err := verifyNativeSchema(ctx, pool); err != nil {
			return err
		}
	}
	if err := database.Migrate(ctx, pool, logger); err != nil {
		return fmt.Errorf("migrate the database: %w", err)
	}
	if resolver!=nil{if err:=resolver.BindRetryState(ctx,pool);err!=nil{return errors.New("vivoapk: persistent provider retry state unavailable")}}
	serverID, err := database.ServerID(ctx, pool)
	if err != nil {
		return err
	}
	box, err := secrets.New(cfg.SecretKey)
	if err != nil {
		return fmt.Errorf("POLYFIN_SECRET_KEY: %w", err)
	}
	if err := box.Prepare(ctx, pool, logger); err != nil {
		return fmt.Errorf("seal the stored secrets: %w", err)
	}
	if resolver != nil {
		// No commercial instance may start against old plaintext Xtream
		// channel rows. A fresh native schema imports them sealed.
		var unsealed bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM iptv_entries e
			JOIN addons a ON a.id=e.addon_id JOIN users u ON u.id=a.owner_id
			WHERE a.kind='xtream' AND u.provider_issuer=$1 AND e.url NOT LIKE 'enc:v1:%'
			UNION ALL SELECT 1 FROM vivoapk_live_routes r
			WHERE r.url NOT LIKE 'enc:v1:%')`,
			accounts.MegaOTTIssuer).Scan(&unsealed); err != nil || unsealed {
			return errors.New("vivoapk: commercial stream storage requires sealed addresses")
		}
	}
	store, err := accounts.Open(ctx, pool, accounts.Sealing(box))
	if err != nil {
		return fmt.Errorf("load settings: %w", err)
	}
	// The variables that were options are copied into the settings once;
	// the settings decide from then on.
	if err := store.AdoptEnvironment(ctx, cfg.Environment); err != nil {
		return fmt.Errorf("copy the environment variables into the settings: %w", err)
	}
	if resolver != nil {
		if _, err := store.UpdateSettings(ctx, megaott.Policy(store.Settings())); err != nil {
			return errors.New("vivoapk: native settings policy refused")
		}
	}
	store.FollowLogLevel(level, slog.LevelInfo)
	prepareFolders(store.Settings(), cfg.DataDir, logger)
	setupRequired := store.SetupRequired
	if resolver != nil {
		setupRequired = func(context.Context) (bool, error) { return false, nil }
	}
	var setupCode string
	if required, err := setupRequired(ctx); err != nil {
		return err
	} else if required {
		setupCode = admin.NewSetupCode()
		log.setupCode(setupCode)
	}

	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	quickConnect := quickconnect.New()
	signIns := throttle.New(signInFailures, signInWindow)
	// Share links asked for that do not exist are counted apart, with the
	// same limits: they never refuse a sign-in, nor wrong passwords a link.
	shareLinks := throttle.New(signInFailures, signInWindow)
	// Failed sign-ins and reset PINs that a page of another site had the
	// browser send to the Jellyfin API are counted apart too, with the
	// same limits: such a page never refuses the visitor's own sign-ins.
	crossSiteSignIns := throttle.New(signInFailures, signInWindow)
	// The client of a request is read behind the known proxies, for every
	// route; System › Health names the proxies missing from them. Their
	// host names are resolved now, at each change of the settings, every
	// minute, and when an unknown address forwards requests.
	proxies := forwarded.New(store.KnownProxies, nil)
	proxies.Watch(ctx, store.KnownProxyNames, store.SettingsChanged)
	// Jellyfin apps that look for servers on the local network find this
	// one, while the settings turn it on; a port another server uses is
	// told in System › Health, and never stops the start.
	localDiscovery := discovery.Start(ctx, discovery.Options{
		Port:     cfg.DiscoveryPort,
		HTTP:     listener.Addr().(*net.TCPAddr),
		ServerID: serverID,
		Settings: func() discovery.Settings {
			settings := store.Settings()
			return discovery.Settings{Enabled: settings.LocalDiscovery, Name: settings.ServerName, Address: settings.LocalAddress}
		},
		Changed:     store.SettingsChanged,
		InContainer: discovery.InContainer(),
		Logger:      logger,
	})
	// HTTPS is served next to HTTP while the settings turn it on, on a
	// port of its own, from the start of the HTTP server on; a port it
	// cannot listen on, certificate files it cannot read and renewals that
	// fail are told in System › Health, and HTTP keeps working whatever
	// happens to them.
	secure := newHTTPS(cfg, store, pool, box, logger)
	addonClient := stremio.NewClient(version)
	addonStore := addons.New(pool, addonClient, addons.Sealing(box))
	// Addons and libraries are answered from memory while their changes
	// are followed.
	go addonStore.Watch(ctx, logger)
	secret, err := database.Secret(ctx, pool)
	if err != nil {
		return err
	}
	// With POLYFIN_SECRET_KEY, what signs is derived from the key and
	// the stored secret, which then signs nothing by itself.
	secret = box.SigningSecret(secret)
	if _, err := exec.LookPath(cfg.FFprobe); err != nil {
		logger.Warn("ffprobe was not found: nothing can be played until it is installed", "ffprobe", cfg.FFprobe)
	}
	if _, err := exec.LookPath(cfg.FFmpeg); err != nil {
		logger.Warn("FFmpeg was not found: apps that cannot play a file as it is cannot play it", "ffmpeg", cfg.FFmpeg)
	}
	// The segments of conversions, the files being read and the cache go
	// in the folders the settings chose, read once, now: a folder chosen
	// applies at the next start. One Polyfin cannot write into is told in
	// System › Health, and the cache in the data folder takes its place
	// meanwhile. The folders of that cache this run leaves unused are
	// removed, those chosen before left as they are.
	work := config.ChooseFolders(cfg.DataDir, store.Settings())
	for _, unwritable := range work.Unwritable {
		logger.Warn("A folder the settings choose cannot be written into: the data folder's cache is used instead until the next start",
			"folder", unwritable.Name, "path", unwritable.Folder, "error", unwritable.Err)
	}
	// A folder chosen that holds, under the name of a folder emptied at
	// start, files Polyfin did not make is left as it is and told the same
	// way: only the folders Polyfin made are emptied (see workfolder).
	for _, occupied := range work.Occupied {
		logger.Warn("A folder the settings choose holds files Polyfin did not make where it would empty a folder at start: "+
			"it is left as it is, and the data folder's cache is used instead until the next start",
			"folder", occupied.Name, "path", occupied.Folder, "holds", occupied.Holds)
	}
	if err := work.ClearUnused(cfg.DataDir); err != nil {
		logger.Warn("The folders of the data folder's cache left unused could not be removed", "error", err)
	}
	if err := work.MarkOwn(cfg.DataDir); err != nil {
		logger.Warn("The folders of the data folder's cache emptied at start could not be marked as Polyfin's", "error", err)
	}
	sources, err := source.New(work.Sources(), func() source.Policy { return playback.SourcePolicy(store.Settings()) }, addonClient, logger)
	if err != nil {
		return fmt.Errorf("prepare the source cache: %w", err)
	}
	defer sources.Close()
	segments, err := hls.NewManager(cfg.FFmpeg, work.Segments(), logger)
	if err != nil {
		return fmt.Errorf("prepare the segment directory: %w", err)
	}
	defer segments.Close()
	// NVENC with an NVIDIA driver older than 610 takes the FFmpeg built for
	// such drivers, downloaded into the data folder's tools when it needs
	// it, where Polyfin Desktop keeps its own FFmpeg too.
	if manifest, ok, err := tools.OlderDriverManifest(runtime.GOOS, runtime.GOARCH); err != nil {
		logger.Warn("The manifest of the FFmpeg for NVIDIA drivers older than 610 cannot be read", "variable", tools.OlderDriverVariable, "error", err)
	} else if ok {
		segments.UseOlderDriverFFmpeg(tools.OlderDriver(filepath.Join(cfg.DataDir, "tools"), manifest))
	}
	settings := store.Settings()
	// The timings of the GPU and the processor of the last days, kept in
	// the data folder, apply as soon as the GPU is chosen.
	segments.UseTimings(filepath.Join(cfg.DataDir, "gpu-timings.json"))
	segments.SelectHardware(settings.HardwareAcceleration, settings.VAAPIDevice)
	lib := library.New(pool, addonStore, addonClient, logger, store.Settings)
	if resolver != nil {
		lib.UseChannelsOnly()
	}
	// The reads no request waits for any more, such as a genre page's
	// catalogs, end as Polyfin stops.
	lib.EndWith(ctx)
	// A removal deletes, in its transaction, what the addon brought to the
	// library and settings beyond its own tables; a manifest that renames
	// catalogs has what names them follow, in its own.
	addonStore.SetCleanup(lib.CleanRemoved)
	addonStore.SetCarry(lib.CarryRenamed)
	// What is kept of a source follows where the source is, on a local
	// network or on the internet, as soon as that changes. The sources
	// installed before Polyfin kept it are told now, without waiting for
	// an administrator: by their address first, then by reading them.
	addonStore.SetReconfine(lib.Reconfine)
	go addonStore.LocateSources(ctx, logger)
	channels := iptv.New(pool, addonStore, addonClient, logger, store.Settings)
	lib.UseIPTV(channels)
	// Anime named by AniDB, Kitsu or MyAnimeList, as Simkl's history and
	// anime addons name them, are mapped to IMDb and TVDB from two lists
	// kept in the data folder. Stream addons that accept other identifiers
	// than a title's are asked by those the mapping gives.
	animeMapping := anime.New(anime.Options{Dir: filepath.Join(cfg.DataDir, "anime"), Version: version, Logger: logger})
	defer animeMapping.Close()
	lib.UseAnime(animeMapping)
	channels.OnChange(lib.LineupChanged)
	// A source that describes its titles after each download has those
	// that need it described in the background, a user's own source with
	// that user's addons.
	channels.UseDescribe(lib.QueueTitleDescriptions)
	lib.UseUsers(store.User)
	// Find tuners asks the local networks for HDHomeRun tuners on their
	// port, or only the addresses POLYFIN_HDHOMERUN_ADDRESSES gives.
	channels.UseTunerDiscovery(cfg.HDHomeRunPort, cfg.HDHomeRunAddresses...)
	// Movies and series show the ratings MDBList gives them while the
	// settings hold the server's key, looked up in the background.
	titleRatings := ratings.New(pool, ratings.MDBList, version, logger, store.Settings)
	defer titleRatings.Close()
	lib.UseRatings(titleRatings)
	// Edit images searches TMDB's images, and people are looked up on TMDB,
	// while the settings hold the server's TMDB key.
	imageSearch := tmdb.New(tmdb.API, tmdb.Images, version, store.Settings)
	lib.UseTMDB(imageSearch)
	// Silo's apps show the TMDB collections of movies as box sets, learnt
	// in the background while the settings hold the server's TMDB key.
	// What Polyfin learns from TMDB in the background waits its turn in one
	// queue, at TMDB's pace: box sets, and titles' credits, which make
	// their people.
	tmdbLookups := tmdb.NewQueue(imageSearch, tmdb.QueueOptions{Logger: logger})
	defer tmdbLookups.Close()
	movieCollections := boxset.New(pool, imageSearch, boxset.Options{Catalog: lib, Queue: tmdbLookups, Logger: logger})
	defer movieCollections.Close()
	lib.UseTitleCredits(tmdbLookups)
	// Local folders match their files through the library's searches of
	// the metadata addons, and TMDB's when every addon's search fails.
	folders := localfiles.New(pool, addonStore, lib, logger, store.Settings, box)
	defer folders.Close()
	lib.UseLocal(folders)
	folders.UseTMDB(imageSearch)
	folders.UseTools(cfg.FFprobe, cfg.FFmpeg)
	// The loudness of songs without a gain is measured two at a time, those
	// of local folders and those of music addons together.
	meter := loudness.NewMeter(cfg.FFmpeg)
	folders.UseMeter(meter)
	folders.UseToneMapping(segments.HasFilters("zscale", "tonemap"))
	folders.Watch()
	if err := lib.SpoolGuidesIn(work.Guides()); err != nil {
		return fmt.Errorf("prepare the guide directory: %w", err)
	}
	activityLog := activity.New(pool, store.Settings, logger)
	registry := tasks.New(logger)
	registerTasks(registry, store, activityLog, lib, channels, addonStore, logger)
	registry.Register(emptySourceCacheTask(sources, logger))
	registry.Register(timeGraphicsCardTask(segments))
	segments.UseOtherWork(registry.HeavyRunning)
	player, err := playback.New(pool, addonClient, cfg.FFprobe, playback.NewSigner(secret), sources, segments, lib.Renew, logger, store.Settings)
	if err != nil {
		return err
	}
	defer player.Close()
	// What playbacks receive from sources and send to apps, sampled every
	// second for Now playing (see the bandwidth package).
	received, sent := bandwidth.New(), bandwidth.New()
	player.CountReceived(received)
	go received.Run(ctx)
	go sent.Run(ctx)
	// The files of local folders are read through the loopback interface,
	// as the addons' files are; FFmpeg reads their discs and disc images
	// itself.
	folders.UseFiles(player.LocalFiles(folders.Open), player.LocalInputs(folders))
	player.LocalSources(folders.Source)
	// The channels Polyfin airs from the library's titles are listed with
	// the other channels, and play their playout, which airs their
	// programmes from what the server's addons and local folders list.
	ownChannels := virtualtv.New(pool)
	lib.UseVirtual(virtualChannels{store: ownChannels, player: player})
	player.UsePlayouts(playouts{store: ownChannels, lib: lib})
	// Torrent streams are read from their swarms while they play, over the
	// route the settings set alone, their pieces within a quarter of the
	// source cache's space, which counts them. DHT lookups start from the
	// bootstrap nodes clients use, over a route that carries UDP.
	torrents, err := torrent.New(torrent.Config{Settings: func() torrent.Settings { return playback.TorrentSettings(store.Settings()) },
		Dir: work.Torrents(), Budget: func() int64 { return playback.SourcePolicy(store.Settings()).Limit / 4 },
		Bootstrap: torrent.BootstrapNodes, Logger: logger})
	if err != nil {
		return fmt.Errorf("prepare the torrent directory: %w", err)
	}
	defer torrents.Close()
	sources.Share(torrents.Usage)
	player.Torrents(torrents)
	// A disc image whose UDF file system is laid out in a way Polyfin does
	// not read, as those of rewritable and write-once media are, is read
	// through FFmpeg to tell a Blu-ray disc's.
	folders.UseProbe(player.ProbesInput)
	// A folder whose address, credentials or host key changed has its
	// versions that could not be read tried again at once.
	folders.UseRetry(player.Retry)
	// Picture subtitles are read into text with Tesseract, as the settings
	// ask: those of the versions played, and of the videos scans find. The
	// files written meanwhile go in the cache folder, emptied at start, as
	// the system's temporary folder is read-only in the image's container.
	ocrDir := work.OCR()
	if err := workfolder.OCR.Empty(ocrDir); err != nil {
		return fmt.Errorf("prepare the OCR directory: %w", err)
	}
	player.UseTesseract(cfg.FFmpeg, ocrDir, &ocr.Tesseract{Path: cfg.Tesseract, DataDir: cfg.TessdataDir, TempDir: ocrDir})
	// The data of the languages Tesseract lacks is downloaded into
	// POLYFIN_TESSDATA_DIR from Health, or by itself as the settings ask.
	player.FetchLanguagesWith(&ocr.Downloader{Dir: cfg.TessdataDir, URL: cfg.TessdataURL})
	folders.UseScanned(player.QueueScanned)
	if _, err := exec.LookPath(cfg.Tesseract); err != nil && store.Settings().SubtitleOCR != "off" {
		logger.Warn("Tesseract was not found: picture subtitles are not read into text", "tesseract", cfg.Tesseract)
	}
	registerLocalFoldersTask(registry, folders)
	registry.Register(cleanupTask(lib, folders, logger))
	registry.Register(subtitleTracksTask(player, logger))
	// Channel streams of IPTV sources share their account's connections,
	// and how they answer orders them.
	player.LiveSources(channels.Connections, func(ctx context.Context, v library.Version, failure string) {
		if err := channels.ReportStream(ctx, v.Origin.Addon, v.Origin.ID, v.URL, failure); err != nil {
			logger.Warn("A channel's stream health could not be saved", "error", err)
		}
	})
	// A channel whose streams an administrator asks to try again has those
	// that failed to play tried again at once.
	channels.UseRetry(player.RetryItem)
	images := thumbnails.New(thumbnails.Options{
		DB:          pool,
		FFmpeg:      cfg.FFmpeg,
		Hardware:    player.DecodingHardware,
		ToneMapping: segments.HasFilters("zscale", "tonemap"),
		Settings:    store.Settings,
		Open:        func(v library.Version) thumbnails.Source { return player.OpenSource(v).Once() },
		Analyzed:    player.Analyzed,
		// The task Make thumbnails and Make again analyze a local folder's
		// file not played yet, in the background of the plays.
		Analyze: func(ctx context.Context, v library.Version) (media.Analysis, error) {
			return player.Analyze(playback.Background(ctx), v)
		},
		// During a play, thumbnails are made of what it read, unless a
		// conversion runs on the processor.
		Cached: func(v library.Version) (thumbnails.Cached, bool) {
			cached, ok := player.CachedSource(v)
			return cached, ok
		},
		Converting: player.ConvertsOnProcessor,
		Logger:     logger,
	})
	defer images.Close()
	registerThumbnailsTask(registry, images, lib, player)
	// Recording and backups follow the settings, which turn them on and
	// choose their folders. Recordings that end are told to the
	// notifications, made below, before any recording starts, and have
	// their commercial breaks looked for in the background. Finished
	// recordings are converted to HEVC as the settings ask, on the GPU
	// conversions use, a recording being played replaced once the
	// playbacks followed below and its encodings stop.
	var notifier *notifications.Service
	var breaks *commercials.Service
	var playbacks *plays.Tracker
	recorder := recordings.New(recordings.Config{DB: pool, Folder: func() string { return store.Settings().RecordingsDir(cfg.DataDir) },
		Guide: lib, Recorder: player, Users: store, Logger: logger,
		Ended: func(ctx context.Context, ended recordings.Ended) {
			notifier.RecordingEnded(ctx, ended)
			breaks.Ended(ctx, ended)
		},
		Converter: segments, Prober: media.Prober{Path: cfg.FFprobe, Timeout: time.Minute},
		InUse: func(id accounts.ID) bool { return player.FileInUse(id) || playbacks.Playing(id) }})
	if recorder.Available() {
		logger.Info("Live TV recording is on", "folder", recorder.Dir())
	}
	breaks = commercials.New(commercials.Options{DB: pool, FFmpeg: cfg.FFmpeg, FFprobe: cfg.FFprobe, Recordings: recorder,
		Settings: store.Settings, Logger: logger})
	defer breaks.Close()
	if resolver == nil {
		registerRecordingTasks(registry, recorder, breaks)
	}
	// The destinations' passwords and keys are sealed as the other secrets,
	// and so is the passphrase that encrypts the backups: one the key
	// cannot open fails the backups rather than leave them unencrypted. A
	// backup sent from the setup page is written to the default folder.
	backups := backup.New(backup.Config{Disabled: resolver != nil, Folder: func() string { return store.Settings().BackupDir(cfg.DataDir) }, DatabaseURL: cfg.DatabaseURL,
		DB: pool, Secrets: box, Settings: store.Settings, PassphraseUnreadable: func() bool { return store.SecretUnreadable("backupPassphrase") },
		SetupFolder: accounts.DefaultBackupFolder(cfg.DataDir), Logger: logger})
	if backups.Available() {
		logger.Info("Database backups are on", "folder", backups.Dir())
		if _, err := exec.LookPath(backups.PgDump()); err != nil {
			logger.Warn("pg_dump was not found: database backups fail until it is installed", "pg_dump", backups.PgDump())
		}
		if _, err := exec.LookPath(backups.PgRestore()); err != nil {
			logger.Warn("pg_restore was not found: backups cannot be restored from the admin app until it is installed", "pg_restore",
				backups.PgRestore())
		}
	}
	// Backups downloaded, sent or decrypted to be restored, and the lists
	// of entries written for a restore, that a stop left behind, go.
	backups.RemoveRestoreLeftovers()
	registerBackupTask(registry, backups)
	webClient := server.WebClientFiles(cfg.WebDir)
	switch {
	case webClient != nil:
		logger.Info("The web client is served at /web/", "folder", cfg.WebDir)
	case cfg.WebDir != config.DefaultWebDir:
		logger.Warn("No web client: POLYFIN_WEB_DIR holds no index.html", "folder", cfg.WebDir)
	}
	// PublicMetaDB's limit counts every request of the server's address:
	// the segment lookups and the tracking services keep one pace for it.
	publicMetaDBPace := pace.New(trackers.PublicMetaDBGap)
	skipSegments := mediasegments.New(pool, mediasegments.Sources(accounts.SegmentSources), version, logger, store.Settings)
	skipSegments.UsePublicMetaDBPace(publicMetaDBPace)
	// Local episodes played without an intro or credits have them looked
	// for in their season's audio, a season at a time, read through the
	// loopback interface.
	audioSegments := audiosegments.New(audiosegments.Options{DB: pool, FFmpeg: cfg.FFmpeg, FFprobe: cfg.FFprobe, Files: folders,
		Settings: store.Settings, Logger: logger})
	defer audioSegments.Close()
	userData := userdata.New(pool)
	// The imports fill the users' watchlists: a title a list newly holds
	// becomes entries of their watchlist playlist, a series its aired
	// episodes, once its episodes are known and one aired (see
	// registerWatchlistTasks).
	lists := watchlist.New(pool).WithEntries(func(ctx context.Context, id, title accounts.ID) (watchlist.Made, error) {
		user, err := store.User(ctx, id)
		if err != nil {
			return watchlist.Made{}, err
		}
		return lib.WatchlistEntries(library.Background(stremio.WithOrigin(ctx, stremio.OriginWatchlists)), user, title)
	})
	// The titles every import did not find are kept, each with what it
	// would import, and a user may link one to its IMDb or TMDB title:
	// the link applies at once, and again at each later import that
	// meets the entry.
	importTitles := importlinks.New(importlinks.Options{DB: pool, Settings: store.Settings, Titles: lib, UserData: userData,
		Watchlist: lists, Logger: logger})
	// Imported watch histories find their titles in the library and add to
	// the users' data. A connection a service stops is told to the
	// notifications, made below, as recordings are.
	tracking := trackers.New(trackers.Options{DB: pool, Watchlist: lists, Settings: store.Settings, Secrets: box, Version: version, Logger: logger,
		Titles: lib, UserData: userData, Anime: animeMapping, Links: importTitles, PublicMetaDBPace: publicMetaDBPace,
		Stopped: func(user accounts.ID, service string) {
			notifier.ConnectionStopped(user, notifications.ConnectionTracking, service)
		}})
	defer tracking.Close()
	// Users and their watch data imported from a Jellyfin server find
	// their titles and merge the same way. A user signing in to Plex to
	// import their own watch data brings their Plex Watchlist too, and
	// Polyfin names itself to Plex by one identifier, kept with the
	// server's identity.
	plexClient, err := database.PlexClient(ctx, pool)
	if err != nil {
		return err
	}
	fromJellyfin := jellyfinimport.New(jellyfinimport.Options{Settings: store.Settings, Titles: lib, UserData: userData, Version: version,
		Logger: logger, Watchlist: lists, Collections: collections.New(pool), Playlists: playlists.New(pool),
		PlexClient: plexClient, Links: importTitles})
	defer fromJellyfin.Close()
	// The watch data of accounts on apps built on addons, Nuvio's and
	// Stremio's, finds its titles and merges the same way; the accounts'
	// addons become their users' own, and their libraries go on their
	// watchlists. A series of Stremio's tells its episodes watched by
	// their places in the list its metadata addons give, which the
	// server's addons give again. The users who stay connected keep what
	// reads their accounts again, sealed; a connection its app stops is
	// told to the notifications.
	fromNuvio := nuvio.New(nuvio.Options{Anime: animeMapping, Version: version})
	fromStremio := stremioimport.New(stremioimport.Options{Anime: animeMapping, Metas: lib, Version: version})
	fromApps := appimport.New(appimport.Options{Settings: store.Settings, Titles: lib, UserData: userData, Addons: addonStore,
		Activity: activityLog, Logger: logger, DB: pool, Secrets: box,
		Sources:   map[string]appimport.Source{nuvio.App: fromNuvio, stremioimport.App: fromStremio},
		Stopped:   func(user accounts.ID, app string) { notifier.ConnectionStopped(user, notifications.ConnectionApp, app) },
		Watchlist: lists, Links: importTitles})
	defer fromApps.Close()
	// Letterboxd exports name their movies by name and year only: they are
	// searched in the server's metadata addons, then merge the same way,
	// their watchlist going on the users' watchlists.
	fromLetterboxd := letterboxd.New(letterboxd.Options{Titles: lib, UserData: userData, Watchlist: lists, Logger: logger,
		Links: importTitles})
	defer fromLetterboxd.Close()
	// Deleting a user signs out, in the background, the sessions Polyfin
	// opened for them at apps and tracking services, and stops their
	// Letterboxd import.
	store.OnDelete(tracking.Leaving)
	store.OnDelete(fromApps.Leaving)
	store.OnDelete(fromLetterboxd.Leaving)
	// The playbacks apps report are followed: the history keeps the videos
	// that stop, and the notifications, made below, tell every change.
	history := plays.NewHistory(pool, store.Settings, logger)
	registerPlaybackHistoryTask(registry, history, logger)
	playbacks = plays.NewTracker(func(c plays.Change) {
		history.Record(context.Background(), c)
		notifier.Playback(c)
	})
	// What the server receives from sources is kept by day for the
	// statistics, once more as Polyfin stops.
	receivedDays := plays.NewReceivedDays(pool, received.Counted, store.Settings, logger)
	go receivedDays.Run(ctx)
	defer receivedDays.Flush(context.WithoutCancel(ctx))
	// The daily check for a new version tells administrators through the
	// notifications, made below.
	updateCheck := updates.New(updates.Options{DB: pool, Version: version, Logger: logger,
		Enabled:     func() bool { return store.Settings().UpdateCheck },
		Prereleases: func() bool { return store.Settings().IncludePrereleases },
		Notify:      func(release updates.Release) { notifier.NewVersion(release.Version, release.URL) }})
	// The songs of music addons are measured after their first play, read
	// as playback reads them; their measures end before playback closes.
	songLoudness := loudness.New(pool, meter, logger, store.Settings)
	defer songLoudness.Close()
	homeRows := homerows.New(pool)
	// Each user's taste profile, built in the background.
	tastes := taste.New(pool, store, userData, lib, logger)
	registerTasteTask(registry, tastes)
	// What Moonfin's apps sync, and the administrator's defaults for them.
	moonfinStore := moonfin.New(pool)
	var subscriptionLogin func(context.Context, string, string, accounts.DeviceInfo, string) (accounts.User, error)
	var subscriptionUser func(accounts.User) bool
	if resolver != nil {
		provisioner := megaott.NewProvisioner(resolver, store, channels, addonStore)
		registry.Register(tasks.Task{Key:"RevalidateMegaOTTSubscriptions",Category:tasks.CategoryMaintenance,
			Text:map[string]tasks.Text{"en":{Name:"Revalidate subscriptions",Description:"Revalidate stored authorized subscriptions and revoke expired sessions."}},
			Triggers:[]tasks.Trigger{tasks.AtStartup(),tasks.Every(15*time.Minute)},Limits:tasks.Limits{Locked:tasks.LockedSettings},Run:provisioner.RevalidateSubscriptions})
		registry.Register(tasks.Task{Key:"ImportPendingMegaOTT",Category:tasks.CategoryLibrary,
			Text:map[string]tasks.Text{"en":{Name:"Prepare authorized IPTV catalogs",Description:"Import pending private catalogs with the original IPTV importer."}},
			Triggers:[]tasks.Trigger{tasks.AtStartup(),tasks.Every(time.Minute)},Limits:tasks.Limits{Locked:tasks.LockedSettings},Heavy:true,Run:channels.RefreshPending})
		subscriptionLogin = func(ctx context.Context, name,password string,device accounts.DeviceInfo,agent string)(accounts.User,error){
			u,err:=provisioner.Login(ctx,name,password,device,agent)
			if err==nil{_ = registry.Run(tasks.ID("ImportPendingMegaOTT"))}
			return u,err
		}
		subscriptionUser = megaott.IsSubscriptionUser
	}
	jellyfinAPI := jellyfin.New(jellyfin.Options{
		SubscriptionLogin: subscriptionLogin,
		SubscriptionUser:  subscriptionUser,
		ChannelsOnly: resolver != nil,
		Moonfin:          moonfinStore,
		PolyfinVersion:   version,
		ServerID:         serverID,
		Sent:             sent,
		Accounts:         store,
		QuickConnect:     quickConnect,
		SignIns:          signIns,
		CrossSiteSignIns: crossSiteSignIns,
		ShareLinks:       shareLinks,
		// Blocked accounts and sign-ins on new devices are told through the
		// notifications, made below.
		AccountBlocked: func(user accounts.User, attempt accounts.DeviceInfo) { notifier.AccountBlocked(user, attempt) },
		NewDevice:      func(user accounts.User, device accounts.Device) { notifier.NewDevice(user, device) },
		WebSocketPort:  listener.Addr().(*net.TCPAddr).Port,
		Library:        lib,
		IPTV:           channels,
		Stremio:        addonClient,
		Playback:       player,
		Preferences:    preferences.New(pool),
		UserData:       userData,
		Segments:       skipSegments,
		AudioSegments:  audioSegments,
		RemuxDB:        remuxdb.New(serverID, version, logger, store.Settings),
		Lyrics:         lyrics.New(pool, lyrics.LRCLIB, version, logger, store.Settings),
		TMDB:           imageSearch,
		BoxSets:        movieCollections,
		Loudness:       songLoudness,
		Playlists:      playlists.New(pool),
		Collections:    collections.New(pool),
		HomeRows:       homeRows,
		Taste:          tastes,
		Thumbnails:     images,
		Logger:         logger,
		Activity:       activityLog,
		Tasks:          registry,
		Updates:        updateCheck,
		Logs:           recent,
		CacheDir:       work.Cache,
		SegmentsDir:    work.Segments(),
		FontsDir:       cfg.FontsDir,
		Recordings:     recorder,
		Commercials:    breaks,
		Backups:        backups,
		Trackers:       tracking,
		Plays:          playbacks,
		// Guests playing through share links, plays that failed, and the
		// users' data saved, are told through the notifications, made
		// below.
		SharePlayed: func(link accounts.ShareLink) { notifier.SharePlayed(link) },
		PlayFailed:  func(f plays.Failure) { notifier.PlaybackFailed(f) },
		UserDataSaved: func(user accounts.User, item library.Item, data userdata.Data, reason string) {
			notifier.UserDataSaved(user, item, data, reason)
		},
	})
	// DLNA devices on the local network browse and play the libraries of
	// the user chosen for each, while the settings share them; a port
	// another server uses is told in System › Health, and never stops the
	// start.
	sharing := dlna.Start(ctx, dlna.Options{
		Port:     cfg.DLNAPort,
		HTTP:     listener.Addr().(*net.TCPAddr),
		ServerID: serverID,
		DB:       pool,
		Settings: store.Settings,
		Changed:  store.SettingsChanged,
		User:     store.User,
		Signer:   playback.NewSigner(secret),
		Library:  lib,
		Player:   jellyfinAPI,
		Version:  version,
		Logger:   logger,
	})
	// The copy of the files the web player's Custom texts load from
	// elsewhere, kept in the data folder's themes.
	themesDir := filepath.Join(cfg.DataDir, "themes")
	themeCopier, err := themecopy.New(ctx, themecopy.Options{DB: pool, Accounts: store, Dir: themesDir, UserAgent: "Polyfin/" + version, Logger: logger})
	if err != nil {
		return fmt.Errorf("theme copy: %w", err)
	}
	restartRequested := make(chan struct{})
	var restartOnce sync.Once
	adminOptions := admin.Options{
		Version:       version,
		Moonfin:       moonfinStore,
		ServerID:      serverID,
		Database:      pool,
		Accounts:      store,
		Addons:        addonStore,
		QuickConnect:  quickConnect,
		SignIns:       signIns,
		SetupCode:     setupCode,
		Logger:        logger,
		Guides:        lib,
		IPTV:          channels,
		Folders:       folders,
		Segments:      skipSegments,
		Ratings:       titleRatings,
		TMDB:          imageSearch,
		Activity:      activityLog,
		DataDir:       cfg.DataDir,
		WebClient:     webClient != nil,
		ThemeCopier:   themeCopier,
		InContainer:   discovery.InContainer(),
		Sessions:      jellyfinAPI,
		Watching:      jellyfinAPI,
		Tasks:         registry,
		Logs:          recent,
		Recordings:    recorder,
		Library:       lib,
		LibraryImages: lib,
		Leftovers:     lib,
		// Refreshing a library's descriptions, paced.
		LibraryRefreshes: lib,
		// Describing IPTV sources' titles with the metadata addons, paced.
		TitleDescriptions: lib,
		ShownTitles:       lib,
		SmartLists:        smartlists.New(pool),
		SmartPreviews:     lib,
		ActivityTitles:    lib,
		// The channels Polyfin airs, built from what the Jellyfin API lists.
		VirtualChannels: ownChannels,
		ChannelBuilder:  jellyfinAPI,
		Playouts:        player,
		// The rows of the web player's home page, the collections they may
		// list, and each user's rows as the Jellyfin API tells them.
		HomeRows:        homeRows,
		HomeRowChoices:  jellyfinAPI,
		HomeRowPreviews: jellyfinAPI,
		// Each user's taste profile, which My account shows them.
		Taste: tastes,
		// Settings › Content › Posters previews the badges over real
		// titles' posters.
		PosterPreviews: jellyfinAPI,
		// Reset my preferences forgets what Jellyfin apps saved, with what
		// the Jellyfin API remembers of it.
		Preferences: jellyfinAPI,
		// My account's track choices are those the Jellyfin API remembers.
		TrackChoices: jellyfinAPI,
		// Apply this order to every user clears the orders of libraries
		// users saved, with what the Jellyfin API remembers of them.
		LibraryOrders: jellyfinAPI,
		EpisodeOrders: lib,
		// Content › Libraries lists and changes the collections users make,
		// with the titles the library describes, and finds what to add as
		// jellyfin-web's search finds it.
		Collections:      collections.New(pool),
		CollectionTitles: lib,
		CollectionSearch: jellyfinAPI,
		Sharing:          lib,
		// Users' and groups' Live TV channel rules name the channels of the
		// server's line-ups.
		ChannelChoices: lib,
		// The Versions page explains titles' versions as the Jellyfin API
		// offers them.
		Versions: jellyfinAPI,
		Titles:   lib,
		// Replacing an addon's address forgets its version lists, and
		// Refresh everything makes what it gave old.
		AddonCaches: lib,
		// Configure links are signed with the server's secret, as
		// playback grants are.
		Signer: new(playback.NewSigner(secret)),
		Health: admin.HealthSources{
			Addons:           addonClient,
			SearchesLeaveOut: lib.SearchesLeaveOut,
			StreamsTimingOut: lib.StreamsTimingOut,
			BackgroundPause:  lib.BackgroundPause,
			Cache:            sources,
			Folders:          work,
			MoveDataDirTo:    cfg.MoveDataDirTo,
			DataFolderFault:  dataFolderFault,
			Encoder:          segments,
			NVIDIADriver:     segments.NVIDIADriver,
			Thumbnails:       images,
			DatabaseSize:     func(ctx context.Context) (int64, error) { return database.Size(ctx, pool) },
			Collation:        func(ctx context.Context) (database.Collation, error) { return database.ReadCollation(ctx, pool) },
			Started:          started,
			SecretKey:        box.Enabled(),
			Secrets:          func(ctx context.Context) (secrets.Report, error) { return box.Inspect(ctx, pool) },
			Updates:          updateCheck,
			Proxies:          proxies,
			Discovery:        localDiscovery.Status,
			DLNA:             sharing.Status,
			HTTPS:            secure.Status,
			MissingLanguages: player.MissingLanguages,
			DownloadLanguage: player.DownloadLanguage,
			Torrents:         torrents,
			Images:           jellyfinAPI,
			Artwork:          jellyfinAPI.ArtworkStatus,
			People:           lib.PeopleStatus,

			// The FFmpeg for NVIDIA drivers older than 610 (#542).
			OlderDriverFFmpeg: segments.OlderDriverFFmpeg,
		},
		Variables:      config.Variables(environ, cfg),
		Trackers:       tracking,
		Backups:        backups,
		JellyfinImport: fromJellyfin,
		AppImport:      fromApps,
		Letterboxd:     fromLetterboxd,
		ImportTitles:   importTitles,
		Nuvio:          fromNuvio,
		Stremio:        fromStremio,
		Plays:          history,
		DLNA:           sharing,
		// A restart asked in the admin app stops Polyfin as a signal does,
		// below, for what runs it to start it again.
		Restart:    func() { restartOnce.Do(func() { close(restartRequested) }) },
		Desktop:    cfg.Desktop,
		UpdateTool: updatetool.New("Polyfin/" + version),
		// A new signing secret is stored in the database, and read by the
		// Polyfin that Restart has started again.
		NewSigningSecret: func(ctx context.Context) error { return database.ReplaceSecret(ctx, pool) },
	}
	// Notifications tell of new episodes, ended recordings, the problems
	// System › Health finds, and once a week, a month and a year what
	// happened in it.
	notifier = notifications.New(notifications.Options{DB: pool, Accounts: store, Library: lib, UserData: userData, Secrets: box,
		Version: version, ServerID: serverID, JellyfinVersion: jellyfin.Version, WebClient: webClient != nil,
		Problems: admin.HealthProblems(adminOptions), History: history, LocalFiles: folders, Logger: logger})
	defer notifier.Close()
	adminOptions.Notifications = notifier
	// The movies and episodes scans of local folders and shares find new
	// are told to the server's Jellyfin targets.
	folders.UseAdded(notifier.LocalTitlesAdded)
	registerSummaryTasks(registry, notifier)
	if crashed != nil {
		logger.Warn("Polyfin crashed during its last run: System › Health shows the start of its trace", "crashed_at", crashed.At.Format(time.RFC3339))
		if err := notifier.ServerCrashed(ctx, *crashed); err != nil {
			logger.Warn("The last crash could not be kept: the next start tells it", "error", err)
		} else if err := crashes.Forget(cfg.DataDir); err != nil {
			logger.Warn("The last crash's file could not be deleted", "error", err)
		}
	}
	// Programme reminders tell users, on their own targets and on their
	// apps when they choose it, that a programme they chose starts soon.
	// They are sent once the notifications read their targets.
	programmeReminders := reminders.New(reminders.Config{DB: pool, Guide: lib, Users: store, Teller: notifier, Apps: jellyfinAPI,
		Reaches: func(user accounts.ID) bool { return notifier.Receives(user, notifications.ProgrammeReminder) },
		Ready:   notifier.Loaded(), Logger: logger})
	jellyfinAPI.Reminders = programmeReminders
	// The home rows that tell their users tell each of them once, as they
	// start showing to them, on their own targets and on their apps that
	// take messages, once the notifications read their targets.
	suggestions := homerows.NewTeller(homerows.TellerConfig{Store: homeRows, Users: store, Notifier: notifier, Apps: jellyfinAPI,
		Sees: func(ctx context.Context, user accounts.User, row homerows.Row) (bool, error) {
			if row.Kind != homerows.KindPlaylist {
				return true, nil
			}
			return jellyfinAPI.SeesPlaylist(ctx, user, row.Playlist)
		},
		Ready: notifier.Loaded(), Logger: logger})
	jellyfinAPI.Suggestions = suggestions
	// Refresh metadata forgets the failed downloads of the artwork the
	// image relay remembers.
	lib.UseArtworkFailures(jellyfinAPI)
	adminOptions.Reminders = programmeReminders
	adminOptions.Suggestions = suggestions
	registerWatchlistTasks(registry, store, lists, jellyfinAPI, notifier, logger)
	// Playbacks under way when Polyfin stops are kept in the history, as
	// ended at their last report.
	defer playbacks.Close()
	registerMetrics(addonStore, jellyfinAPI, segments, pool, metricFolders(work, recorder.Dir, backups.Dir))
	httpServer := &http.Server{
		Handler: server.New(server.Options{
			Database:      pool,
			Admin:         adminApp,
			AdminAPI:      admin.New(adminOptions),
			Jellyfin:      jellyfinAPI,
			Share:         jellyfinAPI.Share(),
			ShareAssets:   jellyfin.ShareAssets,
			DLNA:          sharing.Handler(),
			Web:           webClient,
			ChannelsOnlyWeb: resolver != nil,
			SetupRequired: setupRequired,
			WebThemes: func() server.WebThemes {
				settings := store.Settings()
				return server.WebThemes{Theme: settings.WebTheme, CustomCss: settings.CustomCss, CustomJs: settings.CustomJs}
			},
			ServerID:      serverID,
			Version:       version,
			PublicAddress: func() string { return store.Settings().PublicAddress },
			SavedThemes:   themesDir,
			// A file of the copy kept that is missing goes to where it
			// came from.
			SavedThemeOriginal: themeCopier.Original,
			Proxies:            proxies,
			HTTPS:              secure.Handler,
			Metrics: metrics.Handler(func() (bool, string) {
				settings := store.Settings()
				return settings.Metrics, settings.MetricsToken
			}),
			Logger: logger,
			// Silo's apps, while the settings allow them, through the
			// Jellyfin API's answers.
			Silo: silo.New(silo.Options{ServerID: serverID, Version: version, Accounts: store, Jellyfin: jellyfinAPI, Genres: jellyfinAPI.CatalogGenres,
				DB: pool, QuickConnect: quickConnect, SignIns: signIns, BoxSets: movieCollections, Logger: logger,
				ContainerTracks: jellyfinAPI.ContainerTracks, TrackChoices: jellyfinAPI, Tiles: images.Tile, Signer: playback.NewSigner(secret),
				EpisodeGroups: lib.ShownEpisodeGroup}),
		}),
		ReadHeaderTimeout: readHeaderTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
	if resolver != nil {
		httpServer.Handler = customerSurface(httpServer.Handler)
	}
	// Jellyfin's handler, created above, closes the sockets of the devices
	// the device sweep signs out. The guides due are fetched at start too.
	if err := registry.Load(ctx, tasks.NewStore(pool)); err != nil {
		return fmt.Errorf("read the tasks' triggers and last runs: %w", err)
	}
	// The tasks' requests to addons count as background work's in Health,
	// as those of the kind each task names, such as its catalogs, where it
	// names one.
	registry.Start(stremio.InBackground(ctx))
	// Recordings in progress when ctx ends are finished, as partial, when
	// Polyfin starts again.
	if resolver == nil {
		go recorder.Run(ctx)
		go recorder.RunConversions(ctx)
	}
	// What was left to send to tracking services is sent again.
	go tracking.Run(ctx)
	// The app connections due are imported, then as often as the settings
	// say.
	go fromApps.Run(ctx)
	go notifier.Run(ctx)
	if resolver == nil {
		go programmeReminders.Run(ctx)
	}
	go suggestions.Run(ctx)
	go updateCheck.Run(ctx)
	go playbacks.Run(ctx)
	// Playbacks whose apps stopped reporting are stopped.
	go jellyfinAPI.Run(ctx)
	// The addons stored before Polyfin kept their configure hint have it
	// read, one at a time, so that Configure shows on their page.
	go lib.ReadConfigureHints(ctx)
	// The descriptions of IPTV sources' titles an administrator asked for
	// go on, and so do those of the sources that describe their titles
	// after each download.
	go func() {
		if err := lib.ResumeTitleDescriptions(ctx); err != nil && ctx.Err() == nil {
			logger.Warn("The descriptions of IPTV sources' titles could not be resumed", "error", err)
		}
	}()
	served := make(chan error, 1)
	go func() { served <- httpServer.Serve(listener) }()
	secure.Start(ctx, httpServer.Handler)
	logger.Info("Polyfin started", "version", version, "address", listener.Addr().String(), "server_id", serverID)

	restarting := false
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
		logger.Info("Polyfin is stopping")
	case <-restartRequested:
		// The same stop as on a signal, but Polyfin then exits with
		// exitRestart, for what runs it to start it again.
		logger.Info("Polyfin is stopping to restart")
		restarting = true
		stopAll()
	case plan := <-backups.Requested():
		// Playbacks, conversions, recordings and tasks stop with the rest:
		// the backup is restored once nothing uses the database.
		logger.Info("Polyfin is stopping to restore a backup")
		*restore = pendingRestore{plan: &plan, backups: backups, listen: cfg.Listen, logger: logger}
		stopAll()
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	// HTTPS stops with ctx, which ended either way.
	if err := secure.Shutdown(shutdownCtx); err != nil {
		logger.Warn("HTTPS did not stop before the shutdown timeout", "error", err)
	}
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Warn("Closing connections still open after the shutdown timeout", "error", err)
		if err := httpServer.Close(); err != nil {
			return err
		}
	}
	if restarting {
		return errRestart
	}
	return nil
}

// registerTasks registers Polyfin's own periodic jobs, which Jellyfin apps
// show as scheduled tasks.
func registerTasks(registry *tasks.Registry, store *accounts.Store, activityLog *activity.Store, lib *library.Service, channels *iptv.Service,
	addonStore *addons.Store, logger *slog.Logger) {
	registry.Register(tasks.Task{
		Key:      "SignOutInactiveDevices",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Sign out unused devices", Description: "Signs out the Jellyfin apps left unused for the number of days the settings choose."},
			"fr":    {Name: "Déconnecter les appareils inutilisés", Description: "Déconnecte les applis Jellyfin restées inutilisées pendant le nombre de jours choisi dans les paramètres."},
			"de":    {Name: "Ungenutzte Geräte abmelden", Description: "Meldet die Jellyfin-Apps ab, die so viele Tage ungenutzt blieben, wie in den Einstellungen festgelegt."},
			"es":    {Name: "Cerrar la sesión de los dispositivos sin uso", Description: "Cierra la sesión de las aplicaciones de Jellyfin que no se han usado durante el número de días elegido en los ajustes."},
			"it":    {Name: "Disconnetti i dispositivi inutilizzati", Description: "Disconnette le applicazioni Jellyfin rimaste inutilizzate per il numero di giorni scelto nelle impostazioni."},
			"pt-BR": {Name: "Desconectar dispositivos sem uso", Description: "Desconecta os aplicativos Jellyfin que ficaram sem uso pelo número de dias escolhido nas configurações."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(accounts.DeviceSweepInterval)},
		Limits:   tasks.Limits{Locked: tasks.LockedSettings},
		Run:      func(ctx context.Context) error { return store.SweepInactiveDevices(ctx, logger) },
	})
	registry.Register(tasks.Task{
		Key:      "CleanActivityLog",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Clean the activity log", Description: "Deletes the activity log entries older than 30 days."},
			"fr":    {Name: "Nettoyer le journal d’activité", Description: "Supprime les entrées du journal d’activité de plus de 30 jours."},
			"de":    {Name: "Aktivitätsprotokoll bereinigen", Description: "Löscht die Einträge des Aktivitätsprotokolls, die älter als 30 Tage sind."},
			"es":    {Name: "Limpiar el registro de actividad", Description: "Borra las entradas del registro de actividad de más de 30 días."},
			"it":    {Name: "Pulisci il registro attività", Description: "Elimina le voci del registro attività più vecchie di 30 giorni."},
			"pt-BR": {Name: "Limpar o registro de atividades", Description: "Exclui as entradas do registro de atividades com mais de 30 dias."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(activity.SweepInterval)},
		Limits:   tasks.Limits{MinInterval: time.Hour},
		Run: func(ctx context.Context) error {
			deleted, err := activityLog.Sweep(ctx)
			if deleted > 0 {
				logger.Info("Deleted old activity log entries", "entries", deleted)
			}
			return err
		},
	})
	registry.Register(tasks.Task{
		Key:      "RefreshLiveTvGuides",
		Category: tasks.CategoryLiveTV,
		Text: map[string]tasks.Text{
			"en":    {Name: "Refresh Live TV guides", Description: "Fetches the IPTV channel lists, then the XMLTV guides of live TV catalogs, not fetched for the hours set under Settings › Live TV; run by hand, fetches every list and guide now."},
			"fr":    {Name: "Actualiser les guides TV", Description: "Télécharge les listes de chaînes IPTV, puis les guides XMLTV des catalogues de TV en direct, qui ne l’ont pas été depuis le nombre d’heures choisi dans Paramètres › TV en direct\u202f; lancé à la main, télécharge toutes les listes et tous les guides tout de suite."},
			"de":    {Name: "Live-TV-Programme aktualisieren", Description: "Lädt die IPTV-Kanallisten und dann die XMLTV-Programme der Live-TV-Kataloge herunter, die seit der unter Einstellungen › Live-TV festgelegten Anzahl Stunden nicht geladen wurden; von Hand gestartet, lädt sie sofort alle Listen und Programme herunter."},
			"es":    {Name: "Actualizar las guías de televisión en vivo", Description: "Descarga las listas de canales IPTV y luego las guías XMLTV de los catálogos de televisión en vivo que no se han descargado en las horas elegidas en Ajustes › Televisión en vivo; iniciada a mano, descarga ahora todas las listas y guías."},
			"it":    {Name: "Aggiorna le guide della Diretta TV", Description: "Scarica gli elenchi canali IPTV, poi le guide XMLTV dei cataloghi di Diretta TV non scaricate da quante ore scelte in Impostazioni › Diretta TV; avviata a mano, scarica subito tutti gli elenchi e tutte le guide."},
			"pt-BR": {Name: "Atualizar os guias de TV ao Vivo", Description: "Baixa as listas de canais IPTV e depois os guias XMLTV dos catálogos de TV ao Vivo que não foram baixados nas horas definidas em Configurações › TV ao Vivo; iniciada manualmente, baixa agora todas as listas e guias."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(library.GuideCheck)},
		Limits:   tasks.Limits{Locked: tasks.LockedSettings},
		Run: func(ctx context.Context) error {
			// The guides are matched with the channels of the lists.
			if err := channels.RefreshDue(ctx, tasks.ByHand(ctx)); err != nil {
				return err
			}
			return lib.RefreshGuides(ctx, tasks.ByHand(ctx))
		},
	})
	// Home screens then show the libraries' first pages at once, after a
	// restart too.
	registry.Register(tasks.Task{
		Key:      "WarmLibraries",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Read the libraries' first pages", Description: "Reads the first page of each library from the addons when it is older than Refresh catalogs after (minutes), so that home screens never wait for them, after a start sorts the libraries for the apps' sort menus, then downloads their posters and resizes them for the apps' cards, and forgets the catalog pages and descriptions no one read for long."},
			"fr":    {Name: "Lire la première page des médiathèques", Description: "Relit auprès des addons la première page de chaque médiathèque plus ancienne que Rafraîchir les catalogues après (minutes), pour que les écrans d’accueil ne les attendent jamais, après un démarrage trie les médiathèques pour les menus de tri des applications, puis télécharge leurs affiches et les redimensionne pour les vignettes des applications, et oublie les pages de catalogue et les descriptions que personne n’a lues depuis longtemps."},
			"de":    {Name: "Erste Seiten der Bibliotheken lesen", Description: "Liest bei den Add-ons die erste Seite jeder Bibliothek neu, die älter ist als „Kataloge aktualisieren nach (Minuten)“, damit Startbildschirme nie darauf warten, sortiert nach einem Start die Bibliotheken für die Sortiermenüs der Apps, lädt dann ihre Poster herunter und skaliert sie für die Kacheln der Apps, und vergisst die Katalogseiten und Beschreibungen, die lange niemand gelesen hat."},
			"es":    {Name: "Leer la primera página de las bibliotecas", Description: "Vuelve a pedir a las extensiones la primera página de cada biblioteca más antigua que «Actualizar los catálogos después de (minutos)», para que las pantallas de inicio nunca la esperen, tras un arranque ordena las bibliotecas para los menús de orden de las aplicaciones, luego descarga sus pósteres y los redimensiona para las tarjetas de las aplicaciones, y olvida las páginas de catálogo y las descripciones que nadie ha leído en mucho tiempo."},
			"it":    {Name: "Leggi la prima pagina delle librerie", Description: "Rilegge dagli add-on la prima pagina di ogni libreria più vecchia di «Aggiorna i cataloghi dopo (minuti)», così le schermate iniziali non la aspettano mai, dopo un avvio ordina le librerie per i menu di ordinamento delle app, poi scarica le loro locandine e le ridimensiona per le schede delle app, e dimentica le pagine di catalogo e le descrizioni che nessuno legge da tempo."},
			"pt-BR": {Name: "Ler a primeira página das bibliotecas", Description: "Lê de novo nos complementos a primeira página de cada biblioteca mais antiga que “Atualizar catálogos após (minutos)”, para que as telas iniciais nunca esperem por ela, após uma inicialização ordena as bibliotecas para os menus de ordenação dos aplicativos, depois baixa os pôsteres delas e os redimensiona para os cartões dos aplicativos, e esquece as páginas de catálogo e as descrições que ninguém lê há muito tempo."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(library.WarmInterval)},
		Limits:   tasks.Limits{MinInterval: 15 * time.Minute},
		Run:      lib.Warm,
	})
	// Reading every collection asks the addons for many pages: it runs on
	// the triggers an administrator gives it, none by default.
	registry.Register(tasks.Task{
		Key:      "ReadCollections",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Read every collection", Description: "Reads every collection of the server's collection libraries whole, two at a time, then the catalogs of the server's smart lists, so that each opens at once with all its titles. It has no trigger by default."},
			"fr":    {Name: "Lire toutes les collections", Description: "Lit en entier toutes les collections des médiathèques de collections du serveur, deux à la fois, puis les catalogues des listes intelligentes du serveur, pour que chacune s’ouvre tout de suite avec tous ses titres. Elle n’a aucun déclencheur par défaut."},
			"de":    {Name: "Alle Sammlungen lesen", Description: "Liest alle Sammlungen der Sammlungsbibliotheken des Servers vollständig, jeweils zwei gleichzeitig, dann die Kataloge der intelligenten Listen des Servers, damit sich jede sofort mit allen Titeln öffnet. Standardmäßig hat sie keinen Auslöser."},
			"es":    {Name: "Leer todas las colecciones", Description: "Lee enteras, de dos en dos, todas las colecciones de las bibliotecas de colecciones del servidor y luego los catálogos de las listas inteligentes del servidor, para que cada una se abra al instante con todos sus títulos. No tiene ningún activador por defecto."},
			"it":    {Name: "Leggi tutte le collezioni", Description: "Legge per intero, due alla volta, tutte le collezioni delle librerie di collezioni del server, poi i cataloghi delle liste intelligenti del server, così ognuna si apre subito con tutti i suoi titoli. Per impostazione predefinita non ha alcun attivatore."},
			"pt-BR": {Name: "Ler todas as coleções", Description: "Lê por inteiro, duas de cada vez, todas as coleções das bibliotecas de coleções do servidor e depois os catálogos das listas inteligentes do servidor, para que cada uma abra na hora com todos os seus títulos. Por padrão, não tem nenhum gatilho."},
		},
		Limits: tasks.Limits{Types: []tasks.TriggerType{tasks.DailyTrigger, tasks.WeeklyTrigger, tasks.IntervalTrigger}, MinInterval: 12 * time.Hour},
		Run:    lib.ReadCollections,
	})
	registry.Register(refreshSourcesTask(addonStore, store, logger))
	// Asking for ratings costs requests to addons: this runs only when an
	// administrator starts it.
	registry.Register(tasks.Task{
		Key:      "RefreshRatings",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Refresh ratings", Description: "Asks the server's addons again for the ratings and genres of titles last asked long ago, which parental control and blocked genres use."},
			"fr":    {Name: "Actualiser les classifications", Description: "Redemande aux addons du serveur les classifications et les genres des titres demandés il y a longtemps, qui servent au contrôle parental et aux genres bloqués."},
			"de":    {Name: "Altersfreigaben aktualisieren", Description: "Fragt die Add-ons des Servers erneut nach den Altersfreigaben und Genres der Titel, die zuletzt vor langer Zeit abgefragt wurden und die Kindersicherung und gesperrte Genres verwenden."},
			"es":    {Name: "Actualizar las clasificaciones", Description: "Vuelve a pedir a las extensiones del servidor las clasificaciones y los géneros de los títulos pedidos hace tiempo, que usan el control parental y los géneros bloqueados."},
			"it":    {Name: "Aggiorna le classificazioni", Description: "Richiede agli add-on del server le classificazioni e i generi dei titoli richiesti molto tempo fa, che usano il controllo parentale e i generi bloccati."},
			"pt-BR": {Name: "Atualizar as classificações", Description: "Pede de novo aos complementos do servidor as classificações etárias e os gêneros dos títulos pedidos há muito tempo, que o controle parental e os gêneros bloqueados usam."},
		},
		Limits: tasks.Limits{Types: []tasks.TriggerType{tasks.DailyTrigger, tasks.WeeklyTrigger, tasks.IntervalTrigger}, MinInterval: 24 * time.Hour},
		Run: func(ctx context.Context) error {
			asked, err := lib.RefreshRatings(ctx)
			logger.Info("Ratings refreshed", "titles", asked)
			return err
		},
	})
	registry.Register(forgetVersionListsTask(lib, logger))
	// An account is refused from its end date on its own: this only writes
	// the end to the activity log.
	registry.Register(tasks.Task{
		Key:      "RecordEndedAccounts",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Record ended accounts", Description: "Writes to the activity log, once each, the accounts whose end, date or exact time, has come."},
			"fr":    {Name: "Noter les comptes arrivés à leur fin", Description: "Inscrit au journal d’activité, une fois chacun, les comptes dont la fin, date ou heure exacte, est arrivée."},
			"de":    {Name: "Abgelaufene Konten protokollieren", Description: "Trägt die Konten, deren Ende (Datum oder genaue Uhrzeit) erreicht ist, einmal je Konto ins Aktivitätsprotokoll ein."},
			"es":    {Name: "Anotar las cuentas finalizadas", Description: "Anota en el registro de actividad, una vez cada una, las cuentas cuyo fin, fecha u hora exacta, ha llegado."},
			"it":    {Name: "Annota gli account scaduti", Description: "Scrive nel registro attività, una volta ciascuno, gli account la cui fine, data o ora esatta, è arrivata."},
			"pt-BR": {Name: "Registrar as contas encerradas", Description: "Registra no registro de atividades, uma vez cada, as contas cujo encerramento, data ou hora exata, chegou."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(accounts.EndCheckInterval)},
		Limits:   tasks.Limits{Types: []tasks.TriggerType{tasks.IntervalTrigger, tasks.StartupTrigger}, MinInterval: 10 * time.Minute, KeepOne: true},
		Run: func(ctx context.Context) error {
			ended, err := store.EndedAccounts(ctx)
			for _, user := range ended {
				activityLog.AccountEnded(ctx, user)
			}
			return err
		},
	})
	// A share link stops at its expiry on its own: this only writes the
	// expiry to the activity log, and forgets the links ended long ago.
	registry.Register(tasks.Task{
		Key:      "RecordExpiredShareLinks",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Record expired share links", Description: "Writes to the activity log, once each, the share links that expired, and deletes those that ended more than 30 days ago."},
			"fr":    {Name: "Noter les liens de partage expirés", Description: "Inscrit au journal d’activité, une fois chacun, les liens de partage qui ont expiré, et supprime ceux qui ont pris fin il y a plus de 30 jours."},
			"de":    {Name: "Abgelaufene Freigabelinks protokollieren", Description: "Trägt die abgelaufenen Freigabelinks einmal je Link ins Aktivitätsprotokoll ein und löscht die, die vor mehr als 30 Tagen endeten."},
			"es":    {Name: "Anotar los enlaces para compartir caducados", Description: "Anota en el registro de actividad, una vez cada uno, los enlaces para compartir que han caducado, y borra los que terminaron hace más de 30 días."},
			"it":    {Name: "Annota i link di condivisione scaduti", Description: "Scrive nel registro attività, una volta ciascuno, i link di condivisione scaduti ed elimina quelli terminati da più di 30 giorni."},
			"pt-BR": {Name: "Registrar os links de compartilhamento expirados", Description: "Registra no registro de atividades, uma vez cada, os links de compartilhamento que expiraram, e exclui os que terminaram há mais de 30 dias."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(accounts.ShareLinkCheckInterval)},
		Limits:   tasks.Limits{Types: []tasks.TriggerType{tasks.IntervalTrigger, tasks.StartupTrigger}, MinInterval: 10 * time.Minute, KeepOne: true},
		Run: func(ctx context.Context) error {
			expired, err := store.ExpiredShareLinks(ctx)
			for _, link := range expired {
				activityLog.ShareLinkExpiredAt(ctx, link)
			}
			return err
		},
	})
}

// registerLocalFoldersTask registers the scans of local folders: each
// folder at startup, then every LocalScanHours, all of them when run by
// hand.
func registerLocalFoldersTask(registry *tasks.Registry, folders *localfiles.Service) {
	registry.Register(tasks.Task{
		Key:      "ScanLocalFolders",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Scan local folders", Description: "Looks in the local folders for the files added, changed or removed since their last scan, and matches the new ones to titles: each folder at startup, then every number of hours set under Settings › Catalogs; run by hand, scans every folder now."},
			"fr":    {Name: "Analyser les dossiers locaux", Description: "Cherche dans les dossiers locaux les fichiers ajoutés, modifiés ou supprimés depuis leur dernière analyse, et associe les nouveaux à des titres\u202f: chaque dossier au démarrage, puis toutes les heures choisies dans Paramètres › Catalogues\u202f; lancée à la main, analyse tous les dossiers tout de suite."},
			"de":    {Name: "Lokale Ordner scannen", Description: "Sucht in den lokalen Ordnern die seit dem letzten Scan hinzugefügten, geänderten oder entfernten Dateien und ordnet die neuen Titeln zu: jeden Ordner beim Start, dann alle unter Einstellungen › Kataloge festgelegten Stunden; von Hand gestartet, scannt sie sofort alle Ordner."},
			"es":    {Name: "Escanear las carpetas locales", Description: "Busca en las carpetas locales los archivos añadidos, modificados o eliminados desde su último escaneo, y asocia los nuevos a títulos: cada carpeta al iniciarse, luego cada número de horas elegido en Ajustes › Catálogos; iniciada a mano, escanea ahora todas las carpetas."},
			"it":    {Name: "Scansiona le cartelle locali", Description: "Cerca nelle cartelle locali i file aggiunti, modificati o rimossi dall’ultima scansione e associa i nuovi ai titoli: ogni cartella all’avvio, poi ogni numero di ore scelto in Impostazioni › Cataloghi; avviata a mano, scansiona subito tutte le cartelle."},
			"pt-BR": {Name: "Rastrear as pastas locais", Description: "Procura nas pastas locais os arquivos adicionados, alterados ou removidos desde o último rastreamento e associa os novos a títulos: cada pasta na inicialização, depois a cada número de horas definido em Configurações › Catálogos; iniciada manualmente, rastreia agora todas as pastas."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(localfiles.ScanCheck)},
		Limits:   tasks.Limits{Locked: tasks.LockedSettings},
		Heavy:    true,
		Run:      func(ctx context.Context) error { return folders.ScanDue(ctx, tasks.ByHand(ctx)) },
	})
}

// registerThumbnailsTask registers the making of the images the files of
// local folders lack, daily at 3:00, as Jellyfin's task, and by hand. A
// disc, which is not one file, gets none.
func registerThumbnailsTask(registry *tasks.Registry, images *thumbnails.Service, lib *library.Service, player *playback.Service) {
	registry.Register(tasks.Task{
		Key:      "MakeThumbnails",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Make thumbnails", Description: "Makes the scrubbing thumbnails and chapter images the files of local folders lack, one file at a time, while they are on under Settings › Thumbnails (trickplay); a file that cannot have them is passed over. Other versions get theirs when they are played."},
			"fr":    {Name: "Créer les vignettes", Description: "Crée les vignettes de défilement et les images de chapitres qui manquent aux fichiers des dossiers locaux, un fichier à la fois, quand elles sont activées dans Paramètres › Vignettes (trickplay)\u202f; un fichier qui ne peut pas en avoir est ignoré. Les autres versions ont les leurs quand elles sont lues."},
			"de":    {Name: "Vorschaubilder erstellen", Description: "Erstellt die Vorschaubilder und Kapitelbilder, die den Dateien der lokalen Ordner fehlen, eine Datei nach der anderen, solange sie unter Einstellungen › Vorschaubilder (Trickplay) aktiviert sind; eine Datei, die keine haben kann, wird übersprungen. Andere Versionen erhalten ihre, wenn sie abgespielt werden."},
			"es":    {Name: "Crear las miniaturas", Description: "Crea las miniaturas de avance y las imágenes de capítulos que les faltan a los archivos de las carpetas locales, un archivo a la vez, mientras estén activadas en Ajustes › Miniaturas (trickplay); un archivo que no puede tenerlas se omite. Las demás versiones reciben las suyas al reproducirse."},
			"it":    {Name: "Crea le miniature", Description: "Crea le miniature di scorrimento e le immagini dei capitoli che mancano ai file delle cartelle locali, un file alla volta, finché sono attivate in Impostazioni › Miniature (trickplay); un file che non può averle viene saltato. Le altre versioni ricevono le loro quando vengono riprodotte."},
			"pt-BR": {Name: "Criar as miniaturas", Description: "Cria as miniaturas de navegação e as imagens de capítulos que faltam aos arquivos das pastas locais, um arquivo por vez, enquanto estiverem ativadas em Configurações › Miniaturas (trickplay); um arquivo que não pode tê-las é ignorado. As demais versões recebem as suas quando são reproduzidas."},
		},
		Triggers: []tasks.Trigger{tasks.Daily(3 * time.Hour)},
		Limits:   tasks.Limits{Types: []tasks.TriggerType{tasks.DailyTrigger, tasks.WeeklyTrigger, tasks.IntervalTrigger}, MinInterval: time.Hour},
		Heavy:    true,
		Run: func(ctx context.Context) error {
			return images.MakeLocal(ctx, func(ctx context.Context, each func(library.Version, string) error) error {
				return lib.LocalVersions(ctx, accounts.ID{}, func(item library.Item, version library.Version) error {
					if player.ReadsInput(version) {
						return nil
					}
					return each(version, thumbnails.Title(item))
				})
			})
		},
	})
}

// cleanupTask is the hourly cleanup of what removed sources and catalogs
// left, as a removal does in its transaction: for a user deleted with
// their own sources, a catalog an addon dropped, or a row deleted in the
// database. It forgets the home videos of removed folders past their days
// too, as scans do. Sources that changed during each attempt of the
// cleanup leave it to the next run, a run that completes.
func cleanupTask(lib *library.Service, folders *localfiles.Service, logger *slog.Logger) tasks.Task {
	return tasks.Task{
		Key:      "CleanUpRemovedSources",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Clean up removed sources", Description: "Deletes what sources removed and catalogs their addons dropped left behind: their libraries, collections and channels, their scheduled recordings, and their place in smart lists, hidden libraries and Live TV limits; titles they listed go to the next catalog that lists them."},
			"fr":    {Name: "Nettoyer les sources supprimées", Description: "Supprime ce que les sources supprimées et les catalogues retirés par leurs addons ont laissé\u202f: leurs médiathèques, collections et chaînes, leurs enregistrements programmés, et leur place dans les listes intelligentes, les médiathèques masquées et les limites de TV en direct\u202f; les titres qu’ils listaient passent au prochain catalogue qui les liste."},
			"de":    {Name: "Entfernte Quellen aufräumen", Description: "Löscht, was entfernte Quellen und von ihren Add-ons entfernte Kataloge hinterlassen haben: ihre Bibliotheken, Sammlungen und Kanäle, ihre geplanten Aufnahmen und ihren Platz in intelligenten Listen, ausgeblendeten Bibliotheken und Live-TV-Grenzen; die Titel, die sie listeten, gehen an den nächsten Katalog, der sie listet."},
			"es":    {Name: "Limpiar las fuentes eliminadas", Description: "Borra lo que dejaron las fuentes eliminadas y los catálogos que sus extensiones retiraron: sus bibliotecas, colecciones y canales, sus grabaciones programadas y su lugar en las listas inteligentes, las bibliotecas ocultas y los límites de televisión en vivo; los títulos que listaban pasan al siguiente catálogo que los liste."},
			"it":    {Name: "Pulisci le fonti rimosse", Description: "Elimina ciò che hanno lasciato le fonti rimosse e i cataloghi tolti dai loro add-on: le loro librerie, collezioni e canali, le loro registrazioni programmate e il loro posto nelle liste intelligenti, nelle librerie nascoste e nei limiti della Diretta TV; i titoli che elencavano passano al prossimo catalogo che li elenca."},
			"pt-BR": {Name: "Limpar as fontes removidas", Description: "Exclui o que as fontes removidas e os catálogos retirados pelos complementos deixaram: suas bibliotecas, coleções e canais, suas gravações agendadas e seu lugar nas listas inteligentes, nas bibliotecas ocultas e nos limites de TV ao Vivo; os títulos que listavam passam para o próximo catálogo que os liste."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(library.LeftoversInterval)},
		Limits:   tasks.Limits{MinInterval: 15 * time.Minute},
		Run: func(ctx context.Context) error {
			cleaned, err := lib.CleanUpRemoved(ctx)
			switch {
			case errors.Is(err, library.ErrSourcesChanged):
				logger.Info("The cleanup of removed sources waits for the next run, as sources changed meanwhile")
			case err != nil:
				return err
			case cleaned.Any():
				logger.Info("Cleaned up what removed sources left", "items", cleaned.Items, "released", cleaned.Released, "rows", cleaned.Rows)
			}
			forgotten, err := folders.ForgetGoneVideos(ctx)
			if forgotten > 0 {
				logger.Info("Forgot the home videos gone long ago", "videos", forgotten)
			}
			return err
		},
	}
}

// registerRecordingTasks registers the periodic jobs of Live TV recording,
// which do nothing while it is off, and the reading of the recordings not
// read yet for their commercials, which does nothing while that is off:
// the scheduler itself runs on its own (see recordings.Service.Run).
func registerRecordingTasks(registry *tasks.Registry, recorder *recordings.Service, breaks *commercials.Service) {
	registry.Register(tasks.Task{
		Key:      "DeleteOldRecordings",
		Category: tasks.CategoryLiveTV,
		Text: map[string]tasks.Text{
			"en":    {Name: "Delete old recordings", Description: "Deletes the Live TV recordings older than the number of days the settings keep them."},
			"fr":    {Name: "Supprimer les anciens enregistrements", Description: "Supprime les enregistrements de TV en direct plus anciens que le nombre de jours choisi dans les paramètres."},
			"de":    {Name: "Alte Aufnahmen löschen", Description: "Löscht die Live-TV-Aufnahmen, die älter sind als die in den Einstellungen festgelegte Anzahl Tage."},
			"es":    {Name: "Borrar las grabaciones antiguas", Description: "Borra las grabaciones de televisión en vivo más antiguas que el número de días elegido en los ajustes."},
			"it":    {Name: "Elimina le vecchie registrazioni", Description: "Elimina le registrazioni della Diretta TV più vecchie del numero di giorni scelto nelle impostazioni."},
			"pt-BR": {Name: "Excluir gravações antigas", Description: "Exclui as gravações de TV ao Vivo mais antigas que o número de dias definido nas configurações."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(recordings.SweepInterval)},
		Limits:   tasks.Limits{MinInterval: time.Hour},
		Run:      recorder.SweepRecordings,
	})
	registry.Register(tasks.Task{
		Key:      "ScheduleSeriesRecordings",
		Category: tasks.CategoryLiveTV,
		Text: map[string]tasks.Text{
			"en":    {Name: "Schedule series recordings", Description: "Looks in the guide for the new programmes of each series recording and schedules them."},
			"fr":    {Name: "Programmer les enregistrements de séries", Description: "Cherche dans le guide les nouvelles émissions de chaque série enregistrée et les programme."},
			"de":    {Name: "Serienaufnahmen planen", Description: "Sucht im Fernsehprogramm die neuen Sendungen jeder Serienaufnahme und plant sie ein."},
			"es":    {Name: "Programar las grabaciones de series", Description: "Busca en la guía los nuevos programas de cada grabación de serie y los programa."},
			"it":    {Name: "Pianifica le registrazioni delle serie TV", Description: "Cerca nella guida i nuovi programmi di ogni registrazione di serie TV e li pianifica."},
			"pt-BR": {Name: "Agendar gravações de séries", Description: "Procura no guia os novos programas de cada gravação de série e os agenda."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(recordings.SeriesRefreshInterval)},
		Limits:   tasks.Limits{Locked: tasks.LockedRecordings},
		Run:      recorder.RefreshSeriesTimers,
	})
	registry.Register(tasks.Task{
		Key:      "FindCommercials",
		Category: tasks.CategoryLiveTV,
		Text: map[string]tasks.Text{
			"en":    {Name: "Find commercials in recordings", Description: "Reads the finished recordings not read yet for their commercial breaks, one at a time, while Find commercials in recordings is on under Settings › Recordings. Each recording is otherwise read once it ends."},
			"fr":    {Name: "Trouver les publicités des enregistrements", Description: "Lit les enregistrements terminés pas encore lus pour trouver leurs coupures publicitaires, un à la fois, quand Trouver les publicités des enregistrements est activé dans Paramètres › Enregistrements. Chaque enregistrement est sinon lu dès qu’il se termine."},
			"de":    {Name: "Werbung in Aufnahmen erkennen", Description: "Liest die beendeten, noch nicht gelesenen Aufnahmen nacheinander auf Werbeunterbrechungen, solange „Werbung in Aufnahmen erkennen“ unter Einstellungen › Aufnahmen aktiviert ist. Sonst wird jede Aufnahme gelesen, sobald sie endet."},
			"es":    {Name: "Detectar anuncios en las grabaciones", Description: "Lee, de una en una, las grabaciones terminadas aún no leídas para encontrar sus pausas publicitarias, mientras «Detectar anuncios en las grabaciones» está activado en Ajustes › Grabaciones. Si no, cada grabación se lee en cuanto termina."},
			"it":    {Name: "Trova la pubblicità nelle registrazioni", Description: "Legge, una alla volta, le registrazioni terminate non ancora lette per trovarne le interruzioni pubblicitarie, finché «Trova la pubblicità nelle registrazioni» è attivo in Impostazioni › Registrazioni. Altrimenti ogni registrazione viene letta appena termina."},
			"pt-BR": {Name: "Encontrar comerciais nas gravações", Description: "Lê, uma de cada vez, as gravações terminadas ainda não lidas para encontrar seus intervalos comerciais, enquanto “Encontrar comerciais nas gravações” estiver ativado em Configurações › Gravações. Caso contrário, cada gravação é lida assim que termina."},
		},
		Triggers: []tasks.Trigger{tasks.Every(commercials.RunInterval)},
		Limits:   tasks.Limits{MinInterval: time.Hour},
		Heavy:    true,
		Run:      breaks.Run,
	})
}

// registerBackupTask registers the database backup: it runs every day at
// backup.DefaultTime by default while backups are on, and by hand only,
// failing, while they are off.
func registerBackupTask(registry *tasks.Registry, backups *backup.Service) {
	registry.Register(tasks.Task{
		Key:      backup.TaskKey,
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Back up the database", Description: "Copies the database into the backup folder, while backups are on, sends the copies to the backup destinations, and deletes the oldest copies past the number each place keeps."},
			"fr":    {Name: "Sauvegarder la base de données", Description: "Copie la base de données dans le dossier des sauvegardes, quand elles sont activées, envoie les copies aux destinations des sauvegardes, et supprime les plus anciennes copies au-delà du nombre que chaque endroit conserve."},
			"de":    {Name: "Datenbank sichern", Description: "Kopiert die Datenbank in den Backup-Ordner, solange Backups aktiviert sind, sendet die Kopien an die Backup-Ziele und löscht die ältesten Kopien über die Anzahl hinaus, die jeder Ort behält."},
			"es":    {Name: "Hacer una copia de seguridad de la base de datos", Description: "Copia la base de datos en la carpeta de las copias de seguridad, mientras estén activadas, envía las copias a los destinos de las copias de seguridad y borra las copias más antiguas que superen el número que conserva cada lugar."},
			"it":    {Name: "Esegui il backup del database", Description: "Copia il database nella cartella dei backup, finché i backup sono attivi, invia le copie alle destinazioni dei backup ed elimina le copie più vecchie oltre il numero che ogni posizione conserva."},
			"pt-BR": {Name: "Fazer backup do banco de dados", Description: "Copia o banco de dados para a pasta de backups, enquanto os backups estiverem ativados, envia as cópias para os destinos de backup e exclui as cópias mais antigas além do número que cada local mantém."},
		},
		Triggers: []tasks.Trigger{tasks.Daily(backup.DefaultTime)},
		Limits:   tasks.Limits{Types: []tasks.TriggerType{tasks.DailyTrigger, tasks.WeeklyTrigger, tasks.IntervalTrigger}, MinInterval: 6 * time.Hour},
		Enabled:  backups.Available,
		Heavy:    true,
		Run:      backups.Run,
	})
}

// registerTasteTask registers the building of the users' taste profiles,
// every hour and at start.
func registerTasteTask(registry *tasks.Registry, tastes *taste.Service) {
	registry.Register(tasks.Task{
		Key:      "BuildTasteProfiles",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Build taste profiles", Description: "Builds each user's taste profile again from the movies and series they finished, watched again, stopped early, liked, disliked, marked as favorites and hid, for Top picks for you and the order of similar titles, suggestions and movie recommendations: every hour."},
			"fr":    {Name: "Construire les profils de goûts", Description: "Reconstruit le profil de goûts de chaque utilisateur à partir des films et des séries qu’il a terminés, revus, arrêtés tôt, aimés, pas aimés, mis en favoris et masqués, pour Sélection pour vous et l’ordre des titres similaires, des suggestions et des recommandations de films\u202f: toutes les heures."},
			"de":    {Name: "Geschmacksprofile erstellen", Description: "Erstellt das Geschmacksprofil jedes Benutzers neu aus den Filmen und Serien, die er zu Ende gesehen, erneut gesehen, früh abgebrochen, gemocht, nicht gemocht, zu Favoriten gemacht und ausgeblendet hat, für Top-Tipps für dich und die Reihenfolge ähnlicher Titel, Vorschläge und Filmempfehlungen: jede Stunde."},
			"es":    {Name: "Crear los perfiles de gustos", Description: "Vuelve a crear el perfil de gustos de cada usuario a partir de las películas y series que terminó, volvió a ver, dejó pronto, le gustaron, no le gustaron, marcó como favoritas y ocultó, para Recomendados para usted y el orden de los títulos similares, las sugerencias y las recomendaciones de películas: cada hora."},
			"it":    {Name: "Crea i profili dei gusti", Description: "Ricrea il profilo dei gusti di ogni utente dai film e dalle serie che ha finito, rivisto, interrotto presto, apprezzato, non apprezzato, messo tra i preferiti e nascosto, per Scelti per te e l’ordine dei titoli simili, dei suggerimenti e dei film consigliati: ogni ora."},
			"pt-BR": {Name: "Criar os perfis de gosto", Description: "Cria de novo o perfil de gosto de cada usuário a partir dos filmes e séries que ele terminou, reviu, largou cedo, curtiu, não curtiu, marcou como favoritos e ocultou, para Escolhas para você e a ordem dos títulos semelhantes, das sugestões e das recomendações de filmes: a cada hora."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(taste.BuildInterval)},
		Limits:   tasks.Limits{MinInterval: 15 * time.Minute},
		Run:      tastes.BuildAll,
	})
}

// registerPlaybackHistoryTask registers the daily cleanup of the playback
// history: it deletes the playbacks older than the days the settings keep.
func registerPlaybackHistoryTask(registry *tasks.Registry, history *plays.History, logger *slog.Logger) {
	registry.Register(tasks.Task{
		Key:      "CleanPlaybackHistory",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Clean the playback history", Description: "Deletes the playbacks older than the days to keep set under Settings › Playback."},
			"fr":    {Name: "Nettoyer l’historique de lecture", Description: "Supprime les lectures plus anciennes que le nombre de jours à conserver choisi dans Paramètres › Lecture."},
			"de":    {Name: "Wiedergabeverlauf bereinigen", Description: "Löscht die Wiedergaben, die älter sind als die unter Einstellungen › Wiedergabe festgelegten Tage."},
			"es":    {Name: "Limpiar el historial de reproducción", Description: "Borra las reproducciones más antiguas que los días que se conservan, elegidos en Ajustes › Reproducción."},
			"it":    {Name: "Pulisci la cronologia di riproduzione", Description: "Elimina le riproduzioni più vecchie dei giorni da conservare scelti in Impostazioni › Riproduzione."},
			"pt-BR": {Name: "Limpar o histórico de reprodução", Description: "Exclui as reproduções mais antigas que os dias a manter definidos em Configurações › Reprodução."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(plays.SweepInterval)},
		Limits:   tasks.Limits{MinInterval: time.Hour},
		Run: func(ctx context.Context) error {
			deleted, err := history.Sweep(ctx)
			if deleted > 0 {
				logger.Info("Deleted old playbacks from the history", "playbacks", deleted)
			}
			return err
		},
	})
}

// registerSummaryTasks registers the weekly summary and the month and year
// in review, by hand only: their schedule is the day and hour of Settings ›
// Notifications, which the notifications follow themselves (see
// notifications.Service.CheckSummary).
func registerSummaryTasks(registry *tasks.Registry, notifier *notifications.Service) {
	send := func(event string) func(context.Context) error {
		return func(ctx context.Context) error { return notifier.SendSummary(ctx, event) }
	}
	registry.Register(tasks.Task{
		Key:      "SendWeeklySummary",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Send the weekly summary", Description: "Sends the summary of the last 7 days now to every notification target that chose it. Every week, it is sent on its own at the day and hour set under Settings › Notifications."},
			"fr":    {Name: "Envoyer le résumé de la semaine", Description: "Envoie tout de suite le résumé des 7 derniers jours à toutes les cibles de notification qui l’ont choisi. Chaque semaine, il est envoyé de lui-même au jour et à l’heure choisis dans Paramètres › Notifications."},
			"de":    {Name: "Wochenzusammenfassung senden", Description: "Sendet die Zusammenfassung der letzten 7 Tage sofort an jedes Benachrichtigungsziel, das sie gewählt hat. Jede Woche wird sie von selbst an dem Tag und zu der Stunde gesendet, die unter Einstellungen › Benachrichtigungen festgelegt sind."},
			"es":    {Name: "Enviar el resumen semanal", Description: "Envía ahora el resumen de los últimos 7 días a cada destino de notificaciones que lo eligió. Cada semana se envía solo el día y a la hora elegidos en Ajustes › Notificaciones."},
			"it":    {Name: "Invia il riepilogo settimanale", Description: "Invia subito il riepilogo degli ultimi 7 giorni a ogni destinazione delle notifiche che l’ha scelto. Ogni settimana viene inviato da solo nel giorno e all’ora scelti in Impostazioni › Notifiche."},
			"pt-BR": {Name: "Enviar o resumo semanal", Description: "Envia agora o resumo dos últimos 7 dias para cada destino de notificação que o escolheu. Toda semana, ele é enviado sozinho no dia e na hora definidos em Configurações › Notificações."},
		},
		Limits: tasks.Limits{Locked: tasks.LockedNotifications},
		Effect: tasks.Sends,
		Run:    send(notifications.WeeklySummary),
	})
	registry.Register(tasks.Task{
		Key:      "SendMonthlySummary",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Send the month in review", Description: "Sends the review of the last month now to every notification target that chose it. Every month, it is sent on its own on the 1st, at the hour of the weekly summary."},
			"fr":    {Name: "Envoyer le bilan du mois", Description: "Envoie tout de suite le bilan du mois dernier à toutes les cibles de notification qui l’ont choisi. Chaque mois, il est envoyé de lui-même le 1er, à l’heure du résumé de la semaine."},
			"de":    {Name: "Monatsrückblick senden", Description: "Sendet den Rückblick auf den letzten Monat sofort an jedes Benachrichtigungsziel, das ihn gewählt hat. Jeden Monat wird er von selbst am 1. gesendet, zur Stunde der Wochenzusammenfassung."},
			"es":    {Name: "Enviar el resumen del mes", Description: "Envía ahora el resumen del último mes a cada destino de notificaciones que lo eligió. Cada mes se envía solo el día 1, a la hora del resumen semanal."},
			"it":    {Name: "Invia il mese in sintesi", Description: "Invia subito la sintesi dell’ultimo mese a ogni destinazione delle notifiche che l’ha scelta. Ogni mese viene inviata da sola il giorno 1, all’ora del riepilogo settimanale."},
			"pt-BR": {Name: "Enviar a retrospectiva do mês", Description: "Envia agora a retrospectiva do último mês para cada destino de notificação que a escolheu. Todo mês, ela é enviada sozinha no dia 1º, na hora do resumo semanal."},
		},
		Limits: tasks.Limits{Locked: tasks.LockedNotifications},
		Effect: tasks.Sends,
		Run:    send(notifications.MonthlySummary),
	})
	registry.Register(tasks.Task{
		Key:      "SendYearlySummary",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Send the year in review", Description: "Sends the review of the last year now to every notification target that chose it. Every year, it is sent on its own on January 1st, at the hour of the weekly summary."},
			"fr":    {Name: "Envoyer le bilan de l’année", Description: "Envoie tout de suite le bilan de l’année dernière à toutes les cibles de notification qui l’ont choisi. Chaque année, il est envoyé de lui-même le 1er janvier, à l’heure du résumé de la semaine."},
			"de":    {Name: "Jahresrückblick senden", Description: "Sendet den Rückblick auf das letzte Jahr sofort an jedes Benachrichtigungsziel, das ihn gewählt hat. Jedes Jahr wird er von selbst am 1. Januar gesendet, zur Stunde der Wochenzusammenfassung."},
			"es":    {Name: "Enviar el resumen del año", Description: "Envía ahora el resumen del último año a cada destino de notificaciones que lo eligió. Cada año se envía solo el 1 de enero, a la hora del resumen semanal."},
			"it":    {Name: "Invia l’anno in sintesi", Description: "Invia subito la sintesi dell’ultimo anno a ogni destinazione delle notifiche che l’ha scelta. Ogni anno viene inviata da sola il 1º gennaio, all’ora del riepilogo settimanale."},
			"pt-BR": {Name: "Enviar a retrospectiva do ano", Description: "Envia agora a retrospectiva do último ano para cada destino de notificação que a escolheu. Todo ano, ela é enviada sozinha em 1º de janeiro, na hora do resumo semanal."},
		},
		Limits: tasks.Limits{Locked: tasks.LockedNotifications},
		Effect: tasks.Sends,
		Run:    send(notifications.YearlySummary),
	})
}

// forgetVersionListsTask forgets the version lists of every addon, and
// logs how many it forgot. Every title then asks its addons again: it
// runs only when an administrator starts it.
func forgetVersionListsTask(lib *library.Service, logger *slog.Logger) tasks.Task {
	return tasks.Task{
		Key:      "ForgetVersionLists",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Forget the version lists", Description: "Forgets the versions and subtitles the addons listed for every title, those kept across restarts included, so that each title asks its addons again. Pinned versions and blocked files stay. Afterwards, the first play of each title waits for the addons again, and the addons get more requests for a while."},
			"fr":    {Name: "Oublier les listes de versions", Description: "Oublie les versions et les sous-titres que les addons ont donnés pour chaque titre, y compris ceux gardés d’un redémarrage à l’autre, pour que chaque titre redemande à ses addons. Les versions épinglées et les fichiers bloqués restent. Ensuite, la première lecture de chaque titre attend de nouveau les addons, et les addons reçoivent plus de demandes pendant un moment."},
			"de":    {Name: "Versionslisten vergessen", Description: "Vergisst die Versionen und Untertitel, die die Add-ons für jeden Titel gelistet haben, auch die über Neustarts hinweg behaltenen, damit jeder Titel seine Add-ons erneut fragt. Angeheftete Versionen und gesperrte Dateien bleiben. Danach wartet die erste Wiedergabe jedes Titels wieder auf die Add-ons, und die Add-ons erhalten eine Zeit lang mehr Anfragen."},
			"es":    {Name: "Olvidar las listas de versiones", Description: "Olvida las versiones y los subtítulos que las extensiones indicaron para cada título, incluidos los conservados entre reinicios, para que cada título vuelva a consultar a sus extensiones. Las versiones fijadas y los archivos bloqueados se mantienen. Después, la primera reproducción de cada título vuelve a esperar a las extensiones, y las extensiones reciben más solicitudes durante un tiempo."},
			"it":    {Name: "Dimentica gli elenchi delle versioni", Description: "Dimentica le versioni e i sottotitoli che gli add-on hanno elencato per ogni titolo, compresi quelli conservati da un riavvio all’altro, così ogni titolo interpella di nuovo i suoi add-on. Le versioni fissate e i file bloccati restano. In seguito, la prima riproduzione di ogni titolo attende di nuovo gli add-on, e gli add-on ricevono più richieste per un po’."},
			"pt-BR": {Name: "Esquecer as listas de versões", Description: "Esquece as versões e as legendas que os complementos listaram para cada título, inclusive as mantidas entre reinicializações, para que cada título consulte de novo seus complementos. As versões fixadas e os arquivos bloqueados permanecem. Depois, a primeira reprodução de cada título espera de novo pelos complementos, e os complementos recebem mais solicitações por um tempo."},
		},
		Limits: tasks.Limits{Locked: tasks.LockedByHand},
		Effect: tasks.Forgets,
		Run: func(ctx context.Context) error {
			forgotten, err := lib.ForgetVersionLists(ctx)
			logger.Info("Version lists forgotten", "lists", forgotten)
			return err
		},
	}
}

// refreshSourcesTime is when the sources are refreshed by default: at
// night, between the thumbnails at 3:00 and the backup at 4:00, and clear
// of the hours daylight saving time skips or repeats.
const refreshSourcesTime = 3*time.Hour + 30*time.Minute

// refreshSourcesTask downloads again the manifest of every addon, the
// server's and users' own, as their Refresh button does, and logs how many
// it refreshed, held, could not read and skipped (see
// addons.Store.RefreshSources): every day at refreshSourcesTime by
// default. A server upgraded gets it too, as no task_triggers row names
// the task until an administrator changes its triggers.
func refreshSourcesTask(sources *addons.Store, users *accounts.Store, logger *slog.Logger) tasks.Task {
	return tasks.Task{
		Key:      "RefreshSources",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Refresh the sources", Description: "Downloads again the manifest of every Stremio or Eclipse addon, the server's and users' own, as its Refresh button does, so that the catalogs an addon added or renamed show without waiting for that button. An addon that cannot be read is left as it is. A library whose catalog an addon no longer lists is removed only once a run at least 30 minutes later finds it missing too. Users' own addons are skipped while they are off for them."},
			"fr":    {Name: "Actualiser les sources", Description: "Télécharge à nouveau le manifeste de chaque addon Stremio ou Eclipse, ceux du serveur comme les addons personnels des utilisateurs, comme le fait son bouton Actualiser, pour que les catalogues qu’un addon a ajoutés ou renommés apparaissent sans attendre ce bouton. Un addon qui ne peut pas être lu reste tel quel. Une médiathèque dont un addon ne liste plus le catalogue n’est supprimée qu’une fois qu’une exécution au moins 30 minutes plus tard le trouve absent elle aussi. Les addons personnels des utilisateurs sont ignorés tant qu’ils leur sont désactivés."},
			"de":    {Name: "Quellen aktualisieren", Description: "Lädt das Manifest jedes Stremio- oder Eclipse-Add-ons erneut herunter, die des Servers und die eigenen Add-ons der Benutzer, wie es seine Schaltfläche „Aktualisieren“ tut, damit die Kataloge, die ein Add-on hinzugefügt oder umbenannt hat, erscheinen, ohne auf diese Schaltfläche zu warten. Ein Add-on, das sich nicht lesen lässt, bleibt, wie es ist. Eine Bibliothek, deren Katalog ein Add-on nicht mehr listet, wird erst entfernt, wenn ein mindestens 30 Minuten späterer Lauf ihn ebenfalls nicht findet. Die eigenen Add-ons der Benutzer werden übersprungen, solange sie für sie ausgeschaltet sind."},
			"es":    {Name: "Actualizar las fuentes", Description: "Vuelve a descargar el manifiesto de cada extensión de Stremio o Eclipse, las del servidor y las extensiones propias de los usuarios, como lo hace su botón Actualizar, para que los catálogos que una extensión ha añadido o renombrado aparezcan sin esperar a ese botón. Una extensión que no se puede leer se queda como está. Una biblioteca cuyo catálogo una extensión ya no indica solo se elimina cuando una ejecución al menos 30 minutos posterior tampoco lo encuentra. Las extensiones propias de los usuarios se omiten mientras estén desactivadas para ellos."},
			"it":    {Name: "Aggiorna le origini", Description: "Scarica di nuovo il manifest di ogni add-on Stremio o Eclipse, quelli del server e gli add-on personali degli utenti, come fa il suo pulsante Aggiorna, così i cataloghi che un add-on ha aggiunto o rinominato compaiono senza attendere quel pulsante. Un add-on che non si riesce a leggere resta com’è. Una libreria il cui catalogo un add-on non elenca più viene rimossa solo quando un’esecuzione almeno 30 minuti dopo non lo trova a sua volta. Gli add-on personali degli utenti vengono saltati finché sono disattivati per loro."},
			"pt-BR": {Name: "Atualizar as fontes", Description: "Baixa de novo o manifesto de cada complemento Stremio ou Eclipse, os do servidor e os complementos próprios dos usuários, como faz o seu botão Atualizar, para que os catálogos que um complemento adicionou ou renomeou apareçam sem esperar por esse botão. Um complemento que não pode ser lido fica como está. Uma biblioteca cujo catálogo um complemento não lista mais só é removida quando uma execução pelo menos 30 minutos depois também não o encontra. Os complementos próprios dos usuários são ignorados enquanto estiverem desativados para eles."},
		},
		Triggers: []tasks.Trigger{tasks.Daily(refreshSourcesTime)},
		Limits:   tasks.Limits{Types: []tasks.TriggerType{tasks.DailyTrigger, tasks.WeeklyTrigger, tasks.IntervalTrigger}, MinInterval: time.Hour},
		Run: func(ctx context.Context) error {
			all, err := users.Users(ctx)
			if err != nil {
				return err
			}
			done, err := sources.RefreshSources(ctx, all, users.Settings(), logger)
			logger.Info("Sources refreshed", "refreshed", done.Refreshed, "held", done.Held, "failed", done.Failed, "skipped", done.Skipped)
			return err
		},
	}
}

// emptySourceCacheTask empties the cache of files being read, but for the
// files being read, and logs the bytes it freed: the tasks tell no more
// of a run than how it ended. It has no trigger by default, and runs
// whenever an administrator starts it.
func emptySourceCacheTask(sources *source.Cache, logger *slog.Logger) tasks.Task {
	return tasks.Task{
		Key:      "EmptySourceCache",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Empty the cache of files being read", Description: "Removes the parts of files kept in the cache of files being read, but those of the files being read now and those read in the last 30 seconds; the torrents playing keep their pieces. The disk space and the days set under Settings › Playback already bound the cache, so emptying it is rarely needed, and what is played again afterwards is downloaded again. It has no trigger by default."},
			"fr":    {Name: "Vider le cache des fichiers lus", Description: "Supprime les parties de fichiers gardées dans le cache des fichiers en cours de lecture, sauf celles des fichiers lus en ce moment et celles lues dans les 30 dernières secondes\u202f; les torrents en cours de lecture gardent leurs morceaux. L’espace disque et les jours choisis dans Paramètres › Lecture bornent déjà le cache\u202f: le vider est rarement utile, et ce qui est relu ensuite est téléchargé à nouveau. Elle n’a aucun déclencheur par défaut."},
			"de":    {Name: "Cache der gelesenen Dateien leeren", Description: "Entfernt die im Cache der gelesenen Dateien behaltenen Teile, außer denen der gerade gelesenen Dateien und denen, die in den letzten 30 Sekunden gelesen wurden; laufende Torrents behalten ihre Stücke. Speicherplatz und Tage unter Einstellungen › Wiedergabe begrenzen den Cache bereits, daher ist das Leeren selten nötig, und was danach erneut abgespielt wird, wird erneut heruntergeladen. Standardmäßig hat sie keinen Auslöser."},
			"es":    {Name: "Vaciar la caché de archivos en lectura", Description: "Borra las partes de archivos conservadas en la caché de archivos en lectura, salvo las de los archivos que se están leyendo y las leídas en los últimos 30 segundos; los torrents en reproducción conservan sus piezas. El espacio en disco y los días elegidos en Ajustes › Reproducción ya limitan la caché, así que vaciarla rara vez hace falta, y lo que se reproduce de nuevo después se vuelve a descargar. No tiene ningún activador por defecto."},
			"it":    {Name: "Svuota la cache dei file in lettura", Description: "Elimina le parti di file conservate nella cache dei file in lettura, tranne quelle dei file letti in questo momento e quelle lette negli ultimi 30 secondi; i torrent in riproduzione conservano i loro pezzi. Lo spazio su disco e i giorni scelti in Impostazioni › Riproduzione limitano già la cache, quindi svuotarla serve di rado, e ciò che viene riprodotto di nuovo in seguito viene scaricato di nuovo. Per impostazione predefinita non ha alcun attivatore."},
			"pt-BR": {Name: "Esvaziar o cache de arquivos em leitura", Description: "Exclui as partes de arquivos mantidas no cache de arquivos em leitura, exceto as dos arquivos sendo lidos agora e as lidas nos últimos 30 segundos; os torrents em reprodução mantêm suas partes. O espaço em disco e os dias definidos em Configurações › Reprodução já limitam o cache, então esvaziá-lo raramente é necessário, e o que for reproduzido de novo depois é baixado de novo. Por padrão, não tem nenhum gatilho."},
		},
		Limits: tasks.Limits{MinInterval: 6 * time.Hour},
		Effect: tasks.Forgets,
		Run: func(context.Context) error {
			logger.Info("The cache of files being read was emptied", "freed_bytes", sources.Empty())
			return nil
		},
	}
}

// timeGraphicsCardTask times the GPU chosen and the processor's HDR
// tone mapping again once Polyfin is quiet, every 24 hours, and at once
// when started by hand (see hls.Manager.Retime).
func timeGraphicsCardTask(segments *hls.Manager) tasks.Task {
	return tasks.Task{
		Key:      "TimeGraphicsCard",
		Category: tasks.CategoryMaintenance,
		Text: map[string]tasks.Text{
			"en":    {Name: "Time the graphics card", Description: "Times again how fast the graphics card converts video, and how fast the processor converts HDR to SDR, once Polyfin has converted nothing for 10 minutes; the best timings of the last 7 days are kept. Started by hand, it times as soon as nothing is converted."},
			"fr":    {Name: "Chronométrer la carte graphique", Description: "Chronomètre à nouveau la vitesse à laquelle la carte graphique convertit la vidéo, et celle à laquelle le processeur convertit le HDR en SDR, une fois que Polyfin n’a rien converti pendant 10 minutes\u202f; les meilleurs temps des 7 derniers jours sont gardés. Lancée à la main, elle chronomètre dès que rien n’est converti."},
			"de":    {Name: "Grafikkarte messen", Description: "Misst erneut, wie schnell die Grafikkarte Video konvertiert und wie schnell der Prozessor HDR zu SDR konvertiert, sobald Polyfin 10 Minuten lang nichts konvertiert hat; die besten Messungen der letzten 7 Tage werden behalten. Von Hand gestartet, misst sie, sobald nichts konvertiert wird."},
			"es":    {Name: "Cronometrar la tarjeta gráfica", Description: "Vuelve a medir la velocidad a la que la tarjeta gráfica convierte el vídeo y el procesador convierte HDR a SDR, cuando Polyfin no ha convertido nada durante 10 minutos; se conservan las mejores mediciones de los últimos 7 días. Iniciada a mano, mide en cuanto no se convierte nada."},
			"it":    {Name: "Cronometra la scheda grafica", Description: "Misura di nuovo la velocità con cui la scheda grafica converte il video e il processore converte da HDR a SDR, quando Polyfin non ha convertito nulla per 10 minuti; si conservano le misure migliori degli ultimi 7 giorni. Avviata a mano, misura appena nulla viene convertito."},
			"pt-BR": {Name: "Cronometrar a placa de vídeo", Description: "Mede de novo a velocidade com que a placa de vídeo converte vídeo e o processador converte HDR para SDR, quando o Polyfin não converteu nada por 10 minutos; as melhores medições dos últimos 7 dias são mantidas. Iniciada manualmente, mede assim que nada estiver sendo convertido."},
		},
		Triggers: []tasks.Trigger{tasks.Every(24 * time.Hour)},
		Limits:   tasks.Limits{Types: []tasks.TriggerType{tasks.DailyTrigger, tasks.WeeklyTrigger, tasks.IntervalTrigger}, MinInterval: time.Hour},
		Run:      func(ctx context.Context) error { return segments.Retime(ctx, tasks.ByHand(ctx)) },
	}
}

// registerWatchlistTasks registers the background work on the watchlists:
// every hour and at start, the entries of the titles that wait for them,
// series whose episodes were learnt or aired since; and every hour, the
// checks for versions of the titles not checked for the hours set under
// Settings › Catalogs, telling their users of those found available once
// the notifications read their targets.
func registerWatchlistTasks(registry *tasks.Registry, store *accounts.Store, lists *watchlist.Store, api *jellyfin.Handler,
	notifier *notifications.Service, logger *slog.Logger) {
	registry.Register(tasks.Task{
		Key:      "ExpandWatchlists",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Add the episodes of watchlist series", Description: "Adds to each user's Watchlist playlist the aired episodes of the series their lists brought, once their episodes are known and one has aired, as any playlist takes a series."},
			"fr":    {Name: "Ajouter les épisodes des séries à regarder", Description: "Ajoute à la liste de lecture «\u202fÀ regarder\u202f» de chaque utilisateur les épisodes diffusés des séries que ses listes ont apportées, dès que leurs épisodes sont connus et que l’un d’eux est diffusé, comme toute liste de lecture prend une série."},
			"de":    {Name: "Folgen der Serien auf Merklisten hinzufügen", Description: "Fügt der Wiedergabeliste „Merkliste“ jedes Benutzers die ausgestrahlten Folgen der Serien hinzu, die seine Listen gebracht haben, sobald ihre Folgen bekannt sind und eine ausgestrahlt wurde, wie jede Wiedergabeliste eine Serie aufnimmt."},
			"es":    {Name: "Añadir los episodios de las series para ver", Description: "Añade a la lista de reproducción «Para ver» de cada usuario los episodios emitidos de las series que trajeron sus listas, en cuanto se conocen sus episodios y se ha emitido uno, como cualquier lista de reproducción toma una serie."},
			"it":    {Name: "Aggiungi gli episodi delle serie da guardare", Description: "Aggiunge alla playlist «Da guardare» di ogni utente gli episodi trasmessi delle serie portate dalle sue liste, appena i loro episodi sono noti e uno è stato trasmesso, come ogni playlist prende una serie."},
			"pt-BR": {Name: "Adicionar os episódios das séries para assistir", Description: "Adiciona à playlist “Para assistir” de cada usuário os episódios exibidos das séries trazidas por suas listas, assim que seus episódios são conhecidos e um deles foi exibido, como qualquer playlist recebe uma série."},
		},
		Triggers: []tasks.Trigger{tasks.AtStartup(), tasks.Every(time.Hour)},
		Limits:   tasks.Limits{MinInterval: 15 * time.Minute},
		Run:      lists.ExpandAll,
	})
	checker := watchlist.NewChecker(watchlist.CheckerOptions{
		Store: lists,
		Users: store.Users,
		Hours: func() int { return store.Settings().WatchlistCheckHours },
		Find:  api.FindWatchlistVersions,
		Tell: func(ctx context.Context, user accounts.User, title accounts.ID) {
			select {
			case <-notifier.Loaded():
				notifier.WatchlistTitleAvailable(ctx, user, title)
			case <-ctx.Done():
			}
		},
		Logger: logger,
	})
	registry.Register(tasks.Task{
		Key:      "CheckWatchlists",
		Category: tasks.CategoryLibrary,
		Text: map[string]tasks.Text{
			"en":    {Name: "Look for versions of watchlist titles", Description: "Asks the stream addons for versions of the titles of each user's watchlist not started, 20 titles per user at a time, each again after the hours set under Settings › Catalogs, for the Now available and Still waiting home rows, and tells each user once of a title versions were found for."},
			"fr":    {Name: "Chercher des versions des titres à regarder", Description: "Demande aux addons de flux des versions des titres non commencés de la liste «\u202fÀ regarder\u202f» de chaque utilisateur, 20 titres par utilisateur à la fois, chacun de nouveau après le nombre d’heures choisi dans Paramètres › Catalogues, pour les rangées d’accueil Disponibles et Toujours en attente, et prévient chaque utilisateur une fois d’un titre pour lequel des versions ont été trouvées."},
			"de":    {Name: "Versionen der Titel auf Merklisten suchen", Description: "Fragt die Stream-Add-ons nach Versionen der nicht begonnenen Titel der Merkliste jedes Benutzers, 20 Titel je Benutzer auf einmal, jeden erneut nach den unter Einstellungen › Kataloge festgelegten Stunden, für die Startseitenzeilen Jetzt verfügbar und Noch ausstehend, und benachrichtigt jeden Benutzer einmal über einen Titel, für den Versionen gefunden wurden."},
			"es":    {Name: "Buscar versiones de los títulos para ver", Description: "Pide a las extensiones de streams versiones de los títulos no empezados de la lista «Para ver» de cada usuario, 20 títulos por usuario a la vez, cada uno de nuevo tras las horas elegidas en Ajustes › Catálogos, para las filas de inicio Ya disponible y Aún en espera, y avisa a cada usuario una vez de un título para el que se encontraron versiones."},
			"it":    {Name: "Cerca versioni dei titoli da guardare", Description: "Chiede agli add-on di flussi versioni dei titoli non iniziati della lista «Da guardare» di ogni utente, 20 titoli per utente alla volta, ciascuno di nuovo dopo le ore scelte in Impostazioni › Cataloghi, per le righe iniziali Ora disponibili e Ancora in attesa, e avvisa ogni utente una volta di un titolo per cui sono state trovate versioni."},
			"pt-BR": {Name: "Procurar versões dos títulos para assistir", Description: "Pede aos complementos de streams versões dos títulos não iniciados da lista “Para assistir” de cada usuário, 20 títulos por usuário de cada vez, cada um de novo após as horas definidas em Configurações › Catálogos, para as linhas iniciais Já disponível e Ainda aguardando, e avisa cada usuário uma vez de um título para o qual foram encontradas versões."},
		},
		Triggers: []tasks.Trigger{tasks.Every(watchlist.CheckInterval)},
		Limits:   tasks.Limits{Types: []tasks.TriggerType{tasks.DailyTrigger, tasks.WeeklyTrigger, tasks.IntervalTrigger}, MinInterval: time.Hour},
		Effect:   tasks.Sends,
		Run:      checker.Check,
	})
}

// prepareFolders makes the default recordings or backups folder when the
// settings turn that feature on, and warns about a folder Polyfin cannot
// write into: the feature fails until it is fixed under Settings.
func prepareFolders(settings accounts.Settings, dataDir string, logger *slog.Logger) {
	for _, f := range []struct{ feature, dir, defaultDir string }{
		{"recording", settings.RecordingsDir(dataDir), accounts.DefaultRecordingsFolder(dataDir)},
		{"backups", settings.BackupDir(dataDir), accounts.DefaultBackupFolder(dataDir)},
	} {
		if f.dir == "" {
			continue
		}
		if err := config.PrepareFolder(f.dir, f.dir == f.defaultDir); err != nil {
			logger.Warn("A folder the settings choose cannot be written into", "feature", f.feature, "folder", f.dir, "error", err)
		}
	}
}
