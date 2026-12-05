// Package admin serves the JSON API of the admin interface.
package admin

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/activity"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/appimport"
	"github.com/moodiness/polyfin/internal/appimport/nuvio"
	stremioimport "github.com/moodiness/polyfin/internal/appimport/stremio"
	"github.com/moodiness/polyfin/internal/backup"
	"github.com/moodiness/polyfin/internal/collections"
	"github.com/moodiness/polyfin/internal/config"
	"github.com/moodiness/polyfin/internal/homerows"
	"github.com/moodiness/polyfin/internal/importlinks"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/jellyfinimport"
	"github.com/moodiness/polyfin/internal/letterboxd"
	"github.com/moodiness/polyfin/internal/localfiles"
	"github.com/moodiness/polyfin/internal/logs"
	"github.com/moodiness/polyfin/internal/mediasegments"
	"github.com/moodiness/polyfin/internal/moonfin"
	"github.com/moodiness/polyfin/internal/notifications"
	"github.com/moodiness/polyfin/internal/oidc"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/plays"
	"github.com/moodiness/polyfin/internal/quickconnect"
	"github.com/moodiness/polyfin/internal/ratings"
	"github.com/moodiness/polyfin/internal/recordings"
	"github.com/moodiness/polyfin/internal/redirect"
	"github.com/moodiness/polyfin/internal/reminders"
	"github.com/moodiness/polyfin/internal/smartlists"
	"github.com/moodiness/polyfin/internal/tasks"
	"github.com/moodiness/polyfin/internal/taste"
	"github.com/moodiness/polyfin/internal/themecopy"
	"github.com/moodiness/polyfin/internal/throttle"
	"github.com/moodiness/polyfin/internal/tmdb"
	"github.com/moodiness/polyfin/internal/trackers"
	"github.com/moodiness/polyfin/internal/updatetool"
	"github.com/moodiness/polyfin/internal/virtualtv"
)

const (
	cookieName = "polyfin_session"
	cookiePath = "/admin"
	maxBody    = 64 << 10
	// maxSettingsBody fits the settings with their custom CSS and script at
	// their largest, each character written as JSON's longest escape
	// (\u003c), plus the other settings.
	maxSettingsBody = 6*(2*accounts.MaxCustomCodeBytes+accounts.MaxLoginDisclaimerBytes) + maxBody
	// maxLibrariesBody fits a save of a scope's libraries, up to
	// maxSavedLibraries of them, each with its longest name in JSON's
	// longest escapes, with the catalogs its page showed as new, up to
	// maxShownNew (the update marks every TV catalog off at once).
	maxLibrariesBody = maxSavedLibraries*(6*addons.MaxNameLength+maxCatalogEntryBytes) + maxShownNew*maxCatalogEntryBytes + maxBody
	// maxCatalogEntryBytes bounds an entry naming a catalog: its addon's
	// identifier, its type, identifier and genre, and their JSON keys.
	maxCatalogEntryBytes = 512
	maxSavedLibraries    = 1000
	maxShownNew          = 2000
	readyWait            = 2 * time.Second
)

// Pinger reports whether the database answers.
type Pinger interface {
	Ping(context.Context) error
}

// Options are the dependencies of the admin API.
type Options struct {
	Version      string
	ServerID     string
	Database     Pinger
	Accounts     *accounts.Store
	Addons       *addons.Store
	QuickConnect *quickconnect.Store
	SignIns      *throttle.Failures
	// SetupCode authorizes creating the first administrator. It is printed
	// in the server log at startup while no administrator exists.
	SetupCode string
	Logger    *slog.Logger
	// Now tells the time users' allowed hours are checked against; nil
	// means the system clock.
	Now func() time.Time
	// Guides fetches the XMLTV guides of live TV catalogs and maps their
	// channels.
	Guides Guides
	// Activity records what administrators change for the activity log;
	// nil records nothing.
	Activity *activity.Store
	// ActivityTitles finds which titles the activity log names the
	// administrator still reaches, whose words Recent activity links; nil
	// links none.
	ActivityTitles ActivityTitles
	// DataDir is the folder Polyfin keeps its files in, which holds the
	// default recordings and backups folders.
	DataDir string
	// IPTV stores the IPTV sources, which the addon routes list among the
	// addons.
	IPTV *iptv.Service
	// Folders stores the local folders, which the addon routes list among
	// the addons; nil offers none.
	Folders *localfiles.Service
	// Segments checks the keys of the segment databases before the settings
	// save them; nil saves no key.
	Segments *mediasegments.Service
	// Ratings checks the server's MDBList key for ratings before the
	// settings save it, and tells System › Health how its lookups stand;
	// nil saves no key.
	Ratings *ratings.Service
	// TMDB checks the server's TMDB key before the settings save it; nil
	// saves no key.
	TMDB *tmdb.Client
	// WebClient tells whether Polyfin serves jellyfin-web at /web/.
	WebClient bool
	// ThemeCopier keeps a copy of the files the web player's Custom texts
	// load from elsewhere; nil offers none.
	ThemeCopier *themecopy.Copier
	// InContainer tells whether Polyfin runs in a container, as the Docker
	// image does: the status tells the admin app where local folders are.
	InContainer bool
	// Sessions are the playbacks under way, which the dashboard shows and
	// stops; nil shows none.
	Sessions Sessions
	// Watching shows and changes the Continue Watching and hidden titles
	// of the user signed in, on My account; nil shows none.
	Watching Watching
	// Tasks are the server's periodic jobs; nil shows none.
	Tasks *tasks.Registry
	// Logs keeps the recent log lines, redacted; nil keeps none.
	Logs *logs.Ring
	// Recordings schedules Live TV recordings; nil records nothing.
	Recordings *recordings.Service
	// Library names the channels of recordings.
	Library ItemReader
	// LibraryImages finds and keeps the images of libraries; nil shows
	// none, and refuses to choose them.
	LibraryImages LibraryImages
	// Leftovers counts what removing a source loses, and finds the sources
	// own channels air that are gone; nil counts nothing.
	Leftovers Leftovers
	// LibraryRefreshes reads the descriptions of the server's libraries
	// again; nil offers it for none.
	LibraryRefreshes LibraryRefreshes
	// TitleDescriptions describes IPTV sources' titles with the metadata
	// addons in the background; nil offers it for none.
	TitleDescriptions TitleDescriptions
	// ShownTitles gives users' data to the items the titles of libraries
	// become as they switch between home videos and movies and shows, and
	// decides how libraries of other videos show their titles while none
	// chose; nil does neither.
	ShownTitles ShownTitles
	// Health are what the health page reads.
	Health HealthSources
	// Variables are the POLYFIN_ environment variables in effect,
	// without secrets.
	Variables []config.Variable
	// Trackers connects users' accounts on tracking services; nil offers
	// none.
	Trackers *trackers.Service
	// Backups backs the database up into the folder the settings give
	// while backups are on; nil makes none.
	Backups *backup.Service
	// JellyfinImport imports users and their watch data from Jellyfin
	// servers; nil offers no import.
	JellyfinImport *jellyfinimport.Service
	// AppImport imports the watch data of accounts on apps built on
	// addons; nil offers no import.
	AppImport *appimport.Service
	// Letterboxd imports Letterboxd members' export files; nil offers no
	// import.
	Letterboxd *letterboxd.Service
	// ImportTitles keeps the titles each import did not find, and the
	// links users make of them; nil offers none.
	ImportTitles *importlinks.Store
	// Nuvio reads Nuvio accounts, for AppImport; nil offers none.
	Nuvio *nuvio.Reader
	// Stremio reads Stremio accounts, for AppImport; nil offers none.
	Stremio *stremioimport.Reader
	// Notifications keeps the server's and users' notification targets;
	// nil offers none.
	Notifications *notifications.Service
	// Reminders keeps the users' programme reminders, which My account
	// lists; nil offers none.
	Reminders *reminders.Service
	// Plays keeps the history of the videos played, which the statistics
	// sum; nil offers none.
	Plays *plays.History
	// DLNA manages the devices and profiles of the sharing over DLNA; nil
	// lists none.
	DLNA DLNA
	// SmartLists keeps the smart lists, which SmartPreviews judges before
	// they are saved.
	SmartLists    *smartlists.Store
	SmartPreviews SmartPreviews
	// VirtualChannels keeps the channels Polyfin airs, which
	// ChannelBuilder builds from the library's titles and Playouts stops
	// when they change; nil offers none.
	VirtualChannels *virtualtv.Store
	ChannelBuilder  ChannelBuilder
	Playouts        Playouts
	// HomeRows keeps the rows of the web player's home page, and the rows
	// each user turned off; nil keeps none. HomeRowChoices tells the
	// collections they may list, and HomeRowPreviews a user's rows as the
	// web player shows them; nil previews none.
	HomeRows        *homerows.Store
	HomeRowChoices  HomeRowChoices
	HomeRowPreviews HomeRowPreviews
	// Suggestions is woken as a row is saved, so that a row that tells its
	// users tells them at once when it shows now; nil tells none.
	Suggestions interface{ Wake() }
	// Taste keeps the users' taste profiles, which My account shows each
	// their own; nil keeps none.
	Taste *taste.Service
	// Moonfin keeps what Moonfin's apps sync, which the administrator's
	// defaults, each user's page and My account show; nil shows none.
	Moonfin *moonfin.Store
	// PosterPreviews finds titles to preview the badges over posters on
	// (Settings › Content › Posters); nil previews none.
	PosterPreviews PosterPreviews
	// Sharing finds the titles users give through share links; nil lets
	// no one make a link.
	Sharing Sharing
	// Versions explains titles' versions, pins and blocks them, for the
	// Versions page, and Titles finds the titles it explains; nil offers
	// no page.
	Versions Versions
	Titles   Titles
	// AddonCaches forgets an addon's version lists once its address is
	// replaced, and makes what it gave old on Refresh everything; nil
	// forgets none.
	AddonCaches AddonCaches
	// Signer signs the configure links of addons with the server's secret
	// (see configureLink); nil gives none.
	Signer *playback.Signer
	// Restart stops Polyfin as a signal does, for its container's restart
	// policy, its service manager or Polyfin Desktop to start it again; it
	// returns at once. Nil offers no restart.
	Restart func()
	// NewSigningSecret stores a new signing secret for the server (see
	// database.ReplaceSecret), which the Polyfin Restart has started
	// again signs with. Nil offers no new one.
	NewSigningSecret func(context.Context) error
	// Desktop tells that Polyfin Desktop runs Polyfin: it starts it again,
	// and offers its updates in the data folder (see desktop.Offered).
	Desktop bool
	// UpdateTool sends Update now's requests; nil sends none.
	UpdateTool *updatetool.Client
	// Preferences forgets the display preferences and the configuration
	// Jellyfin apps saved for a user, for Reset my preferences; nil keeps
	// none.
	Preferences PreferencesReset
	// TrackChoices counts and forgets the tracks a user chose on titles,
	// for My account; nil has none.
	TrackChoices TrackChoices
	// LibraryOrders counts and clears the orders of libraries users saved
	// from Jellyfin apps, for Apply this order to every user under Content
	// › Libraries; nil has none.
	LibraryOrders LibraryOrders
	// EpisodeOrders shows and sets the order series show their episodes
	// in, under Content › Libraries; nil offers none.
	EpisodeOrders EpisodeOrders
	// Collections keeps the collections users make, which Content ›
	// Libraries lists and changes; CollectionTitles describes their
	// titles, and CollectionSearch finds what may be added, as
	// jellyfin-web's search does. Any nil offers none.
	Collections      *collections.Store
	CollectionTitles CollectionTitles
	CollectionSearch CollectionSearch
	// ChannelChoices lists the channel groups and channels of the server's
	// Live TV sources, which users' and groups' channel rules name; nil
	// lists none.
	ChannelChoices ChannelChoices
	// renderNodesPattern matches the render nodes listed, as filepath.Glob
	// reads it; empty is defaultRenderNodes. Tests point it at a folder of
	// their own.
	renderNodesPattern string
	// configureRun is signed into every configure link, which so ends
	// with the process that signed it (see signConfigure); empty has New
	// draw one. Tests that sign links of their own set it.
	configureRun string
	// checkAllGap is the time between two checks of a server's addons in
	// a Check all, checkAllTime how long one starts checks (see
	// startCheckAll); zero is defaultCheckAllGap and defaultCheckAllTime.
	// Tests shorten them.
	checkAllGap, checkAllTime time.Duration
}

