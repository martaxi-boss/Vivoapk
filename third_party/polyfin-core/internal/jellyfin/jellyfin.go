// Package jellyfin serves the Jellyfin 12.4 HTTP API to Jellyfin apps.
package jellyfin

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/activity"
	"github.com/moodiness/polyfin/internal/audiosegments"
	"github.com/moodiness/polyfin/internal/backup"
	"github.com/moodiness/polyfin/internal/bandwidth"
	"github.com/moodiness/polyfin/internal/boxset"
	"github.com/moodiness/polyfin/internal/cache"
	"github.com/moodiness/polyfin/internal/collections"
	"github.com/moodiness/polyfin/internal/commercials"
	"github.com/moodiness/polyfin/internal/homerows"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/logs"
	"github.com/moodiness/polyfin/internal/loudness"
	"github.com/moodiness/polyfin/internal/lyrics"
	"github.com/moodiness/polyfin/internal/mediasegments"
	"github.com/moodiness/polyfin/internal/moonfin"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/playlists"
	"github.com/moodiness/polyfin/internal/plays"
	"github.com/moodiness/polyfin/internal/preferences"
	"github.com/moodiness/polyfin/internal/quickconnect"
	"github.com/moodiness/polyfin/internal/recordings"
	"github.com/moodiness/polyfin/internal/reminders"
	"github.com/moodiness/polyfin/internal/remuxdb"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/tasks"
	"github.com/moodiness/polyfin/internal/taste"
	"github.com/moodiness/polyfin/internal/throttle"
	"github.com/moodiness/polyfin/internal/thumbnails"
	"github.com/moodiness/polyfin/internal/tmdb"
	"github.com/moodiness/polyfin/internal/trackers"
	"github.com/moodiness/polyfin/internal/updates"
	"github.com/moodiness/polyfin/internal/userdata"
	"github.com/moodiness/polyfin/internal/webtheme"
)

const (
	// Version is the Jellyfin server version Polyfin reproduces.
	Version = "12.4.0"
	// productName identifies a Jellyfin-compatible server to apps; it is a
	// protocol value, not a claim to be Jellyfin.
	productName = "Jellyfin Server"
)

// Options are the dependencies of the Jellyfin API.
type Options struct {
	ServerID     string
	Accounts     *accounts.Store
	// SubscriptionLogin optionally validates a commercial subscription and
	// returns its native account; original device registration and sign-in
	// throttling, policy checks and response remain unchanged.
	SubscriptionLogin func(context.Context, string, string, accounts.DeviceInfo, string) (accounts.User, error)
	// SubscriptionUser confines existing device tokens to the commercial issuer.
	// When set, API keys cannot authenticate on the customer listener.
	SubscriptionUser func(accounts.User) bool
	// ChannelsOnly disables optional guide, replay, playlists and DVR features
	// on the commercial customer surface; the original Polyfin APIs remain
	// available to other deployments and the native playback path is unchanged.
	ChannelsOnly bool
	QuickConnect *quickconnect.Store
	// SignIns throttles failed password sign-ins per client address.
	SignIns *throttle.Failures
	// CrossSiteSignIns throttles, per client address, the failed sign-ins
	// and reset PINs that a page of another site had the browser send,
	// apart from the sign-ins (see signInFailures).
	CrossSiteSignIns *throttle.Failures
	// ShareLinks throttles, per client address, the share links asked for
	// that do not exist, apart from the sign-ins.
	ShareLinks *throttle.Failures
	// AccountBlocked is told of the wrong password that blocked an
	// account, with the app and address it came from, and NewDevice of a
	// sign-in from a device the account never used; nil tells nothing.
	AccountBlocked func(accounts.User, accounts.DeviceInfo)
	NewDevice      func(accounts.User, accounts.Device)
	// WebSocketPort is the port apps reach the server on.
	WebSocketPort int
	// Library browses the catalogs of users' addons.
	Library *library.Service
	// IPTV keeps the server's HDHomeRun tuners, shown as Jellyfin's tuner
	// hosts; nil shows none.
	IPTV *iptv.Service
	// Stremio downloads artwork and subtitles referenced by addons.
	Stremio *stremio.Client
	// Playback analyzes, decides on and serves the versions of titles.
	Playback *playback.Service
	// Preferences stores the display preferences of Jellyfin apps and the
	// configuration of each user.
	Preferences *preferences.Store
	// UserData stores what each user did with each item.
	UserData *userdata.Store
	// Segments finds the parts of titles apps offer to skip; nil finds
	// none.
	Segments *mediasegments.Service
	// AudioSegments finds the intros and the credits of local episodes in
	// their audio, where neither their chapters nor the databases give
	// them; nil finds none.
	AudioSegments *audiosegments.Service
	// RemuxDB describes the versions not analyzed yet; nil describes none.
	RemuxDB *remuxdb.Service
	// Lyrics finds songs' lyrics on LRCLIB; nil finds none.
	Lyrics *lyrics.Service
	// TMDB searches TMDB's images for Edit images while the settings hold
	// the server's TMDB key; nil searches the addons' images only.
	TMDB *tmdb.Client
	// Loudness gives the gains of music addons' songs and measures them
	// after their first play; nil gives and measures none.
	Loudness *loudness.Service
	// Playlists stores the playlists users make.
	Playlists *playlists.Store
	// Collections stores the collections users make.
	Collections *collections.Store
	// HomeRows keeps the rows the web player adds to its home page (see
	// customrows.go); nil keeps none.
	HomeRows *homerows.Store
	// Taste keeps the users' taste profiles, which rank Top picks for you
	// and reorder similar titles, suggestions and movie recommendations
	// (see taste.go); nil keeps none.
	Taste  *taste.Service
	Logger *slog.Logger
	// Activity records what happens for the activity log; nil records
	// nothing.
	Activity *activity.Store
	// Tasks are the server's periodic jobs, shown as Jellyfin's scheduled
	// tasks; nil shows none.
	Tasks *tasks.Registry
	// Updates tells whether a new version of Polyfin is out, as
	// HasUpdateAvailable; nil tells none.
	Updates *updates.Checker
	// Logs keeps the recent log lines administrators read; nil keeps none.
	Logs *logs.Ring
	// CacheDir is Polyfin's cache folder, which keeps the relayed images
	// in its images folder, and SegmentsDir the folder of the segments of
	// conversions and repackagings: with the current folder of
	// Recordings, the folders storage information describes.
	CacheDir    string
	SegmentsDir string
	// FontsDir holds the fonts apps load to render subtitles whose own
	// fonts are missing, which also write the names of generated images;
	// empty or missing, it offers none.
	FontsDir string
	// Thumbnails makes and keeps the scrubbing thumbnails and chapter
	// images of the versions played; nil makes none.
	Thumbnails *thumbnails.Service
	// Recordings schedules and keeps Live TV recordings; nil, or one
	// without a folder, records nothing.
	Recordings *recordings.Service
	// Commercials gives the commercial breaks found in recordings; nil
	// gives none.
	Commercials *commercials.Service
	// Backups backs the database up into the folder the settings give, and
	// restores a backup; nil, or one while backups are off, lists none.
	Backups *backup.Service
	// Trackers sends what users watch to the tracking services they
	// connected; nil sends nothing.
	Trackers *trackers.Service
	// Plays follows the playbacks apps report, for the statistics and the
	// notifications; nil follows none.
	Plays *plays.Tracker
	// SharePlayed is told of a guest's playback through a share link, at
	// most once an hour per link; nil tells nothing.
	SharePlayed func(accounts.ShareLink)
	// PlayFailed is told of a play that failed: no version played on the
	// app, a limit refused it, or its stream broke; nil tells nothing.
	PlayFailed func(plays.Failure)
	// UserDataSaved is told of each item whose user data an app's request
	// or playback report saved: the item, its data afterwards, and why,
	// as one of the userdata.Saved reasons; nil tells nothing.
	UserDataSaved func(user accounts.User, item library.Item, data userdata.Data, reason string)
	// Reminders keeps the users' programme reminders; nil keeps none.
	Reminders *reminders.Service
	// Suggestions tells users of the home rows that tell them, and shows
	// them on their apps as these connect (see homerows.Teller); nil
	// shows none.
	Suggestions *homerows.Teller
	// Sent counts the bytes of media sent to apps, by the playback they
	// serve (see metered); nil counts them for the metrics only.
	Sent *bandwidth.Meters
	// BoxSets knows the TMDB collections of movies, whose artwork Silo's
	// apps load through Polyfin (see boxsetimages.go); nil knows none.
	BoxSets *boxset.Store
	// Moonfin keeps what Polyfin serves Moonfin's apps as their companion
	// (see moonfin.go), and PolyfinVersion is Polyfin's version, which its
	// Ping tells; nil serves none.
	Moonfin        *moonfin.Store
	PolyfinVersion string
}