type handler struct {
	Options
	now func() time.Time
	// checks spaces the checks of addons asked by hand.
	checks spacing
	// checkAll is the last Check all, or the one under way.
	checkAll checkAllRun
	// actions spaces the server's actions: a restart, an update.
	actions spacing
	// steps are the sign-ins waiting for their second step.
	steps pendingSteps
	// provider reaches the identity provider; providerFlows are the
	// sign-ins under way there, by their state, and providerTickets the
	// web client's sign-ins waiting to be traded (see providerStart).
	provider        *oidc.Client
	providerFlows   once[providerFlow]
	providerTickets once[accounts.ID]
	// decryptedDownloads are the downloads of backups decrypted that a
	// passphrase checked allows (see checkBackupPassphrase).
	decryptedDownloads once[decryptedDownload]
	// secrets keeps the report of the stored secrets (see secretsReport).
	secrets secretsCache
	// nowPlayingLinks keeps which titles of Now playing link to the web
	// player (see linkTitles).
	nowPlayingLinks nowPlayingLinks
	// configureUses are the configure links used up (see
	// continueConfigureLink).
	configureUses configureUses
}

// New returns the handler of every /admin/api/ route, and of the configure
// links under /admin/configure/ (see openConfigureLink).
func New(options Options) http.Handler {
	h := &handler{Options: options, now: time.Now}
	if options.Now != nil {
		h.now = options.Now
	}
	if h.Health.Started.IsZero() {
		h.Health.Started = time.Now()
	}
	if h.renderNodesPattern == "" {
		h.renderNodesPattern = defaultRenderNodes
	}
	if h.checkAllGap == 0 {
		h.checkAllGap = defaultCheckAllGap
	}
	if h.checkAllTime == 0 {
		h.checkAllTime = defaultCheckAllTime
	}
	if h.configureRun == "" {
		h.configureRun = newConfigureRun()
	}
	// Starting counts as a restart: a restart is refused within a minute
	// of start-up as within a minute of the last one, which the process
	// that restarted could not tell the new one.
	h.actions.last = map[string]time.Time{"restart": h.Health.Started}
	// The identity provider's client has a transport of its own, a clone
	// of the default one: whoever closes the idle connections of
	// http.DefaultTransport cannot break a sign-in (#958). It follows
	// redirects by redirect's rule, which keeps the token request's form
	// from another host.
	h.provider = oidc.New(&http.Client{Transport: http.DefaultTransport.(*http.Transport).Clone(), Timeout: providerTimeout,
		CheckRedirect: redirect.Follow(redirect.Default)}, h.now)
	// A sign-in waiting for its second step ends with the account's
	// sessions when the account is signed out everywhere.
	options.Accounts.OnSignOutEverywhere(h.steps.forget)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /admin/api/status", h.status)
	// A configure link opens with no session, from any browser or app: a
	// page whose Continue posts back before the configure page opens.
	mux.HandleFunc("GET "+configureLinkPath+"{token}", h.openConfigureLink)
	mux.HandleFunc("POST "+configureLinkPath+"{token}", h.continueConfigureLink)
	mux.HandleFunc("POST /admin/api/setup", h.setup)
	mux.HandleFunc("POST /admin/api/session", h.signIn)
	mux.HandleFunc("POST /admin/api/session/jellyfin", h.signInWithJellyfin)
	mux.HandleFunc("POST /admin/api/session/two-step", h.signInSecondStep)
	mux.HandleFunc("GET /admin/api/invite/{token}", h.publicInvite)
	mux.HandleFunc("POST /admin/api/invite/{token}", h.acceptInvite)
	mux.HandleFunc("GET "+providerPath+"start", h.providerStart)
	mux.HandleFunc("GET "+providerCallbackPath, h.providerCallback)
	mux.HandleFunc("POST "+providerWebPath, h.providerWebSignIn)
	mux.Handle("GET /admin/api/account/provider", h.signedIn(h.ownProvider))
	mux.Handle("POST /admin/api/account/provider/link", h.signedIn(h.startProviderLink))

	mux.Handle("GET /admin/api/session", h.signedInAnyHour(h.session))
	mux.Handle("DELETE /admin/api/session", h.signedInAnyHour(h.signOut))
	mux.Handle("PUT /admin/api/account/password", h.signedIn(h.changePassword))
	mux.Handle("GET /admin/api/account/two-step", h.signedIn(h.ownTwoStep))
	mux.Handle("POST /admin/api/account/two-step/setup", h.signedIn(h.startOwnTwoStep))
	mux.Handle("POST /admin/api/account/two-step/confirm", h.signedIn(h.confirmOwnTwoStep))
	mux.Handle("POST /admin/api/account/two-step/recovery-codes", h.signedIn(h.newOwnRecoveryCodes))
	mux.Handle("POST /admin/api/account/two-step/off", h.signedIn(h.turnOffOwnTwoStep))
	mux.Handle("GET /admin/api/account/devices", h.signedIn(h.ownDevices))
	mux.Handle("DELETE /admin/api/account/devices/{id}", h.signedIn(h.revokeOwnDevice))
	mux.Handle("GET /admin/api/account/tracking", h.signedIn(h.ownTracking))
	mux.Handle("POST /admin/api/account/tracking/{service}", h.signedIn(h.connectTracking))
	mux.Handle("DELETE /admin/api/account/tracking/{service}", h.signedIn(h.disconnectTracking))
	mux.Handle("PATCH /admin/api/account/tracking/{service}", h.signedIn(h.setTrackingImport))
	mux.Handle("POST /admin/api/account/tracking/{service}/import", h.signedIn(h.importTracking))
	mux.Handle("POST /admin/api/account/tracking/{service}/code", h.signedIn(h.exchangeTrackingCode))
	mux.Handle("POST /admin/api/account/tracking/{service}/key/reveal", h.signedIn(h.revealTrackingKey))
	mux.Handle("GET /admin/api/account/server-import", h.signedIn(h.ownImport))
	mux.Handle("POST /admin/api/account/server-import", h.signedIn(h.startOwnImport))
	mux.Handle("POST /admin/api/account/server-import/plex/sign-in", h.signedIn(h.plexSignIn(true, h.startPlexSignIn)))
	mux.Handle("POST /admin/api/account/server-import/plex/sign-in/poll", h.signedIn(h.plexSignIn(true, h.pollPlexSignIn)))
	mux.Handle("POST /admin/api/account/server-import/plex/profile", h.signedIn(h.plexSignIn(true, h.choosePlexProfile)))
	mux.Handle("DELETE /admin/api/account/server-import/plex/sign-in", h.signedIn(h.plexSignIn(true, h.dropPlexSignIn)))
	mux.Handle("GET /admin/api/account/app-import", h.signedIn(h.ownAppImport))
	mux.Handle("POST /admin/api/account/app-import", h.signedIn(h.startAppImport(h.ownAppImportTarget)))
	mux.Handle("POST /admin/api/account/app-import/nuvio", h.signedIn(h.readNuvio(h.ownAppImportTarget)))
	mux.Handle("POST /admin/api/account/app-import/stremio/link", h.signedIn(h.startStremioLink(h.ownAppImportTarget)))
	mux.Handle("POST /admin/api/account/app-import/stremio/link/poll", h.signedIn(h.pollStremioLink(h.ownAppImportTarget)))
	mux.Handle("POST /admin/api/account/app-import/stremio/password", h.signedIn(h.readStremioPassword(h.ownAppImportTarget)))
	mux.Handle("POST /admin/api/account/app-import/stremio/key", h.signedIn(h.readStremioKey(h.ownAppImportTarget)))
	mux.Handle("POST /admin/api/account/app-import/stremio/unlock", h.signedIn(h.unlockStremio(h.ownAppImportTarget)))
	mux.Handle("POST /admin/api/account/app-connections/{app}/import", h.signedIn(h.importAppConnection(h.ownAppImportTarget)))
	mux.Handle("DELETE /admin/api/account/app-connections/{app}", h.signedIn(h.disconnectApp(h.ownAppConnectionTarget)))
	mux.Handle("GET /admin/api/account/import-titles", h.signedIn(h.importTitleSources(h.ownImportTitlesTarget)))
	mux.Handle("GET /admin/api/account/import-titles/{source}", h.signedIn(h.importTitles(h.ownImportTitlesTarget)))
	mux.Handle("PUT /admin/api/account/import-titles/{source}/links", h.signedIn(h.linkImportTitle(h.ownImportTitlesTarget)))
	mux.Handle("DELETE /admin/api/account/import-titles/{source}/links", h.signedIn(h.unlinkImportTitle(h.ownImportTitlesTarget)))
	own := notificationRoutes{h: h, owner: ownTargets}
	mux.Handle("GET /admin/api/account/notifications", h.signedIn(own.list))
	mux.Handle("POST /admin/api/account/notifications/targets", h.signedIn(own.create))
	mux.Handle("PATCH /admin/api/account/notifications/targets/{id}", h.signedIn(own.update))
	mux.Handle("DELETE /admin/api/account/notifications/targets/{id}", h.signedIn(own.remove))
	mux.Handle("POST /admin/api/account/notifications/targets/{id}/test", h.signedIn(own.test))
	mux.Handle("GET /admin/api/account/notifications/targets/{id}/deliveries", h.signedIn(own.deliveries))
	mux.Handle("GET /admin/api/account/reminders", h.signedIn(h.ownReminders))
	mux.Handle("DELETE /admin/api/account/reminders/{id}", h.signedIn(h.deleteOwnReminder))
	mux.Handle("GET /admin/api/account/reminders/settings", h.signedIn(h.ownReminderSettings))
	mux.Handle("PUT /admin/api/account/reminders/settings", h.signedIn(h.updateOwnReminderSettings))
	mux.Handle("GET /admin/api/account/metadata-language", h.signedIn(h.ownMetadataLanguage))
	mux.Handle("PUT /admin/api/account/metadata-language", h.signedIn(h.setOwnMetadataLanguage))
	mux.Handle("GET /admin/api/metadata-languages", h.signedIn(h.metadataLanguages))
	mux.Handle("GET /admin/api/account/web-theme", h.signedIn(h.ownWebTheme))
	mux.Handle("PUT /admin/api/account/web-theme", h.signedIn(h.setOwnWebTheme))
	mux.Handle("GET /admin/api/web-themes", h.signedIn(h.webThemes))
	mux.Handle("GET /admin/api/account/moonfin", h.signedIn(h.ownMoonfin))
	mux.Handle("PUT /admin/api/account/moonfin", h.signedIn(h.setOwnMoonfin))
	mux.Handle("DELETE /admin/api/account/moonfin/settings", h.signedIn(h.deleteOwnMoonfinSettings))
	mux.Handle("GET /admin/api/account/moonfin/pin", h.signedIn(h.ownMoonfinPin))
	mux.Handle("PUT /admin/api/account/moonfin/pin", h.signedIn(h.setOwnMoonfinPin))
	mux.Handle("DELETE /admin/api/account/moonfin/pin", h.signedIn(h.removeOwnMoonfinPin))
	mux.Handle("GET /admin/api/users/{id}/moonfin", h.administrator(h.userMoonfin))
	mux.Handle("DELETE /admin/api/users/{id}/moonfin", h.administrator(h.deleteUserMoonfin))
	mux.Handle("GET /admin/api/users/{id}/moonfin/pin", h.administrator(h.userMoonfinPin))
	mux.Handle("PUT /admin/api/users/{id}/moonfin/pin", h.administrator(h.setUserMoonfinPin))
	mux.Handle("DELETE /admin/api/users/{id}/moonfin/pin", h.administrator(h.removeUserMoonfinPin))
	mux.Handle("GET /admin/api/moonfin/defaults", h.administrator(h.moonfinDefaults))
	mux.Handle("PUT /admin/api/moonfin/defaults/{profile}", h.administrator(h.setMoonfinDefaults))
	mux.Handle("POST /admin/api/moonfin/defaults/{profile}/copy", h.administrator(h.copyMoonfinDefaults))
	mux.Handle("POST /admin/api/moonfin/apply", h.administrator(h.applyMoonfinDefaults))
	h.moonfinMessageRoutes(mux)
	mux.Handle("GET /admin/api/account/audio-region", h.signedIn(h.ownAudioRegion))
	mux.Handle("PUT /admin/api/account/audio-region", h.signedIn(h.setOwnAudioRegion))
	mux.Handle("GET /admin/api/account/sound", h.signedIn(h.ownSound))
	mux.Handle("PUT /admin/api/account/sound", h.signedIn(h.setOwnSound))
	mux.Handle("PUT /admin/api/account/interface-size", h.signedIn(h.setOwnInterfaceSize))
	ownPlays := statisticsRoutes{h: h, scope: ownPlaybacks}
	mux.Handle("GET /admin/api/account/statistics", h.signedIn(ownPlays.statistics))
	mux.Handle("GET /admin/api/account/history", h.signedIn(ownPlays.history))
	mux.Handle("GET /admin/api/account/history/export", h.signedIn(ownPlays.export))
	mux.Handle("GET /admin/api/account/resume", h.signedIn(h.ownResume))
	mux.Handle("DELETE /admin/api/account/resume/{id}", h.signedIn(h.removeOwnResume))
	mux.Handle("GET /admin/api/account/next-up", h.signedIn(h.ownNextUp))
	mux.Handle("DELETE /admin/api/account/next-up/{id}", h.signedIn(h.removeOwnNextUp))
	mux.Handle("DELETE /admin/api/account/next-up/removed/{id}", h.signedIn(h.putBackOwnNextUp))
	mux.Handle("PUT /admin/api/account/next-up/settings", h.signedIn(h.setOwnNextUpWithResume))
	mux.Handle("GET /admin/api/account/on-now", h.signedIn(h.ownOnNow))
	mux.Handle("PUT /admin/api/account/on-now", h.signedIn(h.setOwnOnNow))
	mux.Handle("GET /admin/api/account/hidden", h.signedIn(h.ownHidden))
	mux.Handle("GET /admin/api/account/home-rows", h.signedIn(h.ownHomeRows))
	mux.Handle("PUT /admin/api/account/home-rows/{id}", h.signedIn(h.setOwnHomeRow))
	mux.Handle("GET /admin/api/account/taste", h.signedIn(h.ownTaste))
	mux.Handle("PUT /admin/api/account/taste", h.signedIn(h.setOwnTaste))
	mux.Handle("DELETE /admin/api/account/hidden/{id}", h.signedIn(h.showOwnHidden))
	mux.Handle("POST /admin/api/account/preferences/reset", h.signedIn(h.resetOwnPreferences))
	mux.Handle("GET /admin/api/account/track-choices", h.signedIn(h.ownTrackChoices))
	mux.Handle("DELETE /admin/api/account/track-choices", h.signedIn(h.forgetOwnTrackChoices))
	mux.Handle("GET /admin/api/account/share-links", h.signedIn(h.ownShareLinks))
	mux.Handle("POST /admin/api/account/share-links", h.signedIn(h.createShareLink))
	mux.Handle("POST /admin/api/account/share-links/{id}/revoke", h.signedIn(h.revokeOwnShareLink))
	mux.Handle("GET /admin/api/account/share-titles", h.signedIn(h.shareTitles))
	mux.Handle("GET /admin/api/account/share-titles/{id}", h.signedIn(h.shareTitle))
	mux.Handle("GET /admin/api/account/share-titles/{id}/episodes", h.signedIn(h.shareEpisodes))
	mux.Handle("GET /admin/api/quick-connect/{code}", h.signedIn(h.quickConnectRequest))
	mux.Handle("POST /admin/api/quick-connect", h.signedIn(h.quickConnectApprove))
	if options.Versions != nil && options.Titles != nil {
		mux.Handle("GET /admin/api/titles", h.administrator(h.versionTitles))
		mux.Handle("GET /admin/api/titles/{id}", h.administrator(h.versionTitle))
		mux.Handle("GET /admin/api/titles/{id}/episodes", h.administrator(h.versionEpisodes))
		mux.Handle("GET /admin/api/titles/{id}/versions", h.administrator(h.titleVersions))
		mux.Handle("POST /admin/api/titles/{id}/versions/search", h.administrator(h.askVersionsAgain))
		mux.Handle("PUT /admin/api/titles/{id}/versions/pin", h.administrator(h.pinVersion))
		mux.Handle("DELETE /admin/api/titles/{id}/versions/pin", h.administrator(h.unpinVersion))
		mux.Handle("POST /admin/api/titles/{id}/versions/blocks", h.administrator(h.blockVersion))
		mux.Handle("POST /admin/api/titles/{id}/versions/{versionId}/analyze", h.administrator(h.analyzeVersion))
		mux.Handle("POST /admin/api/titles/{id}/versions/{versionId}/thumbnails", h.administrator(h.makeThumbnailsAgain))
		mux.Handle("GET /admin/api/titles/{id}/entries", h.administrator(h.titleEntries))
		mux.Handle("PUT /admin/api/titles/{id}/entries/apart", h.administrator(h.keepApart))
		mux.Handle("GET /admin/api/version-blocks", h.administrator(h.versionBlocks))
		mux.Handle("DELETE /admin/api/version-blocks/{id}", h.administrator(h.unblockVersion))
	}

	mux.Handle("GET /admin/api/users", h.administrator(h.users))
	mux.Handle("POST /admin/api/users", h.administrator(h.createUser))
	mux.Handle("PATCH /admin/api/users/{id}", h.administrator(h.updateUser))
	mux.Handle("DELETE /admin/api/users/{id}", h.administrator(h.deleteUser))
	mux.Handle("GET /admin/api/users/{id}/devices", h.administrator(h.userDevices))
	mux.Handle("DELETE /admin/api/users/{id}/devices/{deviceId}", h.administrator(h.revokeUserDevice))
	mux.Handle("GET /admin/api/users/{id}/app-import", h.administrator(h.userAppImport))
	mux.Handle("POST /admin/api/users/{id}/app-import", h.administrator(h.startAppImport(h.userAppImportTarget)))
	mux.Handle("GET /admin/api/users/{id}/server-import", h.administrator(h.userLetterboxdImport))
	mux.Handle("POST /admin/api/users/{id}/server-import", h.administrator(h.startUserLetterboxdImport))
	mux.Handle("POST /admin/api/users/{id}/app-import/nuvio", h.administrator(h.readNuvio(h.userAppImportTarget)))
	mux.Handle("POST /admin/api/users/{id}/app-import/stremio/link", h.administrator(h.startStremioLink(h.userAppImportTarget)))
	mux.Handle("POST /admin/api/users/{id}/app-import/stremio/link/poll", h.administrator(h.pollStremioLink(h.userAppImportTarget)))
	mux.Handle("POST /admin/api/users/{id}/app-import/stremio/password", h.administrator(h.readStremioPassword(h.userAppImportTarget)))
	mux.Handle("POST /admin/api/users/{id}/app-import/stremio/key", h.administrator(h.readStremioKey(h.userAppImportTarget)))
	mux.Handle("POST /admin/api/users/{id}/app-import/stremio/unlock", h.administrator(h.unlockStremio(h.userAppImportTarget)))
	mux.Handle("POST /admin/api/users/{id}/app-connections/{app}/import", h.administrator(h.importAppConnection(h.userAppImportTarget)))
	mux.Handle("DELETE /admin/api/users/{id}/app-connections/{app}", h.administrator(h.disconnectApp(h.userAppImportTarget)))
	mux.Handle("GET /admin/api/users/{id}/import-titles", h.administrator(h.importTitleSources(h.userImportTitlesTarget)))
	mux.Handle("GET /admin/api/users/{id}/import-titles/{source}", h.administrator(h.importTitles(h.userImportTitlesTarget)))
	mux.Handle("PUT /admin/api/users/{id}/import-titles/{source}/links", h.administrator(h.linkImportTitle(h.userImportTitlesTarget)))
	mux.Handle("DELETE /admin/api/users/{id}/import-titles/{source}/links", h.administrator(h.unlinkImportTitle(h.userImportTitlesTarget)))
	mux.Handle("GET /admin/api/invites", h.administrator(h.invites))
	mux.Handle("POST /admin/api/invites", h.administrator(h.createInvite))
	mux.Handle("POST /admin/api/invites/{id}/revoke", h.administrator(h.revokeInvite))
	mux.Handle("GET /admin/api/live-tv/channel-choices", h.administrator(h.channelChoices))
	mux.Handle("GET /admin/api/groups", h.administrator(h.groups))
	mux.Handle("POST /admin/api/groups", h.administrator(h.createGroup))
	mux.Handle("GET /admin/api/groups/{id}", h.administrator(h.group))
	mux.Handle("PATCH /admin/api/groups/{id}", h.administrator(h.updateGroup))
	mux.Handle("DELETE /admin/api/groups/{id}", h.administrator(h.deleteGroup))
	mux.Handle("GET /admin/api/groups/{id}/members", h.administrator(h.groupMembers))
	mux.Handle("POST /admin/api/groups/{id}/members", h.administrator(h.addGroupMembers))
	mux.Handle("PUT /admin/api/groups/{id}/sources/{source}", h.administrator(h.groupSource(true)))
	mux.Handle("DELETE /admin/api/groups/{id}/sources/{source}", h.administrator(h.groupSource(false)))
	mux.Handle("GET /admin/api/users/{id}/defaults", h.administrator(h.userDefaults))
	mux.Handle("POST /admin/api/users/{id}/reset", h.administrator(h.resetUser))
	mux.Handle("GET /admin/api/groups/{id}/defaults", h.administrator(h.groupDefaults))
	mux.Handle("POST /admin/api/groups/{id}/reset", h.administrator(h.resetGroup))
	mux.Handle("GET /admin/api/users/{id}/share-links", h.administrator(h.userShareLinks))
	mux.Handle("POST /admin/api/share-links/{id}/revoke", h.administrator(h.revokeAnyShareLink))
	mux.Handle("GET /admin/api/parental-ratings", h.administrator(h.parentalRatings))
	mux.Handle("GET /admin/api/settings", h.administrator(h.settings))
	h.dlnaRoutes(mux)
	mux.Handle("PUT /admin/api/settings", h.administrator(h.updateSettings))
	mux.Handle("GET /admin/api/settings/apps", h.administrator(h.settingsApps))
	mux.Handle("GET /admin/api/settings/poster-previews", h.administrator(h.posterPreviews))
	mux.Handle("POST /admin/api/settings/secrets/{name}/reveal", h.administrator(h.revealServerSecret))
	mux.Handle("POST /admin/api/settings/metrics-token", h.administrator(h.newMetricsToken))
	mux.Handle("GET /admin/api/settings/theme-copy", h.administrator(h.themeCopy))
	mux.Handle("POST /admin/api/settings/theme-copy", h.administrator(h.keepThemeCopy))
	mux.Handle("DELETE /admin/api/settings/theme-copy", h.administrator(h.removeThemeCopy))
	mux.Handle("POST /admin/api/users/{id}/unblock", h.administrator(h.unblockUser))
	mux.Handle("POST /admin/api/users/{id}/two-step/off", h.administrator(h.turnOffUserTwoStep))
	mux.Handle("POST /admin/api/users/downloads/off", h.administrator(h.turnOffDownloads))
	mux.Handle("GET /admin/api/jellyfin-import", h.administrator(h.jellyfinImport))
	mux.Handle("POST /admin/api/jellyfin-import", h.administrator(h.startJellyfinImport))
	mux.Handle("POST /admin/api/jellyfin-import/users", h.administrator(h.jellyfinImportUsers))
	mux.Handle("POST /admin/api/jellyfin-import/stop", h.administrator(h.stopJellyfinImport))
	mux.Handle("POST /admin/api/jellyfin-import/plex/sign-in", h.administrator(h.plexSignIn(false, h.startPlexSignIn)))
	mux.Handle("POST /admin/api/jellyfin-import/plex/sign-in/poll", h.administrator(h.plexSignIn(false, h.pollPlexSignIn)))
	mux.Handle("DELETE /admin/api/jellyfin-import/plex/sign-in", h.administrator(h.plexSignIn(false, h.dropPlexSignIn)))
	mux.Handle("POST /admin/api/jellyfin-import/plex/owner", h.administrator(h.plexSignIn(false, h.plexOwnerAccess)))
	mux.Handle("GET /admin/api/user-content-choices", h.administrator(h.userContentChoices))
	mux.Handle("GET /admin/api/api-keys", h.administrator(h.apiKeys))
	mux.Handle("POST /admin/api/api-keys", h.administrator(h.createAPIKey))
	mux.Handle("DELETE /admin/api/api-keys/{id}", h.administrator(h.revokeAPIKey))
	mux.Handle("GET /admin/api/activity", h.administrator(h.recentActivity))
	// A member reads their own playbacks only (see liveSessions).
	mux.Handle("GET /admin/api/sessions", h.signedIn(h.liveSessions))
	mux.Handle("POST /admin/api/sessions/{id}/stop", h.administrator(h.stopSession))
	mux.Handle("POST /admin/api/sessions/{id}/message", h.administrator(h.messageSession))
	mux.Handle("GET /admin/api/bandwidth", h.administrator(h.bandwidth))
	mux.Handle("GET /admin/api/bandwidth/history", h.administrator(h.bandwidthHistory))
	mux.Handle("GET /admin/api/tasks", h.administrator(h.scheduledTasks))
	mux.Handle("POST /admin/api/tasks/{id}/run", h.administrator(h.runTask))
	mux.Handle("POST /admin/api/tasks/{id}/stop", h.administrator(h.stopTask))
	mux.Handle("PUT /admin/api/tasks/{id}/triggers", h.administrator(h.setTaskTriggers))
	mux.Handle("DELETE /admin/api/tasks/{id}/triggers", h.administrator(h.resetTaskTriggers))
	mux.Handle("GET /admin/api/timers", h.administrator(h.timers))
	if h.VirtualChannels != nil {
		mux.Handle("GET /admin/api/live-tv/channels", h.administrator(h.virtualChannels))
		mux.Handle("POST /admin/api/live-tv/channels", h.administrator(h.createVirtualChannel))
		mux.Handle("GET /admin/api/live-tv/channels/choices", h.administrator(h.virtualChannelChoices))
		mux.Handle("GET /admin/api/live-tv/channels/titles", h.administrator(h.virtualChannelTitles))
		mux.Handle("GET /admin/api/live-tv/channels/{id}", h.administrator(h.virtualChannel))
		mux.Handle("PUT /admin/api/live-tv/channels/{id}", h.administrator(h.updateVirtualChannel))
		mux.Handle("DELETE /admin/api/live-tv/channels/{id}", h.administrator(h.deleteVirtualChannel))
	}
	mux.Handle("GET /admin/api/health", h.administrator(h.health))
	mux.Handle("GET /admin/api/health/problems", h.administrator(h.healthProblemsRoute))
	mux.Handle("GET /admin/api/server", h.administrator(h.serverActions))
	mux.Handle("POST /admin/api/server/restart", h.administrator(h.restartServer))
	mux.Handle("POST /admin/api/server/desktop-update", h.administrator(h.installDesktopUpdate))
	mux.Handle("POST /admin/api/server/update-tool", h.administrator(h.askUpdateTool))
	mux.Handle("POST /admin/api/server/signing-secret", h.administrator(h.replaceSigningSecret))
	mux.Handle("POST /admin/api/health/addons/{id}/check", h.administrator(h.checkAddon))
	mux.Handle("POST /admin/api/health/addons/check-all", h.administrator(h.startCheckAll))
	mux.Handle("GET /admin/api/health/addons/check-all", h.administrator(h.checkAllState))
	mux.Handle("GET /admin/api/health/goroutines", h.administrator(h.downloadGoroutines))
	mux.Handle("POST /admin/api/health/images/clear", h.administrator(h.clearImageCache))
	mux.Handle("POST /admin/api/health/languages/{language}/download", h.administrator(h.downloadLanguage))
	mux.Handle("GET /admin/api/sources", h.administrator(h.sources))
	mux.Handle("GET /admin/api/logs", h.administrator(h.logLines))
	mux.Handle("GET /admin/api/logs/download", h.administrator(h.downloadLog))
	mux.Handle("GET /admin/api/backup", h.administrator(h.backup))
	// Without a backup service, as in some tests, the backup routes are not found.
	backups := func(handler http.HandlerFunc) http.Handler {
		return h.administrator(func(w http.ResponseWriter, r *http.Request) {
			if h.Backups == nil {
				writeError(w, http.StatusNotFound, "not_found")
				return
			}
			handler(w, r)
		})
	}
	mux.Handle("GET /admin/api/backup/destinations", backups(h.backupDestinations))
	mux.Handle("POST /admin/api/backup/destinations", backups(h.createBackupDestination))
	mux.Handle("PATCH /admin/api/backup/destinations/{id}", backups(h.updateBackupDestination))
	mux.Handle("DELETE /admin/api/backup/destinations/{id}", backups(h.deleteBackupDestination))
	mux.Handle("POST /admin/api/backup/destinations/{id}/test", backups(h.testBackupDestination))
	mux.Handle("GET /admin/api/backup/files", backups(h.backupFiles))
	mux.Handle("GET /admin/api/backup/files/{name}", backups(h.downloadBackup))
	mux.Handle("POST /admin/api/backup/files/{name}/check", backups(h.checkBackupPassphrase))
	mux.Handle("GET /admin/api/backup/files/{name}/decrypted", backups(h.downloadDecryptedBackup))
	mux.Handle("POST /admin/api/backup/restore/prepare", backups(h.prepareRestore))
	mux.Handle("POST /admin/api/backup/restore/upload", backups(h.uploadRestore))
	mux.Handle("POST /admin/api/backup/restore/unlock", backups(h.unlockRestore))
	mux.Handle("POST /admin/api/backup/restore/discard", backups(h.discardRestore))
	mux.Handle("POST /admin/api/backup/restore", backups(h.startRestore))
	// The setup page restores a backup instead of creating the first
	// administrator: gated by the setup code, until one exists.
	mux.HandleFunc("POST /admin/api/setup/restore/upload", h.setupRestoreUpload)
	mux.HandleFunc("POST /admin/api/setup/restore/unlock", h.setupRestoreUnlock)
	mux.HandleFunc("POST /admin/api/setup/restore/discard", h.setupRestoreDiscard)
	mux.HandleFunc("POST /admin/api/setup/restore", h.setupRestoreStart)
	mux.Handle("GET /admin/api/variables", h.administrator(h.variables))
	// Without a store, as in tests that leave it out, there are no rows.
	homeRows := func(next http.HandlerFunc) http.Handler {
		return h.administrator(func(w http.ResponseWriter, r *http.Request) {
			if h.HomeRows == nil {
				writeError(w, http.StatusNotFound, "not_found")
				return
			}
			next(w, r)
		})
	}
	mux.Handle("GET /admin/api/home-rows", homeRows(h.homeRows))
	mux.Handle("GET /admin/api/home-rows/choices", homeRows(h.homeRowChoices))
	mux.Handle("POST /admin/api/home-rows", homeRows(h.createHomeRow))
	mux.Handle("PUT /admin/api/home-rows/order", homeRows(h.orderHomeRows))
	mux.Handle("PATCH /admin/api/home-rows/{id}", homeRows(h.updateHomeRow))
	mux.Handle("DELETE /admin/api/home-rows/{id}", homeRows(h.deleteHomeRow))
	mux.Handle("GET /admin/api/home-rows/preview/{id}", homeRows(h.previewHomeRows))
	server := notificationRoutes{h: h, owner: serverTargets}
	mux.Handle("GET /admin/api/notifications", h.administrator(server.list))
	mux.Handle("POST /admin/api/notifications/targets", h.administrator(server.create))
	mux.Handle("PATCH /admin/api/notifications/targets/{id}", h.administrator(server.update))
	mux.Handle("DELETE /admin/api/notifications/targets/{id}", h.administrator(server.remove))
	mux.Handle("POST /admin/api/notifications/targets/{id}/test", h.administrator(server.test))
	mux.Handle("GET /admin/api/notifications/targets/{id}/deliveries", h.administrator(server.deliveries))
	mux.Handle("GET /admin/api/notifications/preview", h.administrator(h.summaryPreview))
	allPlays := statisticsRoutes{h: h, scope: func(*http.Request) *accounts.ID { return nil }}
	mux.Handle("GET /admin/api/statistics", h.administrator(allPlays.statistics))
	mux.Handle("GET /admin/api/history", h.administrator(allPlays.history))
	mux.Handle("GET /admin/api/history/export", h.administrator(allPlays.export))

	mux.Handle("GET /admin/api/scopes/{scope}/addons", h.signedIn(h.listAddons))
	mux.Handle("POST /admin/api/scopes/{scope}/addons", h.signedIn(h.installAddon))
	mux.Handle("PUT /admin/api/scopes/{scope}/addons/order", h.signedIn(h.reorderAddons))
	mux.Handle("PATCH /admin/api/scopes/{scope}/addons/{id}", h.signedIn(h.updateAddon))
	mux.Handle("POST /admin/api/scopes/{scope}/addons/{id}/refresh", h.signedIn(h.refreshAddon))
	mux.Handle("POST /admin/api/scopes/{scope}/addons/{id}/refresh-all", h.signedIn(h.refreshAddonAll))
	mux.Handle("DELETE /admin/api/scopes/{scope}/addons/{id}", h.signedIn(h.removeAddon))
	mux.Handle("GET /admin/api/scopes/{scope}/addons/{id}/removal", h.signedIn(h.addonRemoval))
	mux.Handle("PUT /admin/api/scopes/{scope}/addons/{id}/settings", h.signedIn(h.saveAddonSettings))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv", h.signedIn(h.addSource))
	mux.Handle("PATCH /admin/api/scopes/{scope}/iptv/{id}", h.signedIn(h.updateSource))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/{id}/scan", h.signedIn(h.scanTuner))
	mux.Handle("GET /admin/api/scopes/{scope}/iptv/{id}/descriptions", h.signedIn(h.titleDescriptions))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/{id}/descriptions", h.administrator(h.describeTitles))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/{id}/descriptions/stop", h.administrator(h.stopDescribingTitles))
	mux.Handle("GET /admin/api/tuners", h.administrator(h.findTuners))
	mux.Handle("POST /admin/api/scopes/{scope}/folders", h.signedIn(h.addFolder))
	mux.Handle("POST /admin/api/scopes/{scope}/folders/rclone-remotes", h.signedIn(h.rcloneRemotes))
	mux.Handle("PATCH /admin/api/scopes/{scope}/folders/{id}", h.signedIn(h.updateFolder))
	mux.Handle("POST /admin/api/scopes/{scope}/folders/{id}/scan", h.signedIn(h.startFolderScan))
	mux.Handle("GET /admin/api/scopes/{scope}/folders/{id}/unmatched", h.signedIn(h.folderUnmatched))
	mux.Handle("GET /admin/api/scopes/{scope}/folders/{id}/looser", h.signedIn(h.folderLooser))
	mux.Handle("GET /admin/api/scopes/{scope}/folders/{id}/unlisted", h.signedIn(h.folderUnlisted))
	mux.Handle("GET /admin/api/scopes/{scope}/folders/{id}/shows", h.signedIn(h.folderShows))
	mux.Handle("PUT /admin/api/scopes/{scope}/folders/{id}/shows/{show}/numbering", h.signedIn(h.setShowNumbering))
	mux.Handle("GET /admin/api/scopes/{scope}/folders/{id}/shows/{show}/groups", h.signedIn(h.showNumberingGroups))
	mux.Handle("GET /admin/api/scopes/{scope}/folders/{id}/titles", h.signedIn(h.searchFolderTitles))
	mux.Handle("PUT /admin/api/scopes/{scope}/folders/{id}/links", h.signedIn(h.linkFolderFile))
	mux.Handle("DELETE /admin/api/scopes/{scope}/folders/{id}/links", h.signedIn(h.unlinkFolderFile))
	mux.Handle("PUT /admin/api/scopes/{scope}/folders/{id}/episodes", h.signedIn(h.setFolderEpisodes))
	mux.Handle("GET /admin/api/scopes/{scope}/libraries", h.signedIn(h.listLibraries))
	mux.Handle("PUT /admin/api/scopes/{scope}/libraries", h.signedIn(h.saveLibraries))
	mux.Handle("PUT /admin/api/scopes/{scope}/libraries/image", h.signedIn(h.saveLibraryImage))
	mux.Handle("POST /admin/api/scopes/shared/libraries/refresh", h.administrator(h.refreshLibrary))
	mux.Handle("POST /admin/api/scopes/shared/libraries/refresh/stop", h.administrator(h.stopLibraryRefresh))
	mux.Handle("GET /admin/api/scopes/shared/libraries/user-orders", h.administrator(h.libraryOrders))
	mux.Handle("DELETE /admin/api/scopes/shared/libraries/user-orders", h.administrator(h.clearLibraryOrders))
	mux.Handle("GET /admin/api/episode-orders", h.administrator(h.episodeOrders))
	mux.Handle("GET /admin/api/episode-orders/series", h.administrator(h.searchOrderedSeries))
	mux.Handle("GET /admin/api/collections", h.administrator(h.listCollections))
	mux.Handle("POST /admin/api/collections", h.administrator(h.createCollection))
	mux.Handle("GET /admin/api/collections/{id}", h.administrator(h.collectionOf))
	mux.Handle("PATCH /admin/api/collections/{id}", h.administrator(h.changeCollection))
	mux.Handle("DELETE /admin/api/collections/{id}", h.administrator(h.deleteCollection))
	mux.Handle("GET /admin/api/collections/{id}/choices", h.administrator(h.collectionChoices))
	mux.Handle("POST /admin/api/collections/{id}/entries", h.administrator(h.addCollectionEntries))
	mux.Handle("DELETE /admin/api/collections/{id}/entries", h.administrator(h.removeCollectionEntries))
	mux.Handle("PUT /admin/api/collections/{id}/entries/order", h.administrator(h.orderCollectionEntries))
	mux.Handle("GET /admin/api/titles/{id}/episode-order", h.administrator(h.episodeOrder))
	mux.Handle("PUT /admin/api/titles/{id}/episode-order", h.administrator(h.setEpisodeOrder))
	mux.Handle("GET /admin/api/scopes/{scope}/smart-lists", h.signedIn(h.smartLists))
	mux.Handle("POST /admin/api/scopes/{scope}/smart-lists", h.signedIn(h.createSmartList))
	mux.Handle("GET /admin/api/scopes/{scope}/smart-lists/catalogs", h.signedIn(h.smartCatalogs))
	mux.Handle("POST /admin/api/scopes/{scope}/smart-lists/preview", h.signedIn(h.previewSmartList))
	mux.Handle("GET /admin/api/scopes/{scope}/smart-lists/{id}", h.signedIn(h.smartListOf))
	mux.Handle("PUT /admin/api/scopes/{scope}/smart-lists/{id}", h.signedIn(h.updateSmartList))
	mux.Handle("DELETE /admin/api/scopes/{scope}/smart-lists/{id}", h.signedIn(h.deleteSmartList))
	mux.Handle("GET /admin/api/account/addon-preferences", h.signedIn(h.addonPreferences))
	mux.Handle("PUT /admin/api/account/addon-preferences", h.signedIn(h.saveAddonPreferences))
	mux.Handle("PUT /admin/api/scopes/{scope}/guides", h.signedIn(h.saveGuide))
	mux.Handle("POST /admin/api/scopes/{scope}/guides/refresh", h.signedIn(h.refreshGuide))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/preview", h.signedIn(h.previewAccount))
	mux.Handle("GET /admin/api/scopes/{scope}/iptv/{id}/preview", h.signedIn(h.previewSource))
	mux.Handle("GET /admin/api/scopes/{scope}/iptv/{id}/categories", h.signedIn(h.listCategories))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/{id}/categories", h.signedIn(h.createCategory))
	mux.Handle("PUT /admin/api/scopes/{scope}/iptv/{id}/categories/order", h.signedIn(h.orderCategories))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/{id}/categories/bulk", h.signedIn(h.bulkCategories))
	mux.Handle("PATCH /admin/api/scopes/{scope}/iptv/{id}/categories/{cid}", h.signedIn(h.updateCategory))
	mux.Handle("DELETE /admin/api/scopes/{scope}/iptv/{id}/categories/{cid}", h.signedIn(h.deleteCategory))
	mux.Handle("GET /admin/api/scopes/{scope}/iptv/{id}/channels", h.signedIn(h.listChannels))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/{id}/channels/bulk", h.signedIn(h.bulkChannels))
	mux.Handle("GET /admin/api/scopes/{scope}/iptv/{id}/channels/{chid}", h.signedIn(h.getChannel))
	mux.Handle("PATCH /admin/api/scopes/{scope}/iptv/{id}/channels/{chid}", h.signedIn(h.updateChannel))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/{id}/channels/{chid}/move", h.signedIn(h.moveChannel))
	mux.Handle("PUT /admin/api/scopes/{scope}/iptv/{id}/channels/{chid}/streams", h.signedIn(h.setStreams))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/{id}/channels/{chid}/streams/retry", h.signedIn(h.retryStreams))
	mux.Handle("POST /admin/api/scopes/{scope}/iptv/{id}/channels/{chid}/streams", h.signedIn(h.addStream))
	mux.Handle("DELETE /admin/api/scopes/{scope}/iptv/{id}/channels/{chid}/streams/{sid}", h.signedIn(h.deleteStream))
	mux.Handle("GET /admin/api/scopes/{scope}/catalog-guides", h.signedIn(h.catalogGuides))
	mux.Handle("PUT /admin/api/scopes/{scope}/catalog-guides", h.signedIn(h.saveCatalogGuides))
	mux.Handle("POST /admin/api/scopes/{scope}/catalog-guides/refresh", h.signedIn(h.refreshCatalogGuides))
	mux.Handle("POST /admin/api/scopes/{scope}/catalog-guides/automap", h.signedIn(h.automapCatalog))
	mux.Handle("GET /admin/api/scopes/{scope}/catalog-guides/channels", h.signedIn(h.guideChannels))
	mux.Handle("GET /admin/api/scopes/{scope}/catalog-guides/mappings", h.signedIn(h.catalogMappings))
	mux.Handle("PUT /admin/api/scopes/{scope}/catalog-guides/mappings", h.signedIn(h.setMapping))
	mux.Handle("DELETE /admin/api/scopes/{scope}/catalog-guides/mappings", h.signedIn(h.clearMapping))

	mux.HandleFunc("/admin/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found")
	})
	return sameOrigin(h.forgetSecretsOnWrites(mux))
}