// Handler serves the Jellyfin API.
type Handler struct {
	Options
	routes http.Handler
	images imageCache
	subscriptionMedia subscriptionMedia
	// names remembers the genres and studios identifiers were given to
	// (see names.go).
	names namedItems
	// fonts write the names of generated images, from FontsDir (see
	// fontsFor).
	fonts    fontsFor
	sessions *playback.Sessions
	// subtitleFiles remembers the subtitle files described for each item
	// and user: a subtitle address names a file by its index among them
	// (see keepSubtitles).
	subtitleFiles *cache.Cache[listedKey, listedSubtitles]
	subtitleCache *cache.Cache[accounts.ID, subtitleText]
	// runtimes remembers, for the reports of a playback, the runtime of
	// the version they name (see playedRuntime).
	runtimes *cache.Cache[string, time.Duration]
	// configurations remembers each user's configuration, which item
	// listings read for every title.
	configurations *cache.Cache[accounts.ID, UserConfiguration]
	// trackChoices remembers the tracks each user chose on titles (see
	// trackmemory.go).
	trackChoices *trackChoices
	// sockets are the WebSockets apps keep open.
	sockets *sockets
	// syncPlay holds the groups apps watch together in, invites the
	// invitations to them (see syncplayinvites.go).
	syncPlay *syncPlay
	invites  *syncPlayInvites
	// preparations bounds the preparations of playback made ahead of it.
	preparations *preparations
	// listings lists the versions of home rows' titles ahead of a play.
	listings *listings
	// rowsAhead bounds the home rows whose first titles are read at once
	// to be listed ahead (see listRowAhead).
	rowsAhead rowsAhead
	// watched are the title pages that follow their versions as addons
	// answer (see versionsChanged).
	watched *watchedPages
	// searches bounds how often users have titles' addons asked again
	// (see searchVersions).
	searches versionSearches
	// uploads bounds how often each user's apps upload their logs (see
	// clientLog).
	uploads clientLogUploads
	// starts are the plays whose torrents' starts the web client tells
	// (see startprogress.go).
	starts starts
	// subtitleReads shares the reads of subtitle files and remembers the
	// files refused for their size (see subtitleFile).
	subtitleReads subtitleReads
	// customCss hashes the Custom theme's CSS, for the address the web
	// client loads it from (see brandingCss).
	customCss webtheme.Hasher
	// now tells the time users' allowed hours and the home rows' schedules
	// are checked against.
	now func() time.Time
	// patienceEnd gives what ends a play's wait for the versions before
	// the one it could play, versionPatience given: time.After, which
	// tests replace to wait for every version (see choose).
	patienceEnd func(patience time.Duration) <-chan time.Time
	// appLimitEnd gives what ends a torrent play's wait for an app whose
	// requests have a time limit, the time left given: time.After, which
	// tests replace to end it when they choose (see limitedWait).
	appLimitEnd func(left time.Duration) <-chan time.Time
	// newKeys remembers the API keys made from Jellyfin apps until a
	// listing shows them.
	newKeys newKeys
	// viewing remembers the item each device last reported showing.
	viewing *cache.Cache[accounts.ID, accounts.ID]
	// reasons remembers why each play session streamed over HLS, Jellyfin's
	// TranscodeReasons, for the admin dashboard.
	reasons *cache.Cache[string, []string]
	// sizes remembers what set the size of the video each play session
	// converts, for the admin dashboard.
	sizes *cache.Cache[string, playback.ConversionSize]
	// qualities remembers the heights of the qualities the master playlist
	// of each play session offers, when it offers several, for the admin
	// dashboard.
	qualities *cache.Cache[string, []int]
	// transcodings remembers what each play session was last sent, for
	// /Sessions between its encodings (see transcodingInfo).
	transcodings *cache.Cache[string, TranscodingInfo]
	// plays remembers each device's last PlaybackInfo profile and bitrate,
	// which item details name versions for (see detailsNamer), as kept in
	// the database, or that the device told none (see devicePlayOf). Kept
	// for accounts.UnusedDevicePlay, as the database keeps a profile, and
	// bounded in bytes (see playsBytes).
	plays *cache.Cache[accounts.ID, devicePlay]
	// scripted are the devices whose web player runs Polyfin's script, as
	// they read the user's sound (see boostRelay).
	scripted *cache.Cache[accounts.ID, struct{}]
	// guests are the playbacks of guests through share links (see
	// share.go).
	guests *guestPlays
	// downloads are the converted downloads under way (see
	// converteddownloads.go).
	downloads *downloadPlays
	// dlna are the playbacks of DLNA devices (see dlna.go).
	dlna *dlnaPlays
	// served are the playbacks the media routes send the devices of users
	// with a limit of playbacks at once (see servedplays.go).
	served *servedPlays
	// torrents are the torrents devices last played (see torrentswitch.go).
	torrents *torrentPlays
	// chosen is each device's choice for each title it played (see
	// choseVersion).
	chosen *cache.Cache[chosenKey, accounts.ID]
	// titles are the play sessions devices reported for the title they
	// play (see leftplayback.go).
	titles *titleSessions
	// grantUses are the grants at the end of their life or past it that
	// media requests were lately served for (see granted).
	grantUses *cache.Cache[string, struct{}]
	// decisions are the last plays of each title, what each tried and
	// chose, for the admin app's Versions page (see playdecisions.go).
	decisions *playDecisions
	// draws are the orders listings of libraries' titles at random drew,
	// and listings without a folder at random (see writePool), kept for
	// drawLife (see randomLibraryListing).
	draws *cache.Cache[drawKey, draw]
	// nameOrders are the orders of libraries' titles by name for Silo's
	// apps, kept orderIdle after their last read (see nameorder.go).
	nameOrders *cache.Cache[drawKey, nameOrder]
	// nameBuilds sorts a library by name once for the requests that ask
	// it at the same time, a few at once on the server.
	nameBuilds *nameBuilds
	// sortedAhead is set once the libraries were sorted ahead after the
	// start (see sortAhead).
	sortedAhead atomic.Bool
	// requests counts the apps' requests under way, for the work that
	// lets them go first (see sortAhead).
	requests appRequests
	// quickConnectRefusals logs why Quick Connect sign-ins and polls were
	// refused.
	quickConnectRefusals *quickConnectRefusals
}