// NewSetupCode returns a random code formatted XXXX-XXXX, without letters
// and digits that are easy to confuse.
func NewSetupCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := make([]byte, 0, 9)
	for i := range 8 {
		if i == 4 {
			code = append(code, '-')
		}
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		code = append(code, alphabet[n.Int64()])
	}
	return string(code)
}

func normalizeSetupCode(code string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
}

// sameOrigin refuses state-changing requests sent by another site. The
// session cookie is SameSite=Strict as well; this also covers browsers
// that would send it.
func sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if origin := r.Header.Get("Origin"); origin != "" {
				parsed, err := url.Parse(origin)
				if err != nil || !strings.EqualFold(parsed.Host, r.Host) {
					writeError(w, http.StatusForbidden, "cross_origin")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func decode(w http.ResponseWriter, r *http.Request, into any) bool {
	return decodeUpTo(w, r, into, maxBody)
}

func decodeUpTo(w http.ResponseWriter, r *http.Request, into any, limit int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(into); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return false
	}
	return true
}

// internalError answers a request that failed, and logs it with its
// route, never its path: an invite's and a configure link's hold them.
func (h *handler) internalError(w http.ResponseWriter, r *http.Request, err error) {
	// The admin app leaving a page cancels the requests it polls with:
	// nothing failed, and nobody reads the answer.
	if r.Context().Err() != nil {
		h.Logger.Debug("The admin app abandoned a request", "method", r.Method, "path", logs.Route(r))
		return
	}
	h.Logger.Error("Admin API request failed", "method", r.Method, "path", logs.Route(r), "error", err)
	writeError(w, http.StatusInternalServerError, "internal")
}

// accountError answers the client-facing account errors and reports
// whether err was one of them.
func accountError(w http.ResponseWriter, err error) bool {
	for _, known := range []struct {
		err    error
		status int
		code   string
	}{
		{accounts.ErrInvalidName, http.StatusBadRequest, "invalid_name"},
		{accounts.ErrInvalidGroupName, http.StatusBadRequest, "invalid_name"},
		{accounts.ErrGroupNameTaken, http.StatusConflict, "name_taken"},
		{accounts.ErrInvalidGroup, http.StatusBadRequest, "invalid_group"},
		{accounts.ErrInvalidGroupCopy, http.StatusBadRequest, "invalid_copy_from"},
		{accounts.ErrAdministratorGroup, http.StatusConflict, "admin_cannot_join_group"},
		{accounts.ErrFollowsGroup, http.StatusConflict, "follows_group"},
		{accounts.ErrInvalidOwnSections, http.StatusBadRequest, "invalid_own_sections"},
		{accounts.ErrInvalidPassword, http.StatusBadRequest, "invalid_password"},
		{accounts.ErrInvalidServerName, http.StatusBadRequest, "invalid_server_name"},
		{accounts.ErrInvalidLanguage, http.StatusBadRequest, "invalid_language"},
		{accounts.ErrInvalidRatingCountry, http.StatusBadRequest, "invalid_rating_country"},
		{accounts.ErrInvalidCatalogLimit, http.StatusBadRequest, "invalid_catalog_limit"},
		{accounts.ErrInvalidChannelLimit, http.StatusBadRequest, "invalid_channel_limit"},
		{accounts.ErrInvalidPlayedPercent, http.StatusBadRequest, "invalid_played_percent"},
		{accounts.ErrInvalidResumePercent, http.StatusBadRequest, "invalid_resume_percent"},
		{accounts.ErrResumeNotBelowPlayed, http.StatusBadRequest, "resume_not_below_played"},
		{accounts.ErrInvalidVersionListMinutes, http.StatusBadRequest, "invalid_version_list_minutes"},
		{accounts.ErrInvalidCatalogRefreshMinutes, http.StatusBadRequest, "invalid_catalog_refresh_minutes"},
		{accounts.ErrInvalidPublicMetaDBKey, http.StatusBadRequest, "invalid_publicmetadb_key"},
		{accounts.ErrInvalidTheIntroDBKey, http.StatusBadRequest, "invalid_theintrodb_key"},
		{accounts.ErrInvalidMDBListRatingsKey, http.StatusBadRequest, "invalid_mdblist_ratings_key"},
		{accounts.ErrInvalidTMDBKey, http.StatusBadRequest, "invalid_tmdb_key"},
		{accounts.ErrInvalidCriticRatingShows, http.StatusBadRequest, "invalid_critic_rating_shows"},
		{accounts.ErrInvalidVersionNames, http.StatusBadRequest, "invalid_version_names"},
		{accounts.ErrInvalidSendToSource, http.StatusBadRequest, "invalid_send_to_source"},
		{accounts.ErrInvalidPosterBadgeSize, http.StatusBadRequest, "invalid_poster_badge_size"},
		{accounts.ErrInvalidPosterTemplate, http.StatusBadRequest, "invalid_poster_template"},
		{accounts.ErrInvalidMeasureLoudness, http.StatusBadRequest, "invalid_measure_loudness"},
		{accounts.ErrInvalidSegmentOrder, http.StatusBadRequest, "invalid_segment_order"},
		{accounts.ErrInvalidSegmentSourcesOff, http.StatusBadRequest, "invalid_segment_sources_off"},
		{accounts.ErrInvalidLoginAttempts, http.StatusBadRequest, "invalid_login_attempts"},
		{accounts.ErrInvalidInactiveDeviceDays, http.StatusBadRequest, "invalid_inactive_device_days"},
		{accounts.ErrInvalidKnownProxies, http.StatusBadRequest, "invalid_known_proxies"},
		{accounts.ErrInvalidHTTPSMode, http.StatusBadRequest, "invalid_https_mode"},
		{accounts.ErrInvalidHTTPSPort, http.StatusBadRequest, "invalid_https_port"},
		{accounts.ErrInvalidHTTPSCertificate, http.StatusBadRequest, "invalid_https_certificate"},
		{accounts.ErrInvalidHTTPSPrivateKey, http.StatusBadRequest, "invalid_https_private_key"},
		{accounts.ErrInvalidACMEHosts, http.StatusBadRequest, "invalid_acme_hosts"},
		{accounts.ErrInvalidACMEEmail, http.StatusBadRequest, "invalid_acme_email"},
		{accounts.ErrACMETermsRequired, http.StatusBadRequest, "acme_terms_required"},
		{accounts.ErrInvalidACMEChallenge, http.StatusBadRequest, "invalid_acme_challenge"},
		{accounts.ErrInvalidAnalysisTimeout, http.StatusBadRequest, "invalid_analysis_timeout"},
		{accounts.ErrInvalidVersionAttempts, http.StatusBadRequest, "invalid_version_attempts"},
		{accounts.ErrInvalidVersionOrder, http.StatusBadRequest, "invalid_version_order"},
		{accounts.ErrInvalidVersionCodecOrder, http.StatusBadRequest, "invalid_version_codec_order"},
		{accounts.ErrInvalidVersionSourceOrder, http.StatusBadRequest, "invalid_version_source_order"},
		{accounts.ErrInvalidHideVersionsLarger, http.StatusBadRequest, "invalid_hide_versions_larger"},
		{accounts.ErrInvalidHiddenVersionCodecs, http.StatusBadRequest, "invalid_hidden_version_codecs"},
		{accounts.ErrInvalidHiddenVersionWords, http.StatusBadRequest, "invalid_hidden_version_words"},
		{accounts.ErrInvalidHiddenReleases, http.StatusBadRequest, "invalid_hidden_releases"},
		{accounts.ErrInvalidVersionEditionOrder, http.StatusBadRequest, "invalid_version_edition_order"},
		{accounts.ErrInvalidVersionMBPerMinute, http.StatusBadRequest, "invalid_version_mb_per_minute"},
		{accounts.ErrInvalidVersionLabelRules, http.StatusBadRequest, "invalid_version_label_rules"},
		{accounts.ErrInvalidMaxConversions, http.StatusBadRequest, "invalid_max_conversions"},
		{accounts.ErrInvalidMaxConversionHeight, http.StatusBadRequest, "invalid_max_conversion_height"},
		{accounts.ErrInvalidSubtitleOCR, http.StatusBadRequest, "invalid_subtitle_ocr"},
		{accounts.ErrInvalidSubtitleOCRTracks, http.StatusBadRequest, "invalid_subtitle_ocr_tracks"},
		{accounts.ErrInvalidDefaultLanguage, http.StatusBadRequest, "invalid_default_language"},
		{accounts.ErrInvalidEncoderPreset, http.StatusBadRequest, "invalid_encoder_preset"},
		{accounts.ErrInvalidVideoQuality, http.StatusBadRequest, "invalid_video_quality"},
		{accounts.ErrInvalidHardwareAcceleration, http.StatusBadRequest, "invalid_hardware_acceleration"},
		{accounts.ErrInvalidHardwareDecodingCodecs, http.StatusBadRequest, "invalid_hardware_decoding_codecs"},
		{accounts.ErrInvalidAdaptiveQuality, http.StatusBadRequest, "invalid_adaptive_quality"},
		{accounts.ErrInvalidToneMappingAlgorithm, http.StatusBadRequest, "invalid_tone_mapping_algorithm"},
		{accounts.ErrInvalidToneMappingPeak, http.StatusBadRequest, "invalid_tone_mapping_peak"},
		{accounts.ErrInvalidToneMappingDesat, http.StatusBadRequest, "invalid_tone_mapping_desat"},
		{accounts.ErrInvalidToneMappingHeight, http.StatusBadRequest, "invalid_processor_tone_mapping_height"},
		{accounts.ErrInvalidDeinterlaceMethod, http.StatusBadRequest, "invalid_deinterlace_method"},
		{accounts.ErrInvalidDownmixAlgorithm, http.StatusBadRequest, "invalid_downmix_algorithm"},
		{accounts.ErrInvalidDownmixBoost, http.StatusBadRequest, "invalid_downmix_boost"},
		{accounts.ErrInvalidDynamicRange, http.StatusBadRequest, "invalid_dynamic_range_compression"},
		{accounts.ErrInvalidMaxAudioChannels, http.StatusBadRequest, "invalid_max_audio_channels"},
		{accounts.ErrInvalidAudioBitrate, http.StatusBadRequest, "invalid_audio_bitrate_per_channel"},
		{accounts.ErrInvalidEncodingThreads, http.StatusBadRequest, "invalid_encoding_threads"},
		{accounts.ErrInvalidAheadSeconds, http.StatusBadRequest, "invalid_ahead_seconds"},
		{accounts.ErrInvalidTrickplayInterval, http.StatusBadRequest, "invalid_trickplay_interval"},
		{accounts.ErrInvalidTrickplayWidth, http.StatusBadRequest, "invalid_trickplay_width"},
		{accounts.ErrInvalidThumbnailStorage, http.StatusBadRequest, "invalid_thumbnail_storage_gb"},
		{accounts.ErrInvalidRecordingPadding, http.StatusBadRequest, "invalid_recording_padding"},
		{accounts.ErrInvalidRecordingRetentionDays, http.StatusBadRequest, "invalid_recording_retention_days"},
		{accounts.ErrInvalidConvertRecordingsHours, http.StatusBadRequest, "invalid_convert_recordings_hours"},
		{accounts.ErrInvalidPlaybackHistoryDays, http.StatusBadRequest, "invalid_playback_history_days"},
		{accounts.ErrInvalidLiveTvRefreshHours, http.StatusBadRequest, "invalid_live_tv_refresh_hours"},
		{accounts.ErrInvalidLiveTvBufferMinutes, http.StatusBadRequest, "invalid_live_tv_buffer_minutes"},
		{accounts.ErrInvalidLiveTvBufferGigabytes, http.StatusBadRequest, "invalid_live_tv_buffer_gigabytes"},
		{accounts.ErrInvalidLocalScanHours, http.StatusBadRequest, "invalid_local_scan_hours"},
		{accounts.ErrInvalidWatchlistCheckHours, http.StatusBadRequest, "invalid_watchlist_check_hours"},
		{accounts.ErrInvalidWebTheme, http.StatusBadRequest, "invalid_web_theme"},
		{accounts.ErrWebThemeLocked, http.StatusForbidden, "web_theme_locked"},
		{accounts.ErrInvalidMoonfin, http.StatusBadRequest, "invalid_moonfin"},
		{accounts.ErrMoonfinLocked, http.StatusForbidden, "moonfin_locked"},
		{accounts.ErrInvalidCustomCss, http.StatusBadRequest, "invalid_custom_css"},
		{accounts.ErrInvalidCustomJs, http.StatusBadRequest, "invalid_custom_js"},
		{accounts.ErrInvalidLoginDisclaimer, http.StatusBadRequest, "invalid_login_disclaimer"},
		{accounts.ErrInvalidTraktApp, http.StatusBadRequest, "invalid_trakt_app"},
		{accounts.ErrInvalidSimklApp, http.StatusBadRequest, "invalid_simkl_app"},
		{accounts.ErrInvalidLastFMApp, http.StatusBadRequest, "invalid_lastfm_app"},
		{accounts.ErrInvalidAniListApp, http.StatusBadRequest, "invalid_anilist_app"},
		{accounts.ErrInvalidMyAnimeListApp, http.StatusBadRequest, "invalid_myanimelist_app"},
		{accounts.ErrInvalidBackupsKept, http.StatusBadRequest, "invalid_backups_kept"},
		{accounts.ErrInvalidPublicAddress, http.StatusBadRequest, "invalid_public_address"},
		{accounts.ErrInvalidLocalAddress, http.StatusBadRequest, "invalid_local_address"},
		{accounts.ErrInvalidDLNAName, http.StatusBadRequest, "invalid_dlna_name"},
		{accounts.ErrInvalidSMTPHost, http.StatusBadRequest, "invalid_smtp_host"},
		{accounts.ErrInvalidSMTPPort, http.StatusBadRequest, "invalid_smtp_port"},
		{accounts.ErrInvalidSMTPSecurity, http.StatusBadRequest, "invalid_smtp_security"},
		{accounts.ErrInvalidSMTPAccount, http.StatusBadRequest, "invalid_smtp_account"},
		{accounts.ErrInvalidSMTPSender, http.StatusBadRequest, "invalid_smtp_sender"},
		{accounts.ErrInvalidWeeklySummaryDay, http.StatusBadRequest, "invalid_weekly_summary_day"},
		{accounts.ErrInvalidWeeklySummaryHour, http.StatusBadRequest, "invalid_weekly_summary_hour"},
		{accounts.ErrInvalidImportEveryMinutes, http.StatusBadRequest, "invalid_import_every_minutes"},
		{accounts.ErrInvalidCollectionLibraryApps, http.StatusBadRequest, "invalid_collection_library_apps"},
		{accounts.ErrInvalidRemuxDBURL, http.StatusBadRequest, "invalid_remuxdb_url"},
		{accounts.ErrInvalidUpdateToolURL, http.StatusBadRequest, "invalid_update_tool_url"},
		{accounts.ErrInvalidUpdateToolToken, http.StatusBadRequest, "invalid_update_tool_token"},
		{accounts.ErrInvalidProvider, http.StatusBadRequest, "invalid_provider"},
		{accounts.ErrProviderLinkRefused, http.StatusConflict, "provider_link_refused"},
		{accounts.ErrInvalidProviderLinkEmail, http.StatusBadRequest, "invalid_provider_link_email"},
		{accounts.ErrProviderLinkEmailTaken, http.StatusConflict, "provider_link_email_taken"},
		{accounts.ErrInvalidCacheSize, http.StatusBadRequest, "invalid_cache_size"},
		{accounts.ErrInvalidSourceCache, http.StatusBadRequest, "invalid_source_cache"},
		{accounts.ErrInvalidPreload, http.StatusBadRequest, "invalid_preload"},
		{accounts.ErrInvalidTorrentRoute, http.StatusBadRequest, "invalid_torrent_route"},
		{accounts.ErrInvalidTorrentLimit, http.StatusBadRequest, "invalid_torrent_limit"},
		{accounts.ErrInvalidTorrentTrackers, http.StatusBadRequest, "invalid_torrent_trackers"},
		{accounts.ErrInvalidVAAPIDevice, http.StatusBadRequest, "invalid_vaapi_device"},
		{accounts.ErrInvalidRecordingsFolder, http.StatusBadRequest, "invalid_recordings_folder"},
		{accounts.ErrInvalidBackupFolder, http.StatusBadRequest, "invalid_backup_folder"},
		{accounts.ErrInvalidBackupPassphrase, http.StatusBadRequest, "invalid_backup_passphrase"},
		{accounts.ErrInvalidConversionFolder, http.StatusBadRequest, "invalid_conversion_folder"},
		{accounts.ErrInvalidReadingFolder, http.StatusBadRequest, "invalid_reading_folder"},
		{accounts.ErrInvalidCacheFolder, http.StatusBadRequest, "invalid_cache_folder"},
		{accounts.ErrInvalidParentalControl, http.StatusBadRequest, "invalid_parental_control"},
		{accounts.ErrInvalidMaxPlaybacks, http.StatusBadRequest, "invalid_max_playbacks"},
		{accounts.ErrInvalidMaxBitrate, http.StatusBadRequest, "invalid_max_bitrate"},
		{accounts.ErrInvalidSyncPlay, http.StatusBadRequest, "invalid_sync_play"},
		{accounts.ErrInvalidQualityGroup, http.StatusBadRequest, "invalid_quality_group"},
		{accounts.ErrInvalidBlockedGenres, http.StatusBadRequest, "invalid_blocked_genres"},
		{accounts.ErrInvalidChannelRule, http.StatusBadRequest, "invalid_live_tv_channels"},
		{accounts.ErrInvalidMetadataLanguage, http.StatusBadRequest, "invalid_language"},
		{accounts.ErrInvalidAudioRegion, http.StatusBadRequest, "invalid_audio_region"},
		{accounts.ErrInvalidInterfaceSize, http.StatusBadRequest, "invalid_interface_size"},
		{accounts.ErrInvalidAccessSchedule, http.StatusBadRequest, "invalid_access_schedules"},
		{accounts.ErrNameTaken, http.StatusConflict, "name_taken"},
		{accounts.ErrLastAdministrator, http.StatusConflict, "last_administrator"},
		{accounts.ErrAdministratorEnds, http.StatusConflict, "administrator_cannot_end"},
		{accounts.ErrSetupComplete, http.StatusConflict, "setup_complete"},
		{accounts.ErrNotFound, http.StatusNotFound, "not_found"},
		{accounts.ErrWrongPassword, http.StatusForbidden, "wrong_password"},
		{accounts.ErrInvalidCredentials, http.StatusUnauthorized, "invalid_credentials"},
		{accounts.ErrDisabled, http.StatusForbidden, "account_disabled"},
		{accounts.ErrTwoStepOn, http.StatusConflict, "two_step_on"},
		{accounts.ErrTwoStepOff, http.StatusConflict, "two_step_off"},
		{accounts.ErrTwoStepNotStarted, http.StatusConflict, "two_step_not_started"},
		{accounts.ErrInvalidCode, http.StatusBadRequest, "invalid_code"},
	} {
		if errors.Is(err, known.err) {
			writeError(w, known.status, known.code)
			return true
		}
	}
	return false
}

// reserve counts an attempt of the keys before it is checked (see
// throttle.Failures.Reserve), or answers 429 when one of them exhausted its
// failed attempts, and then returns nil.
func (h *handler) reserve(w http.ResponseWriter, keys ...string) *throttle.Attempt {
	attempt, wait := h.SignIns.Reserve(keys...)
	if attempt == nil {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, "too_many_attempts")
	}
	return attempt
}

func setupCodeMatches(expected, given string) bool {
	if expected == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(normalizeSetupCode(expected)), []byte(normalizeSetupCode(given))) == 1
}