// New returns the Jellyfin API handler.
func New(options Options) *Handler {
	h := &Handler{
		Options:        options,
		subtitleFiles:  cache.New[listedKey, listedSubtitles](5000, 12*time.Hour).Sized(16<<20, cache.JSONSize),
		subtitleCache:  cache.New[accounts.ID, subtitleText](200, time.Hour).Sized(32<<20, subtitleText.size),
		runtimes:       cache.New[string, time.Duration](2000, 12*time.Hour),
		configurations: cache.New[accounts.ID, UserConfiguration](1000, 12*time.Hour),
		trackChoices:   newTrackChoices(),
		sockets:        newSockets(),
		invites:        newSyncPlayInvites(),
		preparations:   newPreparations(options.Logger),
		watched:        newWatchedPages(),
		now:            time.Now,
		patienceEnd:    time.After,
		appLimitEnd:    time.After,
		viewing:        cache.New[accounts.ID, accounts.ID](5000, 12*time.Hour),
		reasons:        cache.New[string, []string](2000, 12*time.Hour),
		sizes:          cache.New[string, playback.ConversionSize](2000, 12*time.Hour),
		qualities:      cache.New[string, []int](2000, 12*time.Hour),
		transcodings:   cache.New[string, TranscodingInfo](2000, 12*time.Hour),
		plays:          cache.New[accounts.ID, devicePlay](1000, accounts.UnusedDevicePlay).Sized(playsBytes, devicePlay.size),
		scripted:       cache.New[accounts.ID, struct{}](1000, 30*24*time.Hour),
		guests:         newGuestPlays(),
		downloads:      newDownloadPlays(),
		dlna:           newDLNAPlays(),
		served:         newServedPlays(),
		torrents:       newTorrentPlays(),
		chosen:         newChosenVersions(),
		titles:         newTitleSessions(),
		decisions:      newPlayDecisions(),
	}
	// Sessions read the handler's clock, which tests set.
	h.sessions = playback.NewSessions(func() time.Time { return h.now() })
	// So does the memory of the grants in use.
	h.grantUses = cache.NewLasting[string, struct{}](2000, func() time.Duration { return grantIdle }, func() time.Time { return h.now() })
	// So do the draws of listings at random, which hold the titles drawn,
	// or their identifiers (see drawSize).
	h.draws = cache.NewLasting[drawKey, draw](1000, func() time.Duration { return drawLife }, func() time.Time { return h.now() }).
		Sized(64<<20, drawSize)
	// Orders by name hold whole stored libraries: their size is reckoned
	// from a measure of a title's (see nameOrderTitleSize), rather than
	// measured at each order, which would encode every title. Each read
	// keeps one orderIdle again.
	h.nameOrders = cache.NewLasting[drawKey, nameOrder](100, func() time.Duration { return orderIdle }, func() time.Time { return h.now() }).
		Sized(nameOrdersBytes, func(o nameOrder) int { return o.size() }).Sliding()
	h.nameBuilds = newNameBuilds()
	h.requests.ended = time.Now()
	h.syncPlay = newSyncPlay(h.canPlay, h.writeSyncPlay, h.syncPlayConnected, func() time.Time { return h.now() }, options.Logger)
	h.syncPlay.ended = h.groupEnded
	h.quickConnectRefusals = newQuickConnectRefusals(options.Logger, func() time.Time { return h.now() })
	h.listings = newListings(h.listVersions)
	// The tags of the images that changed behind their address are given
	// from the first listing (see imageStamps).
	h.images.stamps.load(h.imageDir(), options.Logger)
	if options.Library != nil {
		options.Library.OnVersionsChanged(h.versionsChanged)
		options.Library.OnFirstPagesRead(h.firstPagesRead)
	}
	if options.Playback != nil {
		options.Playback.OnAnalyzed(func(version library.Version) { h.tracksChanged(version.Item) })
		// Subtitle tracks are read into the source cache while no app
		// plays, as next episodes are preloaded.
		options.Playback.IdleWhen(func() bool { return len(h.sessions.All()) == 0 })
	}
	options.RemuxDB.OnDescribed(func(versions []library.Version) {
		for _, version := range versions {
			h.tracksChanged(version.Item)
		}
	})
	options.Accounts.OnSignOut(h.signedOut)
	// The activity log records sign-outs once their sessions ended above,
	// and apps back online.
	if options.Activity != nil {
		options.Accounts.OnSignOut(options.Activity.SignedOut)
		options.Accounts.OnBackOnline(options.Activity.BackOnline)
	}
	// What a user approved in Quick Connect ends with their devices when
	// their account is signed out everywhere.
	options.Accounts.OnSignOutEverywhere(options.QuickConnect.Withdraw)
	if options.Thumbnails != nil {
		options.Thumbnails.WatchPlaybacks(h.thumbnailPlaybacks)
	}
	rt := &router{unmatched: newUnmatchedRequests(options.Logger)}
	anonymous := func(method, pattern string, handler http.HandlerFunc) { rt.handle(method, pattern, handler) }
	signedIn := func(method, pattern string, handler http.HandlerFunc) {
		rt.handle(method, pattern, h.authenticated(handler))
	}
	// Like Jellyfin, these answer a user outside their allowed hours too.
	signedInAnyHour := func(method, pattern string, handler http.HandlerFunc) {
		rt.handle(method, pattern, h.authenticatedAnyHour(handler))
	}

	anonymous(http.MethodGet, "/System/Info/Public", h.publicSystemInfo)
	signedInAnyHour(http.MethodGet, "/System/Info", h.systemInfo)
	signedIn(http.MethodGet, "/System/Configuration/{key}", h.namedConfiguration)
	anonymous(http.MethodGet, "/System/Ping", h.ping)
	anonymous(http.MethodPost, "/System/Ping", h.ping)

	anonymous(http.MethodGet, "/Branding/Configuration", h.brandingConfiguration)
	anonymous(http.MethodGet, "/Branding/Css", h.brandingCSS)
	anonymous(http.MethodGet, "/Branding/Css.css", h.brandingCSS)
	signedIn(http.MethodGet, "/Polyfin/WebTheme", h.webTheme)

	anonymous(http.MethodGet, "/Users/Public", h.publicUsers)
	anonymous(http.MethodPost, "/Users/AuthenticateByName", h.authenticateByName)
	anonymous(http.MethodPost, "/Users/AuthenticateWithQuickConnect", h.authenticateWithQuickConnect)
	signedIn(http.MethodGet, "/Users/Me", h.currentUser)
	signedIn(http.MethodGet, "/Users", h.users)
	signedInAnyHour(http.MethodGet, "/Users/{userId}", h.user)
	signedIn(http.MethodPost, "/Users/Password", h.changePassword)
	signedIn(http.MethodPost, "/Users/{userId}/Password", h.changePassword)
	signedIn(http.MethodPost, "/Users/{userId}/Policy", h.updatePolicy)

	anonymous(http.MethodGet, "/QuickConnect/Enabled", h.quickConnectEnabled)
	anonymous(http.MethodPost, "/QuickConnect/Initiate", h.quickConnectInitiate)
	anonymous(http.MethodGet, "/QuickConnect/Connect", h.quickConnectConnect)
	signedIn(http.MethodPost, "/QuickConnect/Authorize", h.quickConnectAuthorize)

	signedIn(http.MethodPost, "/Sessions/Logout", h.logout)
	signedIn(http.MethodPost, "/Sessions/Capabilities", h.capabilities)
	signedIn(http.MethodPost, "/Sessions/Capabilities/Full", h.fullCapabilities)

	h.browseRoutes(rt)
	h.musicRoutes(rt)
	h.audioRoutes(rt)
	h.personRoutes(rt)
	h.auxiliaryRoutes(rt)
	h.extrasRoutes(rt)
	h.liveTvRoutes(rt)
	h.playbackRoutes(rt)
	h.userDataRoutes(rt)
	h.remoteSubtitleRoutes(rt)
	h.remoteRoutes(rt)
	h.configurationRoutes(rt)
	h.localizationRoutes(rt)
	signedIn(http.MethodGet, "/MediaSegments/{itemId}", h.mediaSegments)
	signedIn(http.MethodGet, "/Polyfin/MediaSegments/{itemId}", h.segmentOrigins)
	if !h.ChannelsOnly {
		h.playlistRoutes(rt)
	}
	h.syncPlayRoutes(rt)
	h.collectionRoutes(rt)
	h.administrationRoutes(rt)
	h.userImageRoutes(rt)
	h.appRoutes(rt)
	h.subtitleUploadRoutes(rt)
	h.absentRoutes(rt)
	h.backupRoutes(rt)
	h.metadataRoutes(rt)
	h.rootRoutes(rt)
	h.boxSetImageRoutes(rt)
	// Players load the thumbnails with a token or a grant in the address.
	rt.handle(http.MethodGet, "/Videos/{itemId}/Trickplay/{width}/{file}", tokensInQuery(h.trickplayAccess(h.trickplayFile)))
	signedIn(http.MethodGet, "/Polyfin/Items/{itemId}/Share", h.mayShare)
	signedIn(http.MethodPost, "/Polyfin/Items/{itemId}/Prepare", h.prepareAsked)
	h.soundRoutes(signedIn)
	h.moonfinRoutes(rt)

	h.routes = cors(rt)
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.SubscriptionUser!=nil{
		var done func()
		r,done=h.subscriptionMedia.begin(r)
		defer done()
	}
	if isSocket(r) {
		// Apps open their WebSocket with the token in its address.
		tokensInQuery(http.HandlerFunc(h.socket)).ServeHTTP(w, r)
		return
	}
	h.requests.begin()
	defer h.requests.end()
	h.routes.ServeHTTP(w, r)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// processingError answers like Jellyfin's exception middleware.
func processingError(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(status)
	_, _ = w.Write([]byte("Error processing request."))
}

// internalError answers a request that failed, and logs it with its
// route, never its path: a share link's and an API key's hold them.
func (h *Handler) internalError(w http.ResponseWriter, r *http.Request, err error) {
	// An app that stops waiting cancels its request: nothing failed, and
	// nobody reads the answer.
	if r.Context().Err() != nil {
		h.Logger.Debug("An app abandoned a Jellyfin API request", "method", r.Method, "path", logs.Route(r))
		return
	}
	h.Logger.Error("Jellyfin API request failed", "method", r.Method, "path", logs.Route(r), "error", err)
	processingError(w, http.StatusInternalServerError)
}
