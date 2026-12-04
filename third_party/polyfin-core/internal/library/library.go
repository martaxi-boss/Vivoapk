package library

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/anime"
	"github.com/moodiness/polyfin/internal/cache"
	"github.com/moodiness/polyfin/internal/eclipse"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/ratings"
	"github.com/moodiness/polyfin/internal/smartlists"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/tmdb"
	"github.com/moodiness/polyfin/internal/userdata"
	"github.com/moodiness/polyfin/internal/virtualtv"
	"github.com/moodiness/polyfin/internal/watchlist"
)

const (
	// metaTTL is the age past which a title's description is asked for
	// again (see meta).
	metaTTL = 6 * time.Hour
	// pageFetches bounds the pages of one catalog a read asks for at once,
	// those already kept not counting.
	pageFetches = 8
	// catalogFetches bounds the catalogs merged reads at once: a
	// collection's sources each read a page or two, together.
	catalogFetches = 16
)

// ErrNotFound reports an item that does not exist or that the user cannot
// reach through their libraries.
var ErrNotFound = errors.New("item not found")

// ErrSeasonNotFound reports a season that is not one of the series' seasons.
var ErrSeasonNotFound = errors.New("season not found")

// AddonError reports a failure of the addon, IPTV source or local folder a
// library asked: its name as logs give it (see addons.Addon.LogName), the
// catalog asked, empty for another resource, and the error, whose text it
// keeps. Browsing logs who failed with it.
type AddonError struct {
	Addon   string
	Catalog string
	Err     error
}

func (e *AddonError) Error() string { return e.Err.Error() }

func (e *AddonError) Unwrap() error { return e.Err }

// failedAt names the addon of entry, and catalog, in err, a failure of a
// request to it (see AddonError): nil stays nil, and an error naming an
// addon already stays as it is.
func failedAt(entry installed, catalog string, err error) error {
	if err == nil {
		return nil
	}
	if _, named := errors.AsType[*AddonError](err); named {
		return err
	}
	return &AddonError{Addon: entry.addon.LogName(), Catalog: catalog, Err: err}
}

// Service browses the libraries of users.
type Service struct {
	db       *pgxpool.Pool
	addons   *addons.Store
	client   *stremio.Client
	logger   *slog.Logger
	now      func() time.Time
	settings func() accounts.Settings

	// pages, metas and libraryImages keep what addons answered, with when
	// (see kept.go); searchPages, the pages of searches, briefly; sizes,
	// how long each catalog's pages are.
	pages       *cache.Cache[pageKey, fetched[[]stremio.Meta]]
	searchPages *cache.Cache[pageKey, fetched[[]stremio.Meta]]
	metas       *cache.Cache[metaKey, fetched[stremio.Meta]]
	// absent remembers briefly the titles addons had no description of
	// (see noDescription).
	absent *cache.Cache[metaKey, metaAbsence]
	flight singleflight.Group
	// joined, when tests set it, is called with the key of each call to
	// shared once it waits on the key's fetch: the one it started, or the
	// one under way it shares.
	joined func(key string)
	// streamLogs are what the log lines of the requests for addons'
	// streams need (see streamsFailed and noticesLogged).
	streamLogs streamLogs
	// libraryImages are the libraries' automatic images, by catalog (see
	// automaticImage).
	libraryImages *cache.Cache[pageKey, fetched[foundImage]]
	sizes         pageSizes
	// generated remembers what the generated images of collections and
	// libraries show (see generated.go).
	generated generatedImages
	// personal remembers what each user's images of their watchlists and
	// of the smart lists shown as libraries show (see personalimages.go).
	personal personalImages
	// prefetches holds a place for each listing read ahead (see
	// readAhead); readAhead turns reading ahead on.
	prefetches chan struct{}
	readAhead  bool
	// translations holds a place for each listing whose descriptions in a
	// user's language are read in the background (see translate).
	translations chan struct{}
	// iptvHosts tells the hosts of IPTV sources and of their logos (see
	// IPTVHost).
	iptvHosts iptvHosts
	// releaseStatuses remembers what series' posters tell of their
	// newest episodes, by series (see ReleaseStatuses).
	releaseStatuses *cache.Cache[string, ReleaseStatus]
	// choices are the versions administrators pinned and the files they
	// blocked (see versionchoices.go).
	choices versionChoices

	// streamLists and subtitleLists are the addons' lists for each title,
	// kept stale once expired (see staleLists).
	streamLists   *cache.Cache[streamKey, list[stremio.Stream]]
	subtitleLists *cache.Cache[streamKey, list[stremio.Subtitle]]
	versions      *cache.Cache[accounts.ID, Version]
	// noticed are the addons' answers of notices alone refusing requests
	// for their rate, kept noticeLife (see rememberedAnswer).
	noticed *cache.Cache[streamKey, []stremio.Stream]
	// failedLately are the addons' lists for titles they failed to give,
	// kept failedFor (see gatherStreams).
	failedLately *cache.Cache[streamKey, struct{}]
	// asked counts, for each user's title, the addons still asked for its
	// streams in the background (see VersionsNow).
	asked *cache.Cache[askedKey, *asked]
	// followUps are the addons asked again for the lists they just gave,
	// after each of followUpDelays (see followUpList).
	followUps      followUps
	followUpDelays []time.Duration
	// playGrace is the defaultPlayGrace but in tests (see SetPlayGrace).
	playGrace time.Duration
	// tracking follows titles' versions for the pages that show them, and
	// saves stream lists (see versionTracking).
	tracking versionTracking
	// ratingLookups holds a place for each rating looked up (see visible);
	// ratingWait bounds how long a request waits for them, and ratingEnd
	// gives what ends that wait, the time left given: time.After, which
	// tests replace (see SetRatingWaitEnd).
	ratingLookups chan struct{}
	ratingWait    time.Duration
	ratingEnd     func(left time.Duration) <-chan time.Time
	// wholeWait bounds how long a whole listing waits for addons, and
	// keptWait how long one does when what was kept fills it (see Whole):
	// wholeBound bounds the listing by either, context.WithTimeout, which
	// tests replace (see SetWholeWaitBound).
	wholeWait  time.Duration
	keptWait   time.Duration
	wholeBound func(ctx context.Context, wait time.Duration) (context.Context, context.CancelFunc)
	// narrowedWait bounds how long a genre's, studio's or year's page
	// waits for its catalogs (see Narrowed), and narrowedEnd gives what
	// ends that wait, the time left given: time.After, which tests
	// replace to end it by hand.
	narrowedWait time.Duration
	narrowedEnd  func(left time.Duration) <-chan time.Time
	// lifetime ends with the server: the reads no request waits for any
	// more end with it (see EndWith).
	lifetime context.Context
	// creditsWait bounds how long a title's page waits for its credits
	// (see AwaitTitleCredits): creditsBound bounds the page by it,
	// context.WithTimeout, which tests replace (see SetCreditsWaitBound).
	creditsWait  time.Duration
	creditsBound func(ctx context.Context, wait time.Duration) (context.Context, context.CancelFunc)
	// searchGrace, musicGrace, searchPatience, searchEmptyWait and
	// searchBound bound how long a search waits for its title and music
	// searches, and lateSearches are the search catalogs and music addons
	// it leaves out, as they were late (see searchdeadline.go).
	// musicSearches are the music searches under way (see musicsearch.go).
	searchGrace     time.Duration
	musicGrace      time.Duration
	searchPatience  time.Duration
	searchEmptyWait time.Duration
	searchBound     time.Duration
	lateSearches    lateSearches
	musicSearches   musicSearchFlights
	// catalogWaits are the waits hosts asked for, catalogSlots bound the
	// catalog pages asked of each host at once, and failedRefreshes are
	// the pages whose refresh failed lately (see catalogwaits.go).
	catalogWaits    catalogWaits
	catalogSlots    *addonSlots[string]
	failedRefreshes *cache.Cache[pageKey, time.Time]
	// tooLarge are the live TV catalogs whose whole list was too large or
	// too slow lately, read by section meanwhile, and tooLargeMu notes
	// each once (see livesections.go).
	tooLarge   *cache.Cache[catalogRef, time.Time]
	tooLargeMu sync.Mutex
	// pace paces the background requests for streams and descriptions
	// to each addon's server (see pacing.go).
	pace *pacing
	// rowAhead lists home rows' titles ahead, within each addon's bounds
	// (see rowahead.go).
	rowAhead *rowAhead
	// hintSpacing is the time between two reads of configure hints (see
	// ReadConfigureHints).
	hintSpacing time.Duration
	// guideDir is where XMLTV guides in ZIP archives are spooled while they
	// are read (see SpoolGuidesIn); empty, they are not read.
	guideDir string
	// Set before the service starts, for a live-channel-only deployment.
	channelsOnly bool
	// guides is what the refreshes of the guides remember between runs
	// (see guideState).
	guides guideState
	// programs finds the guides' programmes by identifier (see
	// programindex.go).
	programs programIndex
	// programRefs remembers the XMLTV programmes listed lately by their
	// identifier, for apps that open one; past it, or after a restart,
	// they are found in programs (see unsavedProgram). The guides they
	// name are this service's: another service in the process, as tests
	// run, lists the same identifiers in guides of its own.
	programRefs *cache.Cache[accounts.ID, programRef]
	// unplayable remembers the channels whose last play found no stream
	// that plays (see livetwins.go).
	unplayable *cache.Cache[unplayableKey, struct{}]
	// iptv answers for Polyfin's own IPTV sources (see UseIPTV).
	iptv IPTV
	// studioIndex remembers what Studios read of the stored lists of IPTV
	// sources (see studioindex.go).
	studioIndex studioIndex
	// local answers for Polyfin's own local folders (see UseLocal).
	local Local
	// anime maps anime between identifiers and numberings, for the stream
	// addons that accept other identifiers than a title's (see
	// streamids.go); nil, it maps nothing.
	anime *anime.Service
	// streamNumberings pins the pairs of each series' episodes its stream
	// requests by IMDb or TMDB identifier are numbered by (see
	// streamnumbering.go).
	streamNumberings streamNumberings
	// virtual answers for the channels Polyfin airs itself (see
	// UseVirtual).
	virtual Virtual
	// refreshes are the refreshes of libraries' descriptions (see
	// libraryrefresh.go), titleDescriptions the descriptions of IPTV
	// sources' titles (see titledescriptions.go), each in a queue of its
	// own; titleTurns gives their titles turns at one pace.
	refreshes, titleDescriptions descriptionRuns
	titleTurns                   *titleTurns
	// users finds a user, the owner of an IPTV source whose titles are
	// described (see UseUsers).
	users func(ctx context.Context, id accounts.ID) (accounts.User, error)
	// watchlist holds the users' watchlists, playlists of theirs (see
	// watchlist.go).
	watchlist *watchlist.Store
	// ratings looks movies' and series' ratings up on MDBList (see
	// ratings.go); nil, they show their addons'.
	ratings *ratings.Service
	// smart holds the smart lists; smartCache keeps the titles read for
	// each list, by the catalogs that read them, at their versions (see
	// catalogVersions) and within smartBytes, smartFetches holds a place
	// for each description read for them, and smartWait bounds how long a
	// listing waits for their catalogs (see smartlists.go).
	smart           *smartlists.Store
	smartCache      *cache.Cache[smartKey, smartEntry]
	smartFetches    chan struct{}
	smartWait       time.Duration
	catalogVersions catalogVersions
	// catalogIndexes are where the pages of catalogs start in their
	// listings (see catalogindex.go).
	catalogIndexes *cache.Cache[indexKey, *catalogIndex]
	// pageReads holds a place for each catalog page read from the
	// database, and pageReadHook, set by tests, runs in it (see pageRead).
	pageReads    chan struct{}
	pageReadHook func()
	// saveLater runs a stream list's save again after a wait, once one
	// failed (see saveStreamsAfter); tests run it when they choose.
	saveLater func(time.Duration, func())
	// plain holds the searches in plain words users made lately, which
	// stand for smart lists (see plainsearch.go).
	plain plainSearches
	// userData tells the users' state of titles, which smart lists judge
	// by, and holds the titles each user hid, which their listings leave
	// out (see hidden.go).
	userData *userdata.Store

	// music asks Eclipse addons for their resources, which musicCache
	// keeps (see musicCaches).
	music      *eclipse.Client
	musicCache musicCaches

	// overrides are administrators' edits of items, loaded on first use
	// (see overridesNow); overridesMu orders their loading and changes.
	overrides   atomic.Pointer[overrideSet]
	overridesMu sync.Mutex
	// storedChanges counts the changes to the IPTV sources' lists, and
	// editChanges those to the overrides (see StoredChanges and
	// catalogVersion).
	storedChanges atomic.Uint64
	editChanges   atomic.Uint64

	// warmed tells when Warm read the libraries' first pages, and opened
	// the users' own libraries opened lately (see warmedposters.go).
	warmed warmedPosters

	// tmdb looks people up, and personLookups are the people being
	// looked up (see persondetails.go).
	tmdb          *tmdb.Client
	personLookups personLookups
	// artwork remembers the artwork downloads that failed, which Refresh
	// forgets (see refreshArtwork).
	artwork ArtworkFailures
	// lookups queues the lookups of titles' credits and artwork on TMDB,
	// and of episodes' lengths (see titlecredits.go, tmdbartwork.go and
	// lengths.go); nil makes none.
	lookups *tmdb.Queue
	// titleArtwork keeps the posters and backdrops TMDB gives titles
	// lacking their addon's (see tmdbartwork.go).
	titleArtwork titleArtworks
	// titleCredits remembers the credits of titles TMDB gives, as kept
	// (see titlecredits.go).
	titleCredits titleCreditsMemory
	// episodeLengths remembers the lengths of episodes TMDB gives, as
	// kept (see lengths.go).
	episodeLengths episodeLengthsMemory
	// moviedbChecks are the verdicts on the TMDB identifiers addons give
	// as moviedb_id (see tmdbidcheck.go).
	moviedbChecks moviedbChecks
	// saved remembers the records saves stored that left their items as
	// they are (see records.go).
	saved savedRecords
	// episodeRecords records in the background the episodes Next Up
	// listed but did not show (see episoderecords.go).
	episodeRecords episodeRecording
}

// IPTV answers, for Polyfin's own IPTV sources, the catalog, meta and
// stream requests addons answer over HTTP (see package iptv), which
// channels have an archive of past programmes (see replay.go), which
// title a movie, series or episode is a version of now (Grouped, see
// RelinkedTitle), keeps the names its titles learn from the metadata
// addons (LearnName, see enrich.go) and how describing them went, and
// lists those to describe (see titledescriptions.go).
type IPTV interface {
	Channels(ctx context.Context, source accounts.ID) ([]stremio.Meta, error)
	Catalog(ctx context.Context, source accounts.ID, catalogType, catalogID string, skip int, genre, search string) ([]stremio.Meta, error)
	CatalogWindow(ctx context.Context, source accounts.ID, catalogType, catalogID, genre, search string, start, count int) ([]stremio.Meta, int, error)
	Enrichment(ctx context.Context, source accounts.ID) (enriched, named bool)
	LearnName(ctx context.Context, source accounts.ID, id, name string, listed *iptv.ListedIDs) error
	PendingTitles(ctx context.Context, source accounts.ID, after *iptv.PendingTitle, limit int) ([]iptv.PendingTitle, error)
	Described(ctx context.Context, source accounts.ID) (iptv.DescriptionCounts, error)
	RecordDescription(ctx context.Context, source accounts.ID, id string, listed *iptv.ListedIDs, outcome string, named bool) error
	RecordUnserved(ctx context.Context, source accounts.ID, id string, listed *iptv.ListedIDs, named bool, generation int64) error
	AddonsGeneration(ctx context.Context) (int64, error)
	StillListed(ctx context.Context, source accounts.ID, id string, listed iptv.ListedIDs) (bool, error)
	RequestDescriptions(ctx context.Context, source accounts.ID, requested bool) error
	DescriptionsEnded(ctx context.Context, source accounts.ID, started time.Time) error
	DescriptionSources(ctx context.Context) ([]accounts.ID, error)
	Meta(ctx context.Context, source accounts.ID, id string) (stremio.Meta, error)
	Streams(ctx context.Context, source accounts.ID, id string) ([]stremio.Stream, error)
	MappingChannels(ctx context.Context, source accounts.ID) ([]stremio.Meta, error)
	Logo(ctx context.Context, item accounts.ID) (string, bool, error)
	ChannelSource(ctx context.Context, item accounts.ID) (accounts.ID, error)
	Archives(ctx context.Context, source accounts.ID) (map[string]int, error)
	GuideArchives(ctx context.Context, guide accounts.ID) (map[string]int, error)
	Grouped(ctx context.Context, source accounts.ID, id string) (string, error)
	DeadChannels(ctx context.Context, items []accounts.ID) (map[accounts.ID]bool, error)
}

// subscriptionCatalogueIPTV is the commercial extension of the native
// IPTV contract. Keep existing native implementations and test doubles
// independent, but require this extension for a verified subscription.
type subscriptionCatalogueIPTV interface {
	WaitSubscriptionCatalogue(ctx context.Context, user accounts.User, source accounts.ID, limit time.Duration) error
	SubscriptionCatalogueReady(ctx context.Context, user accounts.User, source accounts.ID) (ready, retry bool, err error)
}

var _ subscriptionCatalogueIPTV = (*iptv.Service)(nil)

func (s *Service) subscriptionCatalogue() (subscriptionCatalogueIPTV, error) {
	catalogue, ok := s.iptv.(subscriptionCatalogueIPTV)
	if !ok {
		return nil, iptv.ErrLoginRefused
	}
	return catalogue, nil
}

// UseIPTV sets what answers for IPTV sources; it is called before the
// service is used. Without it, IPTV sources list nothing.
func (s *Service) UseIPTV(iptv IPTV) { s.iptv = iptv }

// Local answers, for Polyfin's own local folders, the catalog, meta and
// stream requests addons answer over HTTP (see package localfiles); for
// its music folders, those Eclipse addons answer: the pages of their rows,
// album, artist and playlist pages, searches and streams, and also their
// album artists, their playlists and the lyrics of their tracks. Artwork
// is the artwork its movies and shows folders hold for titles, seasons and
// episodes, by item (see TitleItemID, SeasonItemID and EpisodeItemID); it
// is read from memory, for every item listed, and never changed by its
// callers. Open opens one of those images by its key (see
// LocalArtworkKey).
type Local interface {
	Catalog(ctx context.Context, source accounts.ID, catalogType, catalogID string, skip int, search string) ([]stremio.Meta, error)
	// CatalogWindow lists the titles [start, start+count) of a folder's
	// catalog, as Catalog orders them, in one query (see smartStored).
	CatalogWindow(ctx context.Context, source accounts.ID, catalogType, catalogID string, start, count int) ([]stremio.Meta, error)
	Meta(ctx context.Context, source accounts.ID, id string) (stremio.Meta, error)
	Streams(ctx context.Context, source accounts.ID, id string) ([]stremio.Stream, error)
	MusicCatalog(ctx context.Context, source accounts.ID, catalog eclipse.Catalog, skip int) ([]eclipse.Item, int, error)
	MusicAlbum(ctx context.Context, source accounts.ID, id string) (eclipse.Album, error)
	MusicArtist(ctx context.Context, source accounts.ID, id string) (eclipse.Artist, error)
	MusicArtists(ctx context.Context, source accounts.ID) ([]eclipse.Artist, error)
	MusicPlaylist(ctx context.Context, source accounts.ID, id string) (eclipse.Playlist, error)
	MusicPlaylists(ctx context.Context, source accounts.ID) ([]eclipse.Playlist, error)
	MusicSearch(ctx context.Context, source accounts.ID, term string) (eclipse.Results, error)
	MusicStream(ctx context.Context, source accounts.ID, id string) (eclipse.Stream, error)
	MusicLyrics(ctx context.Context, source accounts.ID, id string) (string, error)
	Artwork() map[accounts.ID]Images
	Open(ctx context.Context, key string) (io.ReadSeekCloser, time.Time, error)
	// HeldVideos reports which of the home videos and plain videos of the
	// Stremio identifiers ids a folder holds now.
	HeldVideos(ctx context.Context, ids []string) (map[string]bool, error)
	// Extras lists the extras of folders that belong to owner, and Extra
	// describes one by its item, ErrNotFound when no folder holds it (see
	// extras.go). ExtraCounts counts the trailers and special features
	// Extras would list for each of owners, at the same places, in one
	// statement.
	Extras(ctx context.Context, folders []accounts.ID, owner ExtraOwner) ([]Extra, error)
	ExtraCounts(ctx context.Context, folders []accounts.ID, owners []ExtraOwner) ([]ExtraCount, error)
	Extra(ctx context.Context, id accounts.ID) (Extra, error)
	// LinkPlain links the unit of a plain video still listed, by its
	// Stremio identifier, to an IMDb identifier, as the folder's page
	// links it; ErrNotFound when no folder lists it. PlainMatch tells the
	// folder and the Stremio identifier of the title a plain video's unit
	// was matched to since, empty while it is not.
	LinkPlain(ctx context.Context, plain, imdb string) error
	PlainMatch(ctx context.Context, plain string) (accounts.ID, string, error)
	// LinkMatched links, as LinkPlain does, every unit of the movies or
	// shows folders (kind) matched to the title of a Stremio identifier;
	// ErrNotFound when none is. Relinked tells the Stremio identifier of
	// the title the files of a folder LinkMatched relinked from a title
	// are matched to now, while none of its files is matched to that
	// title, empty otherwise. Rematch matches again the units of those
	// folders matched to a title, or the unit of the plain video it is,
	// as Jellyfin reads an item's files again when it refreshes it.
	LinkMatched(ctx context.Context, kind Kind, stremioID, imdb string) error
	Relinked(ctx context.Context, folder accounts.ID, stremioID string) (string, error)
	Rematch(ctx context.Context, kind Kind, stremioID string) error
	// Episodes lists the episodes the files of folders hold for the
	// series of a Stremio identifier, each named after its file, and
	// NoteUnlisted records those of them a metadata addon's description
	// of the series does not list, by season and number, with those it
	// lists, in order, which the folders' pages show (see
	// fileepisodes.go).
	Episodes(ctx context.Context, folders []accounts.ID, stremioID string, catalog *stremio.Meta) ([]stremio.Video, error)
	NoteUnlisted(ctx context.Context, stremioID string, unlisted, listed [][2]int) error
	// TitleDurations tells how long the movies of the Stremio identifiers
	// ids play, as the scans of folders probed their files, and
	// EpisodeDurations the episodes of a show, by season and number (see
	// lengths.go): those of no file left out.
	TitleDurations(ctx context.Context, ids []string) (map[string]time.Duration, error)
	EpisodeDurations(ctx context.Context, id string) (map[[2]int]time.Duration, error)
	// HeldTitles reports which of the Stremio identifiers ids the
	// catalogs of folders list as titles (see skiplocal.go).
	HeldTitles(ctx context.Context, folders []accounts.ID, ids []string) (map[string]bool, error)
	// Changes counts the changes to what the folders list, their scans,
	// links and options; it only grows (see StoredChanges).
	Changes() uint64
}

// UseLocal sets what answers for local folders; it is called before the
// service is used. Without it, local folders list nothing.
func (s *Service) UseLocal(local Local) { s.local = local }

// own reports whether an addon is one of Polyfin's own sources, an IPTV
// source or a local folder, whose answers are read from the database:
// they ask no addon, and are not kept.
func own(addon addons.Addon) bool { return addon.IPTV() || addon.Local() }

type pageKey struct {
	addon       accounts.ID
	catalogType string
	catalogID   string
	genre       string
	search      string
	date        string
	skip        int
}

type metaKey struct {
	addon    accounts.ID
	metaType string
	id       string
}

// New returns a library service. settings returns the server settings, of
// which it uses the language, the catalog limits and how long catalog
// pages and version lists are kept; they are read for every request, so a
// change applies at once.
func New(db *pgxpool.Pool, store *addons.Store, client *stremio.Client, logger *slog.Logger, settings func() accounts.Settings) *Service {
	s := &Service{
		db:       db,
		addons:   store,
		client:   client,
		logger:   logger,
		now:      time.Now,
		settings: settings,
		metas: cache.NewLasting[metaKey, fetched[stremio.Meta]](4000, func() time.Duration { return metaKept }, time.Now).
			Sized(keptBytes, fetchedSize[stremio.Meta]),
		versions:        cache.New[accounts.ID, Version](20000, versionsTTL),
		asked:           cache.New[askedKey, *asked](maxAsked, askedFor),
		followUps:       followUps{running: map[followKey]*followUp{}},
		followUpDelays:  followUpDelays,
		playGrace:       defaultPlayGrace,
		ratingLookups:   make(chan struct{}, ratingFetches),
		ratingWait:      ratingWait,
		ratingEnd:       time.After,
		wholeWait:       wholeListingWait,
		keptWait:        keptListingWait,
		wholeBound:      context.WithTimeout,
		narrowedWait:    narrowedWait,
		narrowedEnd:     time.After,
		lifetime:        context.Background(),
		creditsWait:     titleCreditsWait,
		creditsBound:    context.WithTimeout,
		searchGrace:     searchGrace,
		musicGrace:      musicSearchGrace,
		searchPatience:  searchPatience,
		searchEmptyWait: searchEmptyWait,
		searchBound:     searchBound,
		music:           eclipse.NewClient(client),
		watchlist:       watchlist.New(db),
		smart:           smartlists.New(db),
		userData:        userdata.New(db),
		smartFetches:    make(chan struct{}, smartFetches),
		smartWait:       smartWait,
		pageReads:       make(chan struct{}, pageReadsAtOnce),
		saveLater:       func(wait time.Duration, save func()) { time.AfterFunc(wait, save) },
		hintSpacing:     hintSpacing,
		personLookups:   personLookups{slots: make(chan struct{}, personLookupsAtOnce)},
		programs:        newProgramIndex(),
		programRefs:     cache.New[accounts.ID, programRef](200_000, 24*time.Hour),
	}
	clock := func() time.Time { return s.now() }
	s.pages = cache.NewLasting[pageKey, fetched[[]stremio.Meta]](4000, s.keptCatalogLife, clock).Sized(keptBytes, fetchedSize[[]stremio.Meta])
	s.smartCache = s.newSmartCache(smartBytes)
	s.searchPages = cache.NewLasting[pageKey, fetched[[]stremio.Meta]](500, func() time.Duration { return searchTTL }, clock).
		Sized(searchBytes, fetchedSize[[]stremio.Meta])
	s.libraryImages = cache.NewLasting[pageKey, fetched[foundImage]](1000, s.keptCatalogLife, clock)
	s.catalogIndexes = cache.NewLasting[indexKey, *catalogIndex](1000, s.keptCatalogLife, clock).Sized(indexBytes, indexSize)
	s.catalogSlots = newAddonSlots[string](catalogHostFetches)
	s.failedRefreshes = cache.NewLasting[pageKey, time.Time](4000, func() time.Duration { return failedRefreshWait }, clock)
	s.tooLarge = cache.NewLasting[catalogRef, time.Time](1000, func() time.Duration { return tooLargeWait }, clock)
	s.unplayable = cache.NewLasting[unplayableKey, struct{}](10_000, func() time.Duration { return unplayableFor }, clock)
	s.absent = cache.NewLasting[metaKey, metaAbsence](maxAbsent, func() time.Duration { return absentFor }, clock)
	s.pace = newPacing(clock)
	s.rowAhead = newRowAhead(s)
	s.prefetches = make(chan struct{}, prefetchLimit)
	s.translations = make(chan struct{}, translationReaders)
	s.readAhead = true
	s.streamLists = cache.NewLasting[streamKey, list[stremio.Stream]](2000, s.keptListLife, clock).Sized(streamListBytes, listSize[stremio.Stream])
	s.subtitleLists = cache.NewLasting[streamKey, list[stremio.Subtitle]](2000, s.keptListLife, clock).
		Sized(subtitleListBytes, listSize[stremio.Subtitle])
	s.noticed = cache.NewLasting[streamKey, []stremio.Stream](2000, func() time.Duration { return noticeLife }, clock).
		Sized(subtitleListBytes, cache.MemorySize[[]stremio.Stream])
	s.failedLately = cache.NewLasting[streamKey, struct{}](2000, func() time.Duration { return failedFor }, clock)
	s.musicCache = newMusicCaches(s)
	s.warmed.opened = cache.New[accounts.ID, struct{}](openedLibraries, openedFor)
	s.releaseStatuses = cache.NewLasting[string, ReleaseStatus](20000, func() time.Duration { return releaseStatusLife }, clock)
	s.refreshes.runQueue, s.titleDescriptions.runQueue = new(runQueue), new(runQueue)
	s.titleTurns = &titleTurns{pace: LibraryRefreshPace, now: time.Now}
	s.refreshes.wait = waitFor
	s.refreshes.run, s.refreshes.ended = s.refreshLibrary, s.libraryRefreshEnded
	s.titleDescriptions.wait, s.titleDescriptions.batch = waitFor, describedBatch
	s.titleDescriptions.run, s.titleDescriptions.ended = s.describeTitles, s.titleDescriptionsEnded
	// A source asked for again while its titles are described, by a
	// download, its options or an administrator, is described again once
	// that ends, when titles are left; an administrator's request with
	// none left is forgotten.
	s.titleDescriptions.again = func(ctx context.Context, source accounts.ID) { s.queuePending(ctx, source, true) }
	s.streamLogs.notices = cache.NewLasting[noticeLine, noticeLogged](2000, func() time.Duration { return noticeLogLife }, clock)
	return s
}

// catalogLife is how long catalog pages are kept, and listLife how long a
// title's version and subtitle lists from the addons are fresh: the
// settings' CatalogRefreshMinutes and VersionListMinutes. keptListLife is
// how long those lists are kept, stale ones included (see staleLists).
func (s *Service) catalogLife() time.Duration {
	return time.Duration(s.settings().CatalogRefreshMinutes) * time.Minute
}

func (s *Service) listLife() time.Duration {
	return time.Duration(s.settings().VersionListMinutes) * time.Minute
}

func (s *Service) keptListLife() time.Duration {
	return s.listLife() + staleLists
}

// SetClock replaces the clock the service measures time on, before the
// service is used. Tests move it to let lists expire; the server keeps
// time.Now.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// installed is an addon a user can use, with how to reach it. shared is
// true for the server's addons, installed by an administrator.
type installed struct {
	addon    addons.Addon
	confined bool
	shared   bool
}

// library is a library of a user with its catalog, the genre it is
// narrowed to and the most items it lists (see addons.Library), how it
// finds its image (see addons.Library.Image), whether the web player's
// menus leave it out (see addons.Library.HideInMenus), whether it leaves
// out the titles local folders hold (see skiplocal.go), and whether it
// shows a catalog of movies or series as movies and shows (see
// addons.Library.ShowAs and mixedKinds). serverName is its name in the
// server's language, which its generated image shows whatever the user's
// language.
type library struct {
	item        Item
	serverName  string
	addon       installed
	catalog     stremio.Catalog
	genre       string
	maxItems    int
	image       string
	hideInMenus bool
	skipLocal   bool
	mixed       bool
}

// catalogSource is the library's catalog as it lists it: narrowed to its
// genre, limited to its maximum, and without the titles local folders
// hold when it leaves them out.
func (l library) catalogSource() source {
	return source{addon: l.addon, catalog: l.catalog, genre: l.genre, max: l.maxItems, skipLocal: l.skipLocal}
}

// view is what a user can browse: their enabled addons and libraries, the
// server's first unless they turned them off. Enabled live TV catalogs are
// not libraries: they list the user's channels, in the same order.
type view struct {
	// user is the user browsing, zero for a request made with an API key:
	// whose music My music lists (see myMusicRecords).
	user      accounts.ID
	addons    []installed
	libraries []library
	channels  []source
	// virtual are the channels Polyfin airs that the user sees, in order
	// (see virtualchannels.go).
	virtual []virtualtv.Channel
	// channelFilter is the user's channel rule, which hides channels of
	// the server's sources (see channellimits.go); nil hides none.
	channelFilter *accounts.ChannelFilter
	// country is the server's rating country: the country whose rating a
	// title shows and is judged by (see certification), US when empty.
	country string
	// listedFolders are the local folders whose libraries the user sees,
	// by the kind of their titles, which the libraries that leave out what
	// local folders hold leave out (see skiplocal.go).
	listedFolders map[Kind][]accounts.ID
	// smart are the smart lists the user sees, in order (see
	// smartlists.go).
	smart []smartList
	// parental is the user's parental control and genres the genres they
	// block, which hide titles (see visible). The ratings and genres of the
	// titles a request lists are looked up until deadline, lookups counting
	// how many it started; held is set once a listing of the request
	// stopped short for them. lookingUp, when set, counts the lookups a
	// smart list's read of a catalog started (see readLookups), which
	// outlive the request.
	parental  accounts.ParentalControl
	genres    []string
	deadline  time.Time
	lookups   *atomic.Int32
	held      *atomic.Bool
	lookingUp *readLookups
	// hidden are the titles the user hid, which listings leave out (see
	// hidden.go).
	hidden HiddenTitles
	// query is the request's rating filter (see ratingfilter.go).
	query ratingQuery
	// members is set for a view judging the titles of a container, among
	// which collections are not judged in turn (see containers.go).
	members bool
	// withheld are the server's enabled addons the user does not use (see
	// addons.UsedBy), in order: the view holds nothing of theirs, and the
	// titles only they know are out of the user's reach (see withholds).
	withheld []accounts.ID
	// waitRelease is set while movies wait for their digital release, and
	// upcoming for a view whose listings keep those it holds back: a smart
	// list's read (see releases.go).
	waitRelease bool
	upcoming    bool
	// catalogLimit and channelLimit are the settings' limits when the
	// request came (see limit).
	catalogLimit int
	channelLimit int
	// language is the user's metadata language when one of the server's
	// addons of the view has it, and translators those addons, which
	// describe the user's titles in it (see languages.go); empty for the
	// server's descriptions. words are the names Polyfin generates for the
	// user.
	language    string
	translators []installed
	words       words
	// peopleLanguage is the language people's biographies are asked of
	// TMDB in (see persondetails.go).
	peopleLanguage string
	// others are the addons other users installed for themselves, whose
	// titles are none of this user's (see reaches and describedTitle):
	// none for an administrator or an API key, who manage every item,
	// those of users' own addons included.
	others map[accounts.ID]bool
}

// limit is how many items one read of src's catalog fetches at most: the
// channel limit for a live TV catalog, else the maximum of the library it
// lists for, lower or higher than the catalog limit, else the catalog
// limit. Some catalogs are nearly endless; an IPTV source's movies and
// series, and a local folder's titles, are a stored list, read whole unless
// the library has a maximum.
func (v view) limit(src source) int {
	switch {
	case LiveCatalog(src.catalog.Type):
		return v.channelLimit
	case src.max > 0:
		return src.max
	case own(src.addon.addon):
		return math.MaxInt32
	}
	return v.catalogLimit
}

// view returns what user can browse, built once per request served under
// PerRequest, and again once it is older than viewReuse.
func (s *Service) view(ctx context.Context, user accounts.User) (view, error) {
	views, _ := ctx.Value(requestViewsKey{}).(*requestViews)
	if views == nil {
		v, err := s.buildView(ctx, user)
		return v.withRatingFilter(ctx), err
	}
	views.mu.Lock()
	defer views.mu.Unlock()
	if kept, ok := views.views[user.ID]; ok && time.Since(kept.built) <= viewReuse {
		return kept.view.withRatingFilter(ctx), nil
	}
	built := time.Now()
	v, err := s.buildView(ctx, user)
	if err == nil {
		views.views[user.ID] = keptView{view: v, built: built}
	}
	return v.withRatingFilter(ctx), err
}

// viewSources reports which addons a user's view holds: the server's, the
// user's own, or both. A user under parental control or blocking genres
// browses the server's addons only: their own addons could describe titles
// without the ratings or genres that hide them. So does a user whose own
// addons the server or their own permission turned off: their addons are
// kept, but not used. A request without a user, made with an API key,
// browses the server's addons too.
func viewSources(user accounts.User, settings accounts.Settings) (shared, personal bool) {
	if user.ProviderIssuer==accounts.MegaOTTIssuer{
		return false,!user.Restricted()&&settings.PersonalAddonsAllowed(user)
	}
	if user.Restricted() || user.ID == (accounts.ID{}) || !settings.PersonalAddonsAllowed(user) {
		return true, false
	}
	return user.UseSharedAddons, true
}

// browsesOwnAddons reports whether user browses their own addons, and so
// sees their own smart lists (see buildView).
func browsesOwnAddons(user accounts.User, settings accounts.Settings) bool {
	_, personal := viewSources(user, settings)
	return personal
}

func (s *Service) buildView(ctx context.Context, user accounts.User) (view, error) {
	if user.ProviderIssuer == accounts.MegaOTTIssuer {
		if selected, ok := accounts.SubscriptionSource(ctx, user.ID); ok {
			catalogue, err := s.subscriptionCatalogue()
			if err != nil {
				return view{}, err
			}
			if err := catalogue.WaitSubscriptionCatalogue(ctx, user, selected, 3*time.Second); err != nil {
				return view{}, err
			}
		}
	}
	settings := s.settings()
	shared, personal := viewSources(user, settings)
	var scopes []addons.Scope
	if shared {
		scopes = append(scopes, addons.Shared())
	}
	if personal {
		scopes = append(scopes, addons.Personal(user.ID))
	}
	v := view{user: user.ID, parental: user.Parental, genres: user.BlockedGenres, deadline: time.Now().Add(s.ratingWait), lookups: new(atomic.Int32), held: new(atomic.Bool),
		catalogLimit: settings.CatalogLimit, channelLimit: settings.ChannelLimit, channelFilter: user.LiveTvChannels.Filter(), country: settings.RatingCountry,
		waitRelease: settings.WaitDigitalRelease && s.tmdb.Enabled()}
	if !user.IsAdministrator {
		others, err := s.othersOwn(ctx, user.ID)
		if err != nil {
			return view{}, err
		}
		v.others = others
	}
	if user.ProviderIssuer==accounts.MegaOTTIssuer{
		// Treat other variants and all shared sources as outside the
		// device's native view, even when a cached item names them.
		for _,scope:=range []addons.Scope{addons.Shared(),addons.Personal(user.ID)}{
			list,err:=s.addons.Addons(ctx,scope)
			if err!=nil{return view{},err}
			for _,a:=range list{
				if scope.Owner==nil||!personal||!a.Enabled||!accounts.SubscriptionSourceAllowed(ctx,user,a.ID){
					v.others[a.ID]=true
					v.withheld=append(v.withheld,a.ID)
				}
			}
		}
	}
	if user.ID != (accounts.ID{}) {
		hidden, err := s.hiddenTitles(ctx, user.ID)
		if err != nil {
			return view{}, err
		}
		v.hidden = hidden
	}
	var visible []addons.Library
	var entries []installed
	for _, scope := range scopes {
		// A member's own addons stay on public addresses, and so does any
		// other that is not on a local network itself (see
		// addons.Addon.Confined).
		member := addons.Member(scope, user.IsAdministrator)
		list, err := s.addons.Addons(ctx, scope)
		if err != nil {
			return view{}, err
		}
		byID := map[accounts.ID]installed{}
		for _, addon := range list {
			switch {
			case !addon.Enabled || !accounts.SubscriptionSourceAllowed(ctx,user,addon.ID):
			case scope.Owner == nil && !addon.UsedBy.Uses(user):
				v.withheld = append(v.withheld, addon.ID)
			default:
				entry := installed{addon: addon, confined: addon.Confined(member), shared: scope.Owner == nil}
				v.addons = append(v.addons, entry)
				byID[addon.ID] = entry
			}
		}
		libraries, err := s.addons.Libraries(ctx, scope)
		if err != nil {
			return view{}, err
		}
		for _, l := range libraries {
			entry, active := byID[l.AddonID]
			switch {
			case !l.Enabled || !active:
			case LiveCatalog(l.Catalog.Type):
				// A user without Live TV has no channels, so none of them,
				// nor their programmes, can be reached.
				if user.LiveTv {
					v.channels = append(v.channels, source{addon: entry, catalog: l.Catalog, guide: len(l.Guides) > 0})
				}
			// The server's libraries the user does not see; their titles stay
			// reachable through the addon.
			case scope.Owner == nil && slices.Contains(user.HiddenLibraries, LibraryID(l)):
			default:
				visible = append(visible, l)
				entries = append(entries, entry)
			}
		}
	}
	if !shared {
		// The server's addons the user does not use withhold their titles
		// as well when the user browses their own addons only.
		list, err := s.addons.Addons(ctx, addons.Shared())
		if err != nil {
			return view{}, err
		}
		for _, addon := range list {
			if addon.Enabled && !addon.UsedBy.Uses(user) {
				v.withheld = append(v.withheld, addon.ID)
			}
		}
	}
	v.useLanguage(user.MetadataLanguage, settings.Language)
	v.peopleLanguage = peopleLanguage(user, settings)
	serverNames := LibraryNames(visible, settings.Language)
	for i, name := range LibraryNames(visible, v.words.language) {
		l := visible[i]
		collection := libraryCollectionType(l)
		if music := entries[i].addon.Music; music != nil && music.ContentType == eclipse.ContentAudiobook {
			// Jellyfin keeps audiobooks in books libraries.
			collection = "books"
		}
		v.libraries = append(v.libraries, library{
			item: Item{
				ID:             LibraryID(l),
				Kind:           KindLibrary,
				Name:           name,
				CollectionType: collection,
				LocalFolder:    entries[i].addon.Local(),
			},
			serverName:  serverNames[i],
			addon:       entries[i],
			catalog:     l.Catalog,
			genre:       l.Genre,
			maxItems:    l.MaxItems,
			image:       l.Image,
			hideInMenus: l.HideInMenus,
			skipLocal:   l.SkipLocal,
			mixed:       l.ShowAs == addons.ShowAsMoviesAndShows,
		})
	}
	v.listedFolders = listedFolders(v.libraries)
	if err := s.smartLists(ctx, &v, user, scopes); err != nil {
		return view{}, err
	}
	if err := s.virtualChannels(ctx, &v, user); err != nil {
		return view{}, err
	}
	s.plainSearchLists(&v, user.ID)
	return v, nil
}

func (v view) addon(id accounts.ID) (installed, bool) {
	for _, entry := range v.addons {
		if entry.addon.ID == id {
			return entry, true
		}
	}
	return installed{}, false
}

func (v view) library(id accounts.ID) (library, bool) {
	for _, l := range v.libraries {
		if l.item.ID == id {
			return l, true
		}
	}
	return library{}, false
}

// SubscriptionCatalogueFolders returns the actual native roots only when
// the selected source's catalogue is published and still authorized.
func (s *Service) SubscriptionCatalogueFolders(ctx context.Context, user accounts.User) ([]accounts.ID, bool, error) {
	selected, ok := accounts.SubscriptionSource(ctx, user.ID)
	if !ok {
		return nil, false, nil
	}
	catalogue, err := s.subscriptionCatalogue()
	if err != nil {
		return nil, false, err
	}
	ready, _, err := catalogue.SubscriptionCatalogueReady(ctx, user, selected)
	if err != nil || !ready {
		return nil, ready, err
	}
	v, err := s.view(PerRequest(ctx), user)
	if err != nil {
		return nil, false, err
	}
	ids := make([]accounts.ID, 0, len(v.libraries))
	for _, l := range v.libraries {
		ids = append(ids, l.item.ID)
	}
	return ids, true, nil
}

// Libraries lists a user's libraries in order, with their images (see
// libraryimages.go), then the smart lists they see as libraries.
func (s *Service) Libraries(ctx context.Context, user accounts.User) ([]Item, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	images := s.automaticImages(ctx, v.libraries)
	items := make([]Item, 0, len(v.libraries)+len(v.smart))
	records := make([]record, 0, len(v.libraries))
	for i, l := range v.libraries {
		item := l.item
		image, shown := images[i], !v.restricted()
		if l.image == addons.LibraryImageGenerated {
			// A library's generated image is wide.
			image.wide = true
			image.url, shown = s.libraryImage(ctx, v, l)
		}
		if shown && image.url != "" {
			item.Images.Primary, item.WidePrimary = image.url, image.wide
		}
		items = append(items, item)
		records = append(records, libraryRecord(l, image.url))
	}
	smart := len(items)
	for _, l := range v.smart {
		if l.item.Kind == KindLibrary {
			items = append(items, l.item)
		}
	}
	// The smart lists' images are compared with their titles a few at a
	// time (see personalimages.go).
	var group errgroup.Group
	group.SetLimit(generatedChecks)
	for i := smart; i < len(items); i++ {
		l, _ := v.smartList(items[i].ID)
		group.Go(func() error {
			s.withSmartLibraryImage(ctx, v, l, &items[i])
			return nil
		})
	}
	_ = group.Wait()
	return s.overridden(items), s.save(ctx, records)
}

// HiddenInMenus lists those of a user's libraries the web player leaves
// out of its menus (see addons.Library.HideInMenus), in order. It reads
// the view the request built for Libraries, under PerRequest.
func (s *Service) HiddenInMenus(ctx context.Context, user accounts.User) ([]accounts.ID, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	var hidden []accounts.ID
	for _, l := range v.libraries {
		if l.hideInMenus {
			hidden = append(hidden, l.item.ID)
		}
	}
	return hidden, nil
}

// CatalogLibraries lists those of a user's libraries that list an addon's
// catalog whose titles Polyfin does not store, in order: neither an IPTV
// source's nor a local folder's, nor a library of collections or of music.
// Their latest titles are the catalog's first ones, in its order, not
// recent additions, so the web player opens them on the user's chosen
// screen rather than on Suggestions. It reads the view the request built
// for Libraries, under PerRequest.
func (s *Service) CatalogLibraries(ctx context.Context, user accounts.User) ([]accounts.ID, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	var catalogs []accounts.ID
	for _, l := range v.libraries {
		a := l.addon.addon
		if !a.IPTV() && !a.Local() && !a.HasMusic() && l.catalog.Type != "collection" {
			catalogs = append(catalogs, l.item.ID)
		}
	}
	return catalogs, nil
}

// LibraryID is the item of a library in Jellyfin apps, which keeps its
// identifier when its catalog's type or identifier changes (see
// addons.Library.Key).
func LibraryID(l addons.Library) accounts.ID {
	return itemID(libraryKey(l.AddonID, cmp.Or(l.Key.Type, l.Catalog.Type), cmp.Or(l.Key.ID, l.Catalog.ID)))
}

// ServerLibrary is one of the server's libraries, with the genres its
// catalog can be narrowed to, which name its genre pages: only its own
// when it is narrowed to one. CollectionType is the content its catalog
// holds, as libraryCollectionType tells it: "movies", "tvshows",
// "boxsets" for collections, "music", or another.
type ServerLibrary struct {
	ID             accounts.ID
	Name           string
	Genres         []string
	CollectionType string
}

// ServerLibraries lists the server's libraries, in order and named in
// language as apps show them: the enabled catalogs of its enabled addons,
// but live TV catalogs, which make no library, then the server's smart
// lists shown as libraries, which offer no genre. A user's apps show those
// the user does not hide, when the user uses the server's addons.
func ServerLibraries(ctx context.Context, store *addons.Store, lists *smartlists.Store, language string) ([]ServerLibrary, error) {
	list, err := store.Addons(ctx, addons.Shared())
	if err != nil {
		return nil, err
	}
	enabled := map[accounts.ID]bool{}
	for _, addon := range list {
		enabled[addon.ID] = addon.Enabled
	}
	libraries, err := store.Libraries(ctx, addons.Shared())
	if err != nil {
		return nil, err
	}
	var shown []addons.Library
	for _, l := range libraries {
		if l.Enabled && enabled[l.AddonID] && !LiveCatalog(l.Catalog.Type) {
			shown = append(shown, l)
		}
	}
	result := make([]ServerLibrary, 0, len(shown))
	for i, name := range LibraryNames(shown, language) {
		library := ServerLibrary{ID: LibraryID(shown[i]), Name: name, Genres: []string{}, CollectionType: libraryCollectionType(shown[i])}
		if genre := shown[i].Genre; genre != "" {
			library.Genres = append(library.Genres, genre)
		} else {
			library.Genres = append(library.Genres, addons.Genres(shown[i].Catalog)...)
		}
		result = append(result, library)
	}
	if lists == nil {
		return result, nil
	}
	smart, err := lists.Lists(ctx, nil)
	if err != nil {
		return nil, err
	}
	for _, l := range smart {
		if item := smartItem(l); item.Kind == KindLibrary {
			result = append(result, ServerLibrary{ID: item.ID, Name: item.Name, Genres: []string{}, CollectionType: item.CollectionType})
		}
	}
	return result, nil
}

// ServerLibraries lists the server's libraries (see ServerLibraries).
func (s *Service) ServerLibraries(ctx context.Context) ([]ServerLibrary, error) {
	return ServerLibraries(ctx, s.addons, s.smart, s.settings().Language)
}

// source is a catalog to list, possibly narrowed to a genre.
type source struct {
	addon   installed
	catalog stremio.Catalog
	genre   string
	search  string
	// date asks a guide catalog for the programmes of a UTC day,
	// YYYY-MM-DD.
	date string
	// guide is set for a live TV catalog with an XMLTV guide.
	guide bool
	// first reads the catalog's first page only, as Stremio apps show
	// searches and home rows.
	first bool
	// stepwise reads the catalog a page at a time, none ahead, and ends it
	// at a page shorter than the longest it read, whatever page size
	// Polyfin remembers of the catalog: a section of a live TV catalog read
	// by section, whose pages may be shorter than its whole list's (see
	// livesections.go).
	stepwise bool
	// max is the most items of the catalog the library it lists for
	// shows, in place of the catalog limit; 0 for that limit (see
	// view.limit).
	max int
	// skipLocal leaves out the titles the local folders of the view hold
	// (see skiplocal.go).
	skipLocal bool
}

// paged reports whether the catalog can be read past its first page.
func (src source) paged() bool {
	return slices.ContainsFunc(src.catalog.Extra, func(extra stremio.Extra) bool { return extra.Name == "skip" })
}

func (src source) extras(skip int) ([]stremio.ExtraValue, bool) {
	var values []stremio.ExtraValue
	for _, extra := range src.catalog.Extra {
		switch {
		case extra.Name == "search" && src.search != "":
			values = append(values, stremio.ExtraValue{Name: "search", Value: src.search})
		case extra.Name == "genre" && src.genre != "":
			values = append(values, stremio.ExtraValue{Name: "genre", Value: src.genre})
		case extra.Name == "date" && src.date != "":
			values = append(values, stremio.ExtraValue{Name: "date", Value: src.date})
		case extra.Name != "skip" && extra.IsRequired && len(extra.Options) > 0:
			values = append(values, stremio.ExtraValue{Name: extra.Name, Value: extra.Options[0]})
		}
	}
	if skip > 0 {
		if !src.paged() {
			return nil, false
		}
		values = append(values, stremio.ExtraValue{Name: "skip", Value: strconv.Itoa(skip)})
	}
	return values, true
}

// window returns the catalog's items [start, start+count) and whether more
// follow, reading no further than the catalog's limit (see view.limit). A
// Stremio catalog is read in order: each page is requested with
// skip set to the number of items before it, and an empty page ends it.
// Pages may be shorter than the first when the addon filters them, so the
// pages fetched ahead together, on the guess that they are as long as the
// first, only count while the guess holds; reading then goes on from the
// actual position, unless the addon pages the catalog by number (see
// catalogPaging): its pages are then asked a page size apart, as read
// ahead, whatever their lengths, and once more past a step that lands on
// the page just read. Each read asks for up to pageFetches pages at once,
// the pages kept not counting, and none past a page kept empty, which ends
// the catalog; the pages it needs that memory lacks are read from the database
// together first (see loadPages), but for Polyfin's own sources, which keep
// none. When the catalog's page size is remembered (see pageSize), the
// first read asks for every page it needs at once; a size learned from a
// short first page is only trusted once a second page confirms it, so
// that a small catalog is not asked for many empty pages. Titles the
// user's parental control hides, and those the user hid, are left out
// before positions are counted, and so are the titles local folders hold
// for a library that leaves them out (see skiplocal.go): those do not
// count toward the limit either, so that such a library lists as many
// titles as another. A restricted listing reads at most hiddenReach times
// as far as an unrestricted one, and stops where titles wait for their
// rating: it reports that more may follow, which apps ask for later, once
// the ratings are known. A page the addon cannot give ends the window
// there: it returns the items before it, counted as the whole catalog,
// with errCutShort and why (see cutShort). A listing that leaves out none
// of the catalog's titles reads through the catalog's index the pages it
// shows only, and reads on from the last page indexed (see
// catalogindex.go).
func (s *Service) window(ctx context.Context, v view, src source, start, count int) ([]stremio.Meta, int, error) {
	// An IPTV source's movies and series are paged and counted from its
	// stored lists, whole, but for a restricted user, one who hid titles,
	// or a listing narrowed by rating, which leaves titles out as it reads.
	if s.storedWindow(v, src) {
		return s.iptv.CatalogWindow(ctx, src.addon.addon.ID, src.catalog.Type, src.catalog.ID, src.genre, src.search, start, count)
	}
	limit := v.limit(src)
	indexing := s.indexes(v, src)
	var index *catalogIndex
	if indexing {
		index = s.indexOf(src, limit)
		metas, total, done, stale, err := s.indexedWindow(ctx, src, index, start, count)
		if done {
			return metas, total, err
		}
		if stale {
			index = nil
		}
	}
	// collected are the titles listed from start on, and listed counts
	// every title listed, those before start too.
	var collected []stremio.Meta
	listed := 0
	seen := map[string]bool{}
	received := 0
	size := 0
	if src.paged() && !src.first && !src.stepwise {
		size = s.pageSize(ctx, src)
	}
	remembered, trusted, filled := size, size > 0, 0
	// byNumber is set once the addon is found to page the catalog by number
	// (see catalogPaging): each page is then asked a page size after the
	// one before, whatever its length. probed is set once a read asked a
	// page to tell.
	paging := s.pagingOf(src)
	byNumber, probed := size > 0 && paging.byNumber, paging.probed
	// fellShort is set when a step by number landed on the page just read,
	// and lastPrint is that of the last page read by number.
	fellShort, lastPrint := false, uint64(0)
	// built is the index the read makes, from the one it reads on from,
	// and end the page that ended the catalog.
	var built *catalogIndex
	var end *pageCheck
	if indexing {
		built = &catalogIndex{}
		if resumed, listedBefore, ok := s.resumeIndex(index, src, seen, start); ok {
			built, collected = resumed, listedBefore
			received, listed, filled = resumed.received, resumed.listed, len(resumed.pages)
			size = max(size, resumed.size)
			byNumber = size > 0 && paging.byNumber
			if n := len(resumed.pages); n > 0 {
				lastPrint = resumed.pages[n-1].print
			}
		}
	}
	more := true
	reach := limit
	if v.narrows() {
		reach = min(limit, hiddenReach*(start+count))
	}
	// skipped counts the titles left out as local folders hold them.
	skipped := 0
	var failed error
	loaded := false
	// last is the length of the last page read, which ends a catalog read
	// stepwise when shorter than the page size.
	last := 0
	for listed < start+count {
		if received-skipped >= reach {
			more = received-skipped < limit
			if more {
				v.held.Store(true)
			}
			break
		}
		offsets := []int{received}
		needed := start + count - listed
		if !src.first && !src.stepwise && size > 0 && (trusted || size >= shortPage) {
			bound := min(received+needed, limit+skipped)
			// Polyfin's own sources keep no pages (see readPage), and are read
			// to no limit (see view.limit): their pages are not looked for.
			if !loaded && !own(src.addon.addon) {
				loaded = true
				var wanted []int
				for next := received; next < bound; next += size {
					wanted = append(wanted, next)
				}
				s.loadMissingPages(ctx, src, wanted, bound)
			}
			// Pages a read takes without asking the addon do not count
			// toward the pages asked for at once (see readyPage).
			uncached := 0
			if _, ok := s.readyPage(ctx, src.key(received)); !ok {
				uncached++
			}
			for next := received + size; next < bound; next += size {
				if kept, ok := s.cachedPage(src.key(offsets[len(offsets)-1])); ok && len(kept) == 0 {
					break
				}
				_, ready := s.readyPage(ctx, src.key(next))
				if !ready && uncached >= pageFetches {
					break
				}
				if !ready {
					uncached++
				}
				offsets = append(offsets, next)
			}
		}
		// Past a short page, a read that has not told yet whether the addon
		// pages the catalog by number asks, with the round, the page at the
		// next multiple of the page size, unless memory holds it: the page
		// at received is compared with it below. A read that asks no addon
		// asks no such page. The page counts as asked for the catalog once
		// it came back and was compared, so that a catalog whose addon
		// honors skip costs one page more at most, and a page the addon
		// could not give is asked again by a later read.
		probe := -1
		if !byNumber && !probed && !keptOnly(ctx) && !readyOnly(ctx) && !src.first && !src.stepwise && size > 0 &&
			(trusted || size >= shortPage) && received%size != 0 {
			if next := (received/size + 1) * size; next < limit+skipped && !slices.Contains(offsets, next) {
				if _, ok := s.cachedPage(src.key(next)); !ok {
					probe = len(offsets)
					offsets = append(offsets, next)
				}
			}
		}
		pages, missing, errs := s.pagesAt(ctx, src, offsets)
		if ctx.Err() != nil {
			return nil, 0, ctx.Err()
		}
		// A page asked past a short page, at the count of titles listed,
		// that brings titles not listed yet and is the page at the next
		// multiple of the page size tells an addon that pages the catalog
		// by number: the page stands at that multiple, and the read goes on
		// from there. A page repeated past the catalog's end, or by an
		// addon that ignores skip, brings no new title and tells nothing.
		if !byNumber && size > 0 && (trusted || size >= shortPage) && received%size != 0 && !src.first && !src.stepwise &&
			errs[0] == nil && !missing[0] && len(pages[0]) > 0 && slices.ContainsFunc(pages[0], func(m stremio.Meta) bool { return !seen[m.ID] }) {
			next := (received/size + 1) * size
			ahead, ok := s.cachedPage(src.key(next))
			if j := slices.Index(offsets, next); j > 0 {
				ahead, ok = pages[j], errs[j] == nil && !missing[j]
			}
			if ok && probe >= 0 {
				probed = true
				s.learnPaging(src, func(p *catalogPaging) { p.probed = true })
			}
			if ok && len(ahead) == len(pages[0]) && printOf(ahead) == printOf(pages[0]) {
				byNumber = true
				s.learnPaging(src, func(p *catalogPaging) { p.byNumber = true })
			}
		}
		var fresh []stremio.Meta
		// passed counts the titles an indexed read lists before start,
		// which it leaves as they are.
		passed := 0
		repeated, unknown := false, false
		for i, metas := range pages {
			if offsets[i] != received {
				break
			}
			// A page the addon could not give ends what can be listed.
			if errs[i] != nil {
				failed = errs[i]
				break
			}
			// A page not kept, read without asking the addon (see
			// KnownPages), ends what is known, not the catalog.
			if missing[i] {
				unknown = true
				break
			}
			added := 0
			var dropped []int
			for at, meta := range metas {
				if seen[meta.ID] {
					if built != nil {
						dropped = append(dropped, at)
					}
					continue
				}
				seen[meta.ID] = true
				added++
				if built != nil && listed+passed < start {
					passed++
					continue
				}
				fresh = append(fresh, meta)
			}
			// An addon that ignores skip sends the same items again.
			if added == 0 {
				// By number, steps of a page size learned shorter than the
				// addon's, from pages none of which was full, land now and
				// then on the page just read: the next step reaches the
				// next page.
				if byNumber && !fellShort && len(metas) > 0 && printOf(metas) == lastPrint {
					fellShort = true
					received = (offsets[i]+size-1)/size*size + size
					if built != nil {
						built.add(offsets[i], received, metas, dropped)
					}
					continue
				}
				repeated = true
				end = &pageCheck{offsets[i], len(metas), printOf(metas)}
				break
			}
			fellShort = false
			if byNumber {
				// The page stands at the multiple of the page size its skip
				// rounds up to, and the next one a page size further.
				received = (offsets[i]+size-1)/size*size + size
				lastPrint = printOf(metas)
			} else {
				received += len(metas)
			}
			if built != nil {
				built.add(offsets[i], received, metas, dropped)
			}
			size = max(size, len(metas))
			last = len(metas)
			if len(metas) > 0 {
				filled++
			}
		}
		trusted = trusted || filled >= 2
		listed += passed
		kept, err := s.withoutLocal(ctx, v, src, fresh)
		if err != nil {
			return nil, 0, err
		}
		skipped += len(fresh) - len(kept)
		visible, held := s.visibleMetas(ctx, v, src, kept)
		if listed+len(visible) > start {
			collected = append(collected, visible[max(0, start-listed):]...)
		}
		listed += len(visible)
		if held {
			v.held.Store(true)
			break
		}
		if failed != nil {
			break
		}
		if repeated || unknown {
			more = unknown
			break
		}
		if !src.paged() || src.first {
			more = more && src.paged()
			break
		}
		if src.stepwise && last < size {
			more = false
			break
		}
	}
	if trusted && size > remembered && !src.stepwise {
		s.learnPageSize(ctx, src, size)
	}
	if built != nil && ctx.Err() == nil {
		built.ended = !more && failed == nil
		s.keepIndex(src, limit, built, end)
	}
	if failed != nil {
		err := fmt.Errorf("%w: %w", errCutShort, failed)
		if start >= listed {
			return nil, listed, err
		}
		return collected[:min(count, len(collected))], listed, err
	}
	total := listed
	if more {
		total++
	}
	if start >= listed {
		return nil, total, nil
	}
	return collected[:min(count, len(collected))], total, nil
}

// shortPage is the length under which a first page does not tell the
// catalog's page size: the catalog may simply hold that few titles.
const shortPage = 10

// errCutShort reports a window that ends at a page its addon could not
// give (see window).
var errCutShort = errors.New("a catalog page could not be read")

// cutShort reports whether a window's err leaves its items to list: it
// stopped at a page its addon could not give, after items of the window
// were read. Apps then get those items as the whole listing, and the rest
// once the addon gives its pages again.
func cutShort(err error, items int) bool {
	return errors.Is(err, errCutShort) && items > 0
}

// pagesAt fetches the catalog pages starting at each offset together, and
// tells each page's error. The pages kept answer at once: reads bound the
// pages they fetch (see window). missing tells the pages a read that asks
// no addon does not know.
func (s *Service) pagesAt(ctx context.Context, src source, offsets []int) (pages [][]stremio.Meta, missing []bool, errs []error) {
	pages, missing, errs = make([][]stremio.Meta, len(offsets)), make([]bool, len(offsets)), make([]error, len(offsets))
	var wg sync.WaitGroup
	for i, offset := range offsets {
		wg.Go(func() {
			pages[i], errs[i] = s.page(ctx, src, offset)
			if errors.Is(errs[i], errNotKept) {
				missing[i], errs[i] = true, nil
			}
		})
	}
	wg.Wait()
	return pages, missing, errs
}

// listed is a title of a catalog, with the catalog that listed it.
type listed struct {
	meta stremio.Meta
	src  source
}

// title describes a listed title as an item under parent, with the record
// that finds it again through the catalog that listed it, rated as
// country rates it.
func (l listed) title(s *Service, parent accounts.ID, country string) (Item, record, error) {
	return s.titleItem(l.src.addon, l.src.catalog, l.meta, parent, country)
}

// merged interleaves several catalogs, one item of each in turn, without
// duplicates, and returns the items [start, start+count), each with the
// catalog that listed it first, and the number of items, plus one when
// more may follow. Titles the user's parental control hides are left out
// (see window).
func (s *Service) merged(ctx context.Context, v view, sources []source, start, count int) ([]listed, int, error) {
	if len(sources) == 1 {
		metas, total, err := s.window(ctx, v, sources[0], start, count)
		if cutShort(err, len(metas)) {
			s.logger.Debug("A listing ends at a catalog page the addon could not give", "catalog", sources[0].catalog.ID, "error", err)
			err = nil
		}
		result := make([]listed, 0, len(metas))
		for _, meta := range metas {
			result = append(result, listed{meta, sources[0]})
		}
		return result, total, err
	}
	need := start + count
	// An even share each; a second round asks for what duplicates and
	// short catalogs left the listing short of.
	per := need/len(sources) + 1
	limit := 0
	for _, src := range sources {
		limit = max(limit, v.limit(src))
	}
	for {
		lists := make([][]stremio.Meta, len(sources))
		mores := make([]bool, len(sources))
		// A genre's titles may come from dozens of catalogs of one addon:
		// they are read a few at a time.
		var group errgroup.Group
		group.SetLimit(catalogFetches)
		for i, src := range sources {
			group.Go(func() error {
				metas, total, err := s.window(ctx, v, src, 0, per)
				// An app that stops waiting cancels ctx: nothing failed.
				if err != nil && ctx.Err() == nil {
					s.logger.Warn("A catalog of a collection could not be listed", "addon", src.addon.addon.LogName(), "catalog", src.catalog.ID, "error", err)
				}
				lists[i], mores[i] = metas, total > len(metas)
				return nil
			})
		}
		_ = group.Wait()
		result := interleave(sources, lists)
		anyMore := slices.Contains(mores, true)
		// Reading further would not show the titles a restricted listing
		// stopped at (see window).
		if len(result) >= need || !anyMore || per >= limit || v.held.Load() {
			total := len(result)
			if anyMore {
				total++
			}
			if start >= len(result) {
				return nil, total, nil
			}
			return result[start:min(need, len(result))], total, nil
		}
		per += need - len(result)
	}
}

// interleave merges the lists of sources, one item of each in turn,
// without duplicates.
func interleave(sources []source, lists [][]stremio.Meta) []listed {
	var result []listed
	seen := map[string]bool{}
	for rank := 0; ; rank++ {
		added := false
		for i, list := range lists {
			if rank < len(list) {
				added = true
				if !seen[list[rank].ID] {
					seen[list[rank].ID] = true
					result = append(result, listed{list[rank], sources[i]})
				}
			}
		}
		if !added {
			return result
		}
	}
}

// Page is a window of a folder's children.
type Page struct {
	Items []Item
	// Total is the number of children, or a lower bound when More is true.
	Total int
	More  bool
	// Partial is set when Total is a lower bound: it counts the titles
	// read so far of a catalog that may list more. An IPTV source's stored
	// lists are counted whole, so their pages are never partial.
	Partial bool
}

// Children lists a folder's children: a library's titles or collections, a
// collection's titles, a series' seasons or a season's episodes. genre
// narrows a library to one of the genres its catalog offers (see Genres).
func (s *Service) Children(ctx context.Context, user accounts.User, parent accounts.ID, start, count int, genre string) (Page, error) {
	page, err := s.children(ctx, user, parent, start, count, genre, false)
	page.Items = s.overridden(page.Items)
	return page, err
}

// Latest lists the first children of a library or collection as a home
// row shows them: from the first page of its catalogs only, as Stremio
// apps show their boards, so that a row never waits for more pages.
// Other folders list their children as Children does.
func (s *Service) Latest(ctx context.Context, user accounts.User, parent accounts.ID, count int) (Page, error) {
	page, err := s.children(ctx, user, parent, 0, count, "", true)
	page.Items = s.overridden(page.Items)
	return page, err
}

// KnownPages returns the first page of each of the user's libraries, but
// music ones, from the catalog pages Polyfin keeps, asking no addon: what
// apps' item counts are made of. A library none of whose first page is
// kept is empty.
func (s *Service) KnownPages(ctx context.Context, user accounts.User, count int) ([]Page, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	ctx = withKeptOnly(ctx)
	pages := make([]Page, 0, len(v.libraries))
	for _, l := range v.libraries {
		if l.addon.addon.HasMusic() {
			continue
		}
		page, err := s.libraryChildren(ctx, v, l, 0, count, "", false)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
	return pages, nil
}

// children lists a folder's children (see Children), its titles showing
// the user's language as far as it is kept (see translate). An app's
// listing of one of the user's own libraries opens it (see WithOpening).
func (s *Service) children(ctx context.Context, user accounts.User, parent accounts.ID, start, count int, genre string, first bool) (Page, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return Page{}, err
	}
	if l, ok := v.library(parent); ok && opening(ctx) {
		s.openedLibrary(l)
	}
	page, err := s.childrenIn(ctx, v, user, parent, start, count, genre, first)
	s.translate(ctx, v, page.Items)
	return page, err
}

func (s *Service) childrenIn(ctx context.Context, v view, user accounts.User, parent accounts.ID, start, count int, genre string, first bool) (Page, error) {
	if l, ok := v.library(parent); ok {
		return s.libraryChildren(ctx, v, l, start, count, genre, first)
	}
	if l, ok := v.smartList(parent); ok {
		if err := s.shownSmartList(ctx, v, l); err != nil {
			return Page{}, err
		}
		return s.smartChildren(ctx, v, l, start, count)
	}
	if parent == ReplayViewID {
		if _, err := s.replayView(ctx, v); err != nil {
			return Page{}, err
		}
		folders, err := s.replayFolders(ctx, v)
		return slicePage(folders, start, count), err
	}
	r, err := s.load(ctx, parent)
	if err != nil {
		return Page{}, err
	}
	switch r.Kind {
	case KindCollection:
		return s.collectionChildren(ctx, v, r, start, count, first)
	case KindFolder, KindVideo:
		if !r.otherTitle() {
			return Page{}, ErrNotFound
		}
		return s.folderChildren(ctx, v, parent, start, count)
	case KindSeries:
		seasons, err := s.Seasons(ctx, user, parent)
		if err == nil {
			seasons, err = s.ratingFiltered(ctx, v, seasons)
		}
		return slicePage(seasons, start, count), err
	case KindSeason:
		episodes, err := s.Episodes(ctx, user, r.seriesItemID(), &parent)
		if err == nil {
			episodes, err = s.ratingFiltered(ctx, v, episodes)
		}
		return slicePage(episodes, start, count), err
	case KindReplayFolder:
		programmes, err := s.replayProgrammes(ctx, v, r)
		return slicePage(programmes, start, count), err
	case KindAlbum, KindArtist, KindMusicPlaylist:
		folder, entry, err := s.musicFolder(ctx, v, parent)
		if err != nil {
			return Page{}, err
		}
		records, err := s.folderMusic(ctx, v, entry, folder, nil)
		if err != nil {
			return Page{}, err
		}
		return s.musicChildren(ctx, v, records, entry, start, count)
	default:
		return Page{}, ErrNotFound
	}
}

func slicePage(items []Item, start, count int) Page {
	total := len(items)
	if start >= total {
		return Page{Total: total}
	}
	return Page{Items: items[start:min(start+count, total)], Total: total}
}

func (r record) seriesItemID() accounts.ID { return itemID(titleKey(KindSeries, r.SeriesID)) }

// covers reports whether the series or season of r holds a video of its
// series' description. A season of an episode order is taken to hold all
// of them: which it holds is TMDB's to tell.
func (r record) covers(video stremio.Video) bool {
	return r.Kind == KindSeries || r.Group != "" || int(video.Season) == r.Season
}

func (s *Service) libraryChildren(ctx context.Context, v view, l library, start, count int, genre string, first bool) (Page, error) {
	if l.addon.addon.HasMusic() {
		records, err := s.musicLibraryRecords(ctx, v, l)
		if err != nil {
			return Page{}, err
		}
		return s.musicChildren(ctx, v, records, l.addon, start, count)
	}
	src := l.catalogSource()
	src.first = first
	if genre != "" {
		// A library narrowed to a genre lists that genre only.
		if l.genre != "" && genre != l.genre {
			return Page{}, nil
		}
		src.genre = genre
	}
	count = withinMax(start, count, l.maxItems)
	if l.catalog.Type == "collection" && titlesThrough(ctx) {
		return s.collectionLibraryTitles(ctx, v, l, src, start, count)
	}
	if otherType(l.catalog.Type) && titlesThrough(ctx) && !l.addon.addon.ShowsAsTitles(l.catalog.Type, l.catalog.ID) {
		return s.otherLibraryVideos(ctx, v, l, src, start, count)
	}
	// A listing that keeps none of what the library lists, its collections
	// or its titles, lists nothing, out of none.
	if kind, ok := listedKind(l.catalog.Type); l.catalog.Type == "collection" && !keepsKind(ctx, KindCollection) ||
		ok && !l.mixed && !keepsKind(ctx, kind) {
		return Page{}, nil
	}
	// One that keeps only some of the kinds its titles may be counts and
	// pages those alone.
	if kinds := mixedKinds(l); slices.ContainsFunc(kinds, func(kind Kind) bool { return !keepsKind(ctx, kind) }) {
		if !slices.ContainsFunc(kinds, func(kind Kind) bool { return keepsKind(ctx, kind) }) {
			return Page{}, nil
		}
		return s.narrowedLibraryTitles(ctx, v, l, src, start, count)
	}
	metas, total, err := s.window(ctx, v, src, start, count)
	if cutShort(err, len(metas)) {
		s.logger.Debug("A listing ends at a catalog page the addon could not give", "catalog", src.catalog.ID, "error", err)
	} else if err != nil {
		return Page{}, err
	}
	var items []Item
	var records []record
	addon := l.addon.addon.ID
	for _, meta := range metas {
		var item Item
		var r record
		if l.catalog.Type == "collection" {
			item, r = s.collectionItem(addon, meta, l.item.ID, l.addon.confined, v.country)
		} else if item, r, err = s.titleItem(l.addon, l.catalog, meta, l.item.ID, v.country); err != nil {
			continue
		}
		items, records = append(items, item), append(records, r)
	}
	s.shapeOthers(ctx, v, items, records)
	if l.catalog.Type == "collection" {
		s.addGenerated(ctx, v, items, records)
	}
	result := page(items, start, totalWithinMax(total, l.maxItems))
	// A catalog without pages is read whole, and an IPTV source's stored
	// lists are counted whole: only a paged catalog's total can be short.
	result.Partial = result.More && src.paged() && !s.storedWindow(v, src)
	if result.More && !first {
		s.prefetch(ctx, v, l.addon, func(ctx context.Context) { _, _, _ = s.window(ctx, v, src, start+count, count) })
		s.readThrough(ctx, v, src)
	}
	return result, s.save(ctx, records)
}

// mixedKinds is the kinds the titles of a library may be when its
// catalog's type does not tell one (see listedKind): a movie or a series
// for a catalog of other videos shown as movies and shows, a folder or a
// video for one that is not, and any of them for another type, such as
// anime, whose titles' own types tell theirs, or for a catalog of movies
// or series shown as movies and shows, which lists each title as its own
// type tells, as a movie catalog that also lists series. It is none for
// another catalog of movies, series or collections, or of no titles.
func mixedKinds(l library) []Kind {
	if _, ok := listedKind(l.catalog.Type); ok && !l.mixed || l.catalog.Type == "collection" {
		return nil
	}
	if otherType(l.catalog.Type) {
		if l.addon.addon.ShowsAsTitles(l.catalog.Type, l.catalog.ID) {
			return []Kind{KindMovie, KindSeries}
		}
		return []Kind{KindFolder, KindVideo}
	}
	if _, ok := titleKind(l.catalog.Type); ok {
		return []Kind{KindMovie, KindSeries, KindFolder, KindVideo}
	}
	return nil
}

// narrowedLibraryTitles lists the titles of library l that the listing of
// ctx keeps, when its catalog lists several kinds of titles and the
// listing keeps only some (see mixedKinds and WithKinds), as Jellyfin
// counts and pages a library's items of the types asked for: the
// catalog's first WholeListing titles, or the library's maximum when
// lower, are read whole and described as a listing describes them (see
// shapeOthers), so that the total and the pages count the kept ones
// alone. A title whose description is not known in time has no kind yet
// and is left out, and so is the part of the catalog not read, such as
// what a restricted user's listing has not reached: the listing then
// tells that more may follow, as otherLibraryVideos does.
func (s *Service) narrowedLibraryTitles(ctx context.Context, v view, l library, src source, start, count int) (Page, error) {
	most := WholeListing
	if l.maxItems > 0 {
		most = min(most, l.maxItems)
	}
	metas, total, err := s.window(ctx, v, src, 0, most)
	if cutShort(err, len(metas)) {
		s.logger.Debug("A listing ends at a catalog page the addon could not give", "catalog", src.catalog.ID, "error", err)
	} else if err != nil {
		return Page{}, err
	}
	items := make([]Item, 0, len(metas))
	records := make([]record, 0, len(metas))
	for _, meta := range metas {
		if item, r, err := s.titleItem(l.addon, l.catalog, meta, l.item.ID, v.country); err == nil {
			items, records = append(items, item), append(records, r)
		}
	}
	unknown := s.shapeOthers(ctx, v, items, records)
	guessed := make([]bool, len(items))
	for _, i := range unknown {
		guessed[i] = true
	}
	kept := make([]Item, 0, len(items))
	for i, item := range items {
		if !guessed[i] && keepsKind(ctx, item.Kind) {
			kept = append(kept, item)
		}
	}
	result := slicePage(kept, start, count)
	if len(unknown) > 0 || total > len(metas) && len(metas) < most {
		result.More, result.Total = true, max(result.Total, start+len(result.Items)+1)
	}
	return result, s.save(ctx, records)
}

// withinMax bounds the count of a window starting at start to the first
// most items of a listing, 0 for no maximum.
func withinMax(start, count, most int) int {
	if most <= 0 {
		return count
	}
	return min(count, max(0, most-start))
}

// totalWithinMax bounds a listing's total to its first most items, 0 for no
// maximum.
func totalWithinMax(total, most int) int {
	if most <= 0 {
		return total
	}
	return min(total, most)
}

// page makes a Page of a window of children, out of total, which counts
// the children read so far when more may follow.
func page(items []Item, start, total int) Page {
	more := start+len(items) < total
	return Page{Items: items, Total: total, More: more, Partial: more}
}

// storedWindow reports whether window reads src from an IPTV source's
// stored lists, which it counts whole.
func (s *Service) storedWindow(v view, src source) bool {
	return src.addon.addon.IPTV() && !LiveCatalog(src.catalog.Type) && s.iptv != nil && !v.narrows() && len(v.hidden) == 0 && src.date == ""
}

// prefetchLimit bounds the listings read ahead at once.
const prefetchLimit = 2

// prefetch reads the next window of a listing ahead, in the background, so
// that the app's next page answers at once: read fills the pages kept. It
// reads none when prefetchLimit listings are being read ahead already,
// for a user whose listings wait for ratings, nor from an addon held back
// (see heldBack).
func (s *Service) prefetch(ctx context.Context, v view, addon installed, read func(context.Context)) {
	if !s.readAhead || v.restricted() || keptOnly(ctx) || whole(ctx) || own(addon.addon) {
		return
	}
	if s.heldBack(addon) {
		return
	}
	select {
	case s.prefetches <- struct{}{}:
	default:
		return
	}
	go func() {
		defer func() { <-s.prefetches }()
		// The listing ending does not stop the read, the server stopping
		// does (see detached).
		detached, done := s.detached(ctx)
		defer done()
		read(detached)
	}()
}

// heldBack reports whether reads ahead leave addon alone, as they would
// only ask it more: its last request failed, or its server asked to wait,
// for its catalog pages, or by refusing background work's requests for
// their rate, which leave its last request's state as it was (see
// stremio.Health), or by leaving its requests for streams unanswered.
func (s *Service) heldBack(addon installed) bool {
	if health, ok := s.client.Health(addon.addon.ManifestURL, addon.confined); ok && health.Failure != "" {
		return true
	}
	host := stremio.HostOf(addon.addon.ManifestURL)
	_, waits := s.catalogWaitLeft(host)
	return waits || s.pace.paused(host)
}

// titlesThroughKey marks the context of a listing of the titles under a
// folder, through the folders within it (see WithTitlesThrough).
type titlesThroughKey struct{}

// WithTitlesThrough marks a listing that asks for the titles under a
// folder at any depth, as Jellyfin lists the movies and series within a
// library's folders when asked recursively for them: a collection library
// then lists the titles of its collections rather than its collections
// (see collectionLibraryTitles). Other folders list as they do.
func WithTitlesThrough(ctx context.Context) context.Context {
	return context.WithValue(ctx, titlesThroughKey{}, true)
}

func titlesThrough(ctx context.Context) bool {
	marked, _ := ctx.Value(titlesThroughKey{}).(bool)
	return marked
}

// kindsKey marks the context of a listing that keeps only items of some
// kinds (see WithKinds).
type kindsKey struct{}

// WithKinds marks a listing that keeps only the items whose kind keeps
// reports, as a Jellyfin listing narrowed by item type: a library or a
// collection then reads only the catalogs whose titles it keeps, so that
// its pages and its total count those alone, and a collection library
// lists no collection when collections are not kept. The titles of a
// catalog are told by its type, movies or series (see listedKind); a
// library of a catalog of several kinds is read whole and narrowed (see
// narrowedLibraryTitles); other catalogs are read as before.
func WithKinds(ctx context.Context, keeps func(Kind) bool) context.Context {
	return context.WithValue(ctx, kindsKey{}, keeps)
}

// keepsKind reports whether a listing keeps items of kind: always, unless
// it was marked by WithKinds.
func keepsKind(ctx context.Context, kind Kind) bool {
	keeps, ok := ctx.Value(kindsKey{}).(func(Kind) bool)
	return !ok || keeps(kind)
}

// listedKind is the kind of the titles a catalog of a type lists, when its
// type tells it: movies or series. Other catalogs, such as anime ones, may
// list both.
func listedKind(catalogType string) (Kind, bool) {
	switch catalogType {
	case "movie", "anime.movie":
		return KindMovie, true
	case "series", "anime.series":
		return KindSeries, true
	}
	return "", false
}

// keptSources returns the sources whose titles the listing of ctx keeps
// (see WithKinds).
func keptSources(ctx context.Context, sources []source) []source {
	kept := make([]source, 0, len(sources))
	for _, src := range sources {
		if kind, ok := listedKind(src.catalog.Type); !ok || keepsKind(ctx, kind) {
			kept = append(kept, src)
		}
	}
	return kept
}

// collectionLibraryTitles lists the titles of a collection library's
// collections, those its catalog lists as src: the titles of the catalogs
// they group, and of those the collections within them group, merged one
// of each in turn, as a collection lists them (see collectionChildren),
// up to the library's maximum. A read that asks no addon and does not know
// every collection tells that more may follow.
func (s *Service) collectionLibraryTitles(ctx context.Context, v view, l library, src source, start, count int) (Page, error) {
	sources, unknown, err := s.groupedSources(ctx, v, l, src)
	if err != nil {
		return Page{}, err
	}
	sources = keptSources(ctx, sources)
	if len(sources) == 0 {
		return Page{More: unknown}, nil
	}
	titles, total, err := s.merged(ctx, v, sources, start, count)
	if err != nil {
		return Page{}, err
	}
	if unknown && total <= start+len(titles) {
		total = start + len(titles) + 1
	}
	var items []Item
	var records []record
	for _, title := range titles {
		item, r, err := title.title(s, l.item.ID, v.country)
		if err != nil {
			continue
		}
		items, records = append(items, item), append(records, r)
	}
	s.shapeOthers(ctx, v, items, records)
	result := page(items, start, totalWithinMax(total, l.maxItems))
	if result.More && !src.first {
		s.prefetch(ctx, v, l.addon, func(ctx context.Context) { _, _, _ = s.merged(ctx, v, sources, start+count, count) })
	}
	return result, s.save(ctx, records)
}

func (s *Service) collectionItem(addon accounts.ID, meta stremio.Meta, parent accounts.ID, confined bool, country string) (Item, record) {
	key := collectionKey(addon, meta.ID)
	item := Item{ID: itemID(key), Kind: KindCollection, ParentID: parent}
	s.fromMeta(&item, meta, country)
	preview := meta
	return item, record{ID: item.ID, Key: key, Kind: KindCollection, Addon: &addon, Parent: &parent, Meta: &preview, Confined: confined}
}

var errUnsupported = errors.New("unsupported title type")

// titleItem describes a title a catalog of entry lists, as an item under
// parent, rated as country rates it, with the record that finds it again
// through that catalog.
func (s *Service) titleItem(entry installed, catalog stremio.Catalog, meta stremio.Meta, parent accounts.ID, country string) (Item, record, error) {
	metaType := meta.Type
	if metaType == "" {
		metaType = catalog.Type
	}
	kind, ok := catalogTitleKind(entry, catalog, metaType)
	if !ok || meta.ID == "" {
		return Item{}, record{}, errUnsupported
	}
	meta.Type = metaType
	key := titleKey(kind, meta.ID)
	// Until its description tells (see shapeOthers), a title of the other
	// or channel type is a folder: one without videos lists itself. Shown
	// as movies and shows, it is a series (see showastitles.go).
	if otherType(metaType) && kind != KindSeries {
		kind = KindFolder
	}
	item := Item{ID: itemID(key), Kind: kind, ParentID: parent, Available: true}
	s.correctMeta(&meta, metaType)
	s.fromMeta(&item, meta, country)
	preview := meta
	addon := entry.addon.ID
	return item, record{ID: item.ID, Key: key, Kind: kind, Addon: &addon, CatalogType: catalog.Type, CatalogID: catalog.ID,
		Parent: &parent, Meta: &preview, Added: meta.Added, Confined: entry.confined}, nil
}

// collectionChildren lists an addon's collection: the titles of the
// catalogs it groups and of those the collections within it group, merged
// one of each in turn (see collectionSources), never those collections
// themselves, which apps would show as folders of folders. A collection
// that groups other collections, listed whole, is ordered by release date,
// as Jellyfin orders a collection: titles merged from several collections,
// a genre's movies and series or a franchise's sagas, have no other common
// order. A collection that only groups catalogs keeps their order, such as
// their titles' popularity.
func (s *Service) collectionChildren(ctx context.Context, v view, r record, start, count int, first bool) (Page, error) {
	if r.Addon == nil || r.Meta == nil {
		return Page{}, ErrNotFound
	}
	addon, ok := v.addon(*r.Addon)
	if !ok {
		return Page{}, ErrNotFound
	}
	meta, err := s.meta(ctx, addon, "collection", r.Meta.ID)
	if err != nil {
		return Page{}, err
	}
	if err := s.shownCollection(ctx, v, addon, r); err != nil {
		return Page{}, err
	}
	// A collection lists at most the items of the library it belongs to.
	most := s.collectionMax(ctx, v, r)
	count = withinMax(start, count, most)
	sources, nested := s.collectionSources(ctx, addon, meta, most, first)
	sources = keptSources(ctx, sources)
	if len(sources) == 0 {
		return Page{}, nil
	}
	titles, total, err := s.merged(ctx, v, sources, start, count)
	if err != nil {
		return Page{}, err
	}
	var items []Item
	var records []record
	for _, title := range titles {
		item, rec, err := title.title(s, r.ID, v.country)
		if err != nil {
			continue
		}
		items, records = append(items, item), append(records, rec)
	}
	s.shapeOthers(ctx, v, items, records)
	result := page(items, start, totalWithinMax(total, most))
	if nested && start == 0 && !result.More {
		slices.SortStableFunc(result.Items, func(a, b Item) int { return releaseOf(a).Compare(releaseOf(b)) })
	}
	if result.More && !first {
		s.prefetch(ctx, v, addon, func(ctx context.Context) { _, _, _ = s.merged(ctx, v, sources, start+count, count) })
	}
	return result, s.save(ctx, records)
}

// releaseOf is when a title came out, as Jellyfin orders a collection: its
// premiere date, else the start of its year; the earliest for neither.
func releaseOf(item Item) time.Time {
	switch {
	case item.PremiereDate != nil:
		return *item.PremiereDate
	case item.ProductionYear > 0:
		return time.Date(item.ProductionYear, time.January, 1, 0, 0, 0, 0, time.UTC)
	}
	return time.Time{}
}

// collectionSources lists, each once, the catalogs an addon's collection
// groups, then those the collections within it group, following them up to
// maxNesting deep, and tells whether it followed any. first reads each
// catalog's first page only. A collection within that cannot be described
// is left out; descriptions are cached.
func (s *Service) collectionSources(ctx context.Context, addon installed, meta stremio.Meta, most int, first bool) (sources []source, nested bool) {
	seen := map[catalogKey]bool{}
	described := map[string]bool{meta.ID: true}
	level := []stremio.Meta{meta}
	for depth := 0; len(level) > 0 && depth < maxNesting; depth++ {
		var within []string
		for _, m := range level {
			if m.Collection == nil {
				continue
			}
			for _, ref := range m.Collection.Sources {
				key := catalogKey{addon.addon.ID, ref.Type, ref.CatalogID, ref.Genre}
				if catalog, ok := addon.addon.Manifest.Catalog(ref.Type, ref.CatalogID); ok && !seen[key] {
					seen[key] = true
					sources = append(sources, source{addon: addon, catalog: catalog, genre: ref.Genre, first: first, max: most})
				}
			}
			for _, sub := range m.Collection.Items {
				if sub.ID != "" && !described[sub.ID] {
					described[sub.ID] = true
					within = append(within, sub.ID)
				}
			}
		}
		nested = nested || len(within) > 0
		level = make([]stremio.Meta, len(within))
		var group errgroup.Group
		group.SetLimit(metaFetches)
		for i, id := range within {
			group.Go(func() error {
				// A generated image's titles take the descriptions kept
				// (see collectionCandidates).
				if descriptionsKept(ctx) {
					level[i], _ = s.keptDescription(ctx, addon, metaKey{addon.addon.ID, "collection", id}, inDatabase)
					return nil
				}
				m, err := s.meta(ctx, addon, "collection", id)
				if err != nil && ctx.Err() == nil {
					s.logger.Debug("A collection could not be described", "collection", id, "error", err)
				}
				level[i] = m
				return nil
			})
		}
		_ = group.Wait()
	}
	return sources, nested
}

// collectionMax is the most items a collection lists: the maximum of the
// library it was listed in, through the collections it was listed in, 0
// for none.
func (s *Service) collectionMax(ctx context.Context, v view, r record) int {
	parent := r.Parent
	for depth := 0; parent != nil && depth <= maxNesting; depth++ {
		if l, ok := v.library(*parent); ok {
			return l.maxItems
		}
		up, err := s.load(ctx, *parent)
		if err != nil || up.Kind != KindCollection {
			return 0
		}
		parent = up.Parent
	}
	return 0
}

const (
	// WholeListing is how many items a listing of a library or a
	// collection that asks for no limit gets at most, as jellyfin-web's
	// collection pages ask for every title in one request.
	WholeListing = 500
	// wholeListingWait bounds how long such a listing waits for addons,
	// and keptListingWait how long one does when what earlier listings
	// kept fills a listing of count (see Whole).
	wholeListingWait = 3 * time.Second
	keptListingWait  = time.Second
)

// SetWholeWaitBound replaces, before the service is used, what bounds a
// whole listing's wait for addons, wholeListingWait or keptListingWait
// given (see upTo): context.WithTimeout, which the server keeps. A test
// that lists a library whole gives one that does not end it, so that the
// listing waits for every page however long a busy machine takes.
func (s *Service) SetWholeWaitBound(bound func(ctx context.Context, wait time.Duration) (context.Context, context.CancelFunc)) {
	s.wholeBound = bound
}

// wholeKey marks the context of a whole listing, which reads no page
// ahead: apps ask for no next page.
type wholeKey struct{}

func whole(ctx context.Context) bool {
	marked, _ := ctx.Value(wholeKey{}).(bool)
	return marked
}

// Whole lists the children of parent from start for a listing that asks
// for no limit, as a listing of count does but for a library or a
// collection: up to WholeListing items, or the library's maximum when
// lower (see listingLimit). Catalogs are read a page at a time, and such a
// listing may take many pages. What earlier listings kept answers at once
// when it holds the whole listing. Otherwise the listing waits for addons
// at most wholeListingWait, or keptListingWait when what was kept fills a
// listing of count, then lists what was read and kept by then; when
// nothing came in time, the first page of each catalog, waited for as a
// home row waits for it. What it did not wait for is read on in the
// background, to the end, for the next listing (see readRest).
func (s *Service) Whole(ctx context.Context, user accounts.User, parent accounts.ID, start, count int, genre string) (Page, error) {
	most, atOnce, err := s.listingLimit(ctx, user, parent)
	if err != nil {
		return Page{}, err
	}
	return s.upTo(ctx, user, parent, start, count, most, atOnce, genre)
}

// RandomPool is how many of a library's first titles a listing of them
// at random draws among, at the least (see DrawPool).
const RandomPool = 100

// DrawPool lists the titles a listing of the titles of library parent at
// random draws among: its first pool, at most WholeListing and the
// library's maximum, as a whole listing reads them (see Whole), and so
// with what the user may see only. A collection library gives the titles
// of its collections, as its listings of titles do (see WithTitlesThrough).
// ok is false when parent is not one of the user's libraries, such as a
// smart list, which keeps its own order.
func (s *Service) DrawPool(ctx context.Context, user accounts.User, parent accounts.ID, count, pool int, genre string) (page Page, ok bool, err error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return Page{}, false, err
	}
	l, ok := v.library(parent)
	if !ok {
		return Page{}, false, nil
	}
	most := min(max(pool, RandomPool), WholeListing)
	if l.maxItems > 0 {
		most = min(most, l.maxItems)
	}
	page, err = s.upTo(ctx, user, parent, 0, min(count, most), most, false, genre)
	return page, true, err
}

// StoredNamePool bounds the titles of a library whose titles Polyfin
// stores that a listing of them by name sorts: every one, up to this.
const StoredNamePool = 50000

// NamePool lists the titles of library parent that a listing of them by
// name sorts, when Polyfin stores them (see stored): every one, up to
// StoredNamePool and the library's maximum, read from the database, with
// what the user may see only. bound is how many it read at most, so that
// a page of fewer, and not More, holds every title it sorts. stored is
// false for a library whose catalog an addon pages through, which is not
// read: a listing by name keeps its catalog's order, as Jellyfin apps
// see it. ok is false when parent is not one of the user's libraries.
func (s *Service) NamePool(ctx context.Context, user accounts.User, parent accounts.ID, genre string) (page Page, bound int, stored, ok bool,
	err error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return Page{}, 0, false, false, err
	}
	l, ok := v.library(parent)
	if !ok || !l.stored() {
		return Page{}, 0, false, ok, nil
	}
	bound = StoredNamePool
	if l.maxItems > 0 {
		bound = min(bound, l.maxItems)
	}
	page, err = s.Children(ctx, user, parent, 0, bound, genre)
	return page, bound, true, true, err
}

// stored reports whether Polyfin stores the library's titles, so that it
// lists them all without asking an addon: an IPTV source's movies or
// series, or a local folder's videos. A library of collections, and a
// music library, are not.
func (l library) stored() bool {
	a := l.addon.addon
	return l.catalog.Type != "collection" && !a.HasMusic() && (a.IPTV() && !LiveCatalog(l.catalog.Type) || a.Local())
}

// upTo lists the children of parent from start for a listing of count as
// Whole does, reading up to most of them; atOnce lists them without
// waiting for addons, for parents that read no catalog.
func (s *Service) upTo(ctx context.Context, user accounts.User, parent accounts.ID, start, count, most int, atOnce bool, genre string) (Page, error) {
	// Other folders list a page, and a library's maximum bounds its own
	// listings (see withinMax).
	if most <= count {
		return s.Children(ctx, user, parent, start, count, genre)
	}
	// The Replay view and its folders read no catalog: they are listed
	// whole at once.
	if atOnce {
		return s.Children(ctx, user, parent, start, most, genre)
	}
	// From the start, a kept listing that wants no more is the whole
	// listing; from an index, it may only know less than the index.
	known, err := s.Children(withKeptOnly(ctx), user, parent, start, most, genre)
	if err == nil && !known.More && start == 0 {
		return known, nil
	}
	wait := s.wholeWait
	if err == nil && len(known.Items) >= count {
		wait = s.keptWait
	}
	waiting, cancel := s.wholeBound(context.WithValue(ctx, wholeKey{}, true), wait)
	page, err := s.Children(waiting, user, parent, start, most, genre)
	late := waiting.Err() != nil
	cancel()
	// A late listing may have left out what it did not wait for: a
	// collection's catalogs that had not answered.
	if err == nil && !late {
		return page, nil
	}
	if ctx.Err() != nil {
		return Page{}, ctx.Err()
	}
	known, err = s.Children(withKeptOnly(ctx), user, parent, start, most, genre)
	if err != nil || len(known.Items) == 0 {
		known, err = s.children(ctx, user, parent, start, count, genre, true)
		if err != nil {
			return Page{}, err
		}
		known.Items = s.overridden(known.Items)
	}
	if known.More {
		s.readRest(ctx, user, parent, start, most, genre)
	}
	return known, nil
}

// readRest reads a whole listing of parent, up to most, in the
// background, as prefetch reads a listing's next window and on the same
// terms, so that the next whole listing finds all of it kept (see Whole).
func (s *Service) readRest(ctx context.Context, user accounts.User, parent accounts.ID, start, most int, genre string) {
	v, err := s.view(ctx, user)
	if err != nil {
		return
	}
	addon, ok := s.listedAddon(ctx, v, parent)
	if !ok {
		return
	}
	s.prefetch(ctx, v, addon, func(ctx context.Context) {
		_, _ = s.Children(context.WithValue(ctx, wholeKey{}, true), user, parent, start, most, genre)
	})
}

// listedAddon returns the addon whose catalogs list parent: a library's,
// or a collection's. A season names the addon that described its series,
// whose catalogs do not list it.
func (s *Service) listedAddon(ctx context.Context, v view, parent accounts.ID) (installed, bool) {
	if l, ok := v.library(parent); ok {
		return l.addon, true
	}
	r, err := s.load(ctx, parent)
	if err != nil || r.Addon == nil || r.Kind == KindSeason {
		return installed{}, false
	}
	return v.addon(*r.Addon)
}

// listingLimit is how many items a listing of parent that asks for no
// limit gets: WholeListing, or the maximum of the library the library or
// collection parent belongs to when lower; 0 for any other parent but the
// Replay view and its folders and the smart lists, which get WholeListing,
// a smart list's maximum when lower, atOnce set: a smart list bounds its
// own wait (see smartRead).
func (s *Service) listingLimit(ctx context.Context, user accounts.User, parent accounts.ID) (most int, atOnce bool, err error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return 0, false, err
	}
	if l, ok := v.library(parent); ok {
		most = l.maxItems
	} else if parent == ReplayViewID {
		return WholeListing, true, nil
	} else if l, ok := v.smartList(parent); ok {
		if l.list.MaxItems > 0 {
			return min(l.list.MaxItems, WholeListing), true, nil
		}
		return WholeListing, true, nil
	} else {
		r, err := s.load(ctx, parent)
		if errors.Is(err, ErrNotFound) {
			return 0, false, nil
		}
		if err != nil {
			return 0, false, err
		}
		switch r.Kind {
		case KindCollection:
			most = s.collectionMax(ctx, v, r)
		case KindReplayFolder:
			return WholeListing, true, nil
		default:
			return 0, false, nil
		}
	}
	if most > 0 && most < WholeListing {
		return most, false, nil
	}
	return WholeListing, false, nil
}

// fetchMeta asks an addon, an IPTV source or a local folder for its
// description of a title. Background work's requests to an addon are
// paced (see request).
func (s *Service) fetchMeta(ctx context.Context, addon installed, metaType, id string) (stremio.Meta, error) {
	switch {
	case addon.addon.Stremio():
		meta, err := request(ctx, s, addon.addon, paceMetas, func(ctx context.Context) (stremio.Meta, error) {
			return s.client.Meta(ctx, addon.addon.ManifestURL, metaType, id, addon.confined)
		})
		withoutGenerated(&meta)
		// The check of an identifier not checked yet is queued once the
		// description is kept (see keepMeta).
		s.correctMeta(&meta, metaType)
		return meta, failedAt(addon, "", err)
	case addon.addon.Local():
		if s.local == nil {
			return stremio.Meta{}, stremio.ErrNotFound
		}
		return s.local.Meta(ctx, addon.addon.ID, id)
	case s.iptv == nil:
		return stremio.Meta{}, stremio.ErrNotFound
	}
	return s.iptv.Meta(ctx, addon.addon.ID, id)
}

// titleMeta finds the complete description of a title among the user's
// addons, starting with the one that listed it (see describe).
func (s *Service) titleMeta(ctx context.Context, v view, r record) (stremio.Meta, bool) {
	return s.describe(ctx, v, r, false)
}

// describe finds the complete description of a title among the user's
// addons, the server's only when shared is set, in the order describers
// gives. A description from one of the server's addons gives the rating
// kept for the title.
func (s *Service) describe(ctx context.Context, v view, r record, shared bool) (stremio.Meta, bool) {
	meta, _, _, ok := s.describeBy(ctx, v, r, shared)
	return meta, ok
}

// describeBy is describe, which also returns the addon that described the
// title and the one whose description completed it, if any (see
// completed).
func (s *Service) describeBy(ctx context.Context, v view, r record, shared bool) (meta stremio.Meta, by, completedBy installed, ok bool) {
	for _, candidate := range describers(v, r, shared) {
		kept, err := s.keptMeta(ctx, candidate, r.Meta.Type, r.Meta.ID)
		if err == nil {
			meta, completedBy = s.completed(ctx, v, r, candidate, kept, shared)
			return meta, candidate, completedBy, true
		}
		if !notOwn(candidate, err) {
			s.logger.Debug("An addon could not describe a title", "addon", candidate.addon.LogName(), "error", err)
		}
	}
	return stremio.Meta{}, installed{}, installed{}, false
}

// notOwn reports whether err tells that a local folder or an IPTV source
// does not have a title: asked after every addon that may describe it, as
// they describe only their own titles, they do not know most titles, which
// is not worth a log record each time a title opens.
func notOwn(candidate installed, err error) bool {
	return own(candidate.addon) && errors.Is(err, stremio.ErrNotFound)
}

// completed is the description of r that candidate gave, completed as
// describeBy returns it, an IPTV source's with the details of the
// descriptions kept, a series' with the episodes local folders hold that
// it does not list (see withFileEpisodes), a title shown as a series with
// its videos numbered (see shownMeta); one from one of the server's
// addons gives the rating kept for the title. It also returns the addon
// whose description completed an IPTV source's, if any (see enrichBy).
func (s *Service) completed(ctx context.Context, v view, r record, candidate installed, kept fetched[stremio.Meta], shared bool) (stremio.Meta, installed) {
	meta := kept.value
	var by installed
	if candidate.addon.IPTV() {
		how := inDatabase
		if iptv.IsOpening(ctx) {
			how = fromAddons
		}
		meta, by, _ = s.enrichBy(ctx, v, candidate, meta, shared, how)
	}
	if candidate.shared && !candidate.addon.Local() {
		s.learnTraits(ctx, r, meta, kept.at, v.country)
	}
	return shownMeta(r, s.withFileEpisodes(ctx, v, r, candidate, meta)), by
}

// describers lists the user's addons, the server's only when shared is
// set, that may describe a title, in the order they are asked: the one
// that listed it first. A local folder comes last, whoever listed the
// title: it describes its titles from what their files tell, for when no
// addon does. An addon given a language is none of them, even when it
// listed the title: it describes titles in its language only, for its
// language's users, unless no addon without a language describes the
// title; then those given a language are, the user's language's first
// (see languages.go).
func describers(v view, r record, shared bool) []installed {
	if r.Meta == nil {
		return nil
	}
	standIn := v.standIn(r.Meta.Type, r.Meta.ID, shared)
	var candidates []installed
	for _, candidate := range v.addons {
		if (!shared || candidate.shared) && (standIn || !translator(candidate)) && serves(candidate, "meta", r.Meta.Type, r.Meta.ID) {
			candidates = append(candidates, candidate)
		}
	}
	if r.Addon != nil {
		slices.SortStableFunc(candidates, func(a, b installed) int {
			switch {
			case a.addon.ID == *r.Addon:
				return -1
			case b.addon.ID == *r.Addon:
				return 1
			}
			return 0
		})
	}
	if standIn {
		v.inLanguageOrder(candidates)
	}
	slices.SortStableFunc(candidates, func(a, b installed) int {
		switch {
		case a.addon.Local() == b.addon.Local():
			return 0
		case b.addon.Local():
			return -1
		}
		return 1
	})
	return candidates
}

// describedMeta returns the complete description describe gives of a
// title, as far as it is known without asking any addon: that of the
// first of describers whose description is kept, in memory, or in the
// database too when how is inDatabase, wherever the title was listed. A
// local folder or an IPTV source describes its titles from its database,
// kept nowhere: the one that listed the title gives what its enrichment
// adds from the kept descriptions to its listing, if anything; another
// local folder gives nothing. It returns the addon that described the
// title. how is inMemory or inDatabase: describedMeta never asks an addon.
func (s *Service) describedMeta(ctx context.Context, v view, r record, shared bool, how reach) (stremio.Meta, installed, bool) {
	meta, by, ok := s.keptDescribed(ctx, v, r, shared, how)
	if ok && !own(by.addon) {
		meta = shownMeta(r, s.withFileEpisodes(ctx, v, r, by, meta))
	}
	return meta, by, ok
}

// keptDescribed is describedMeta without the episodes local folders hold
// and the numbers of the videos of a title shown as a series, which only
// change its videos: the description its trailers are read from (see
// ExtrasOfListed), without reading local folders.
func (s *Service) keptDescribed(ctx context.Context, v view, r record, shared bool, how reach) (stremio.Meta, installed, bool) {
	for _, candidate := range describers(v, r, shared) {
		switch {
		case !own(candidate.addon):
			if meta, ok := s.keptDescription(ctx, candidate, metaKey{candidate.addon.ID, r.Meta.Type, r.Meta.ID}, how); ok {
				return meta, candidate, true
			}
		case r.Addon != nil && candidate.addon.ID == *r.Addon:
			if candidate.addon.IPTV() {
				if meta, ok := s.enrich(ctx, v, candidate, *r.Meta, shared, how); ok {
					return meta, candidate, true
				}
			}
			return stremio.Meta{}, installed{}, false
		}
	}
	return stremio.Meta{}, installed{}, false
}

// withDescribedFacts lays over the movies and series items lists, which
// records found, the facts their item page takes from their description
// (see withFacts): their provider identifiers, status and end date, so
// that a listing or a search tells what the page does. Only descriptions
// kept in memory count, as describedMeta finds them with inMemory, its
// local folders' episodes aside: it asks no addon and reads no database.
func (s *Service) withDescribedFacts(v view, items []Item, records []record) {
	for i := range records {
		r := records[i]
		if r.Meta == nil || items[i].Kind != KindMovie && items[i].Kind != KindSeries {
			continue
		}
		for _, candidate := range describers(v, r, false) {
			if own(candidate.addon) {
				if r.Addon != nil && candidate.addon.ID == *r.Addon {
					break
				}
				continue
			}
			if kept, ok := s.metas.Get(metaKey{candidate.addon.ID, r.Meta.Type, r.Meta.ID}); ok {
				_, last := parseYears(string(kept.value.ReleaseInfo))
				s.withFacts(&items[i], kept.value, last)
				break
			}
		}
	}
}

// TitleMeta returns the description the server's addons give of a title by
// its Stremio type and identifier, from the first of them that describes
// it, Polyfin's own sources left out: local folders name the files linked
// to a title after it.
func (s *Service) TitleMeta(ctx context.Context, metaType, id string) (stremio.Meta, bool) {
	// A view without a user is the server's addons'.
	v, err := s.view(ctx, accounts.User{})
	if err != nil {
		return stremio.Meta{}, false
	}
	return s.serverMeta(ctx, v, metaType, id)
}

// serverMeta returns the description the addons of v, the server's view,
// give of a title, as TitleMeta does: those without a language, else
// those given one (see standIn).
func (s *Service) serverMeta(ctx context.Context, v view, metaType, id string) (stremio.Meta, bool) {
	for _, candidate := range v.addons {
		if own(candidate.addon) || !v.factual(candidate, metaType, id, false) || !serves(candidate, "meta", metaType, id) {
			continue
		}
		if kept, err := s.keptMeta(ctx, candidate, metaType, id); err == nil {
			return kept.value, true
		}
	}
	return stremio.Meta{}, false
}

// Item describes one item. Titles are completed with their addon's full
// metadata when available. A movie waiting for its digital release has
// the day it is out at home as its premiere date, and first in its
// overview (see releases.go).
func (s *Service) Item(ctx context.Context, user accounts.User, id accounts.ID) (Item, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return Item{}, err
	}
	item, err := s.item(ctx, v, id)
	if err != nil {
		return Item{}, err
	}
	item = s.overriddenItem(item)
	if item.Kind == KindMovie {
		day, held, err := s.upcoming(ctx, v, id)
		if err != nil {
			return Item{}, err
		}
		if held && !day.IsZero() {
			item.PremiereDate = &day
			homeReleaseNote(&item, v.words, day)
		}
	}
	return item, nil
}

// Original describes one item as its addon and MDBList do, without what
// administrators changed of it: what their edits are made against (see
// SaveOverrides).
func (s *Service) Original(ctx context.Context, user accounts.User, id accounts.ID) (Item, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return Item{}, err
	}
	item, err := s.item(ctx, v, id)
	if err != nil {
		return Item{}, err
	}
	return s.rated(item), nil
}

// Items describes the items of ids the user can reach, in order. Items
// that no longer exist, or whose addon fails to describe them, are left
// out, and so are home videos no folder holds now (see goneVideos): their
// users' data stays, for when the video is found again.
func (s *Service) Items(ctx context.Context, user accounts.User, ids []accounts.ID) ([]Item, error) {
	return s.ItemsOf(ctx, user, ids, nil)
}

// ItemsOf is Items for the items of the given kinds only, any kind when
// kinds is nil: the others are left out before anything is described.
func (s *Service) ItemsOf(ctx context.Context, user accounts.User, ids []accounts.ID, kinds []Kind) ([]Item, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	items, err := s.itemsOf(ctx, v, ids, kinds)
	return s.overridden(items), err
}

// SubscriptionChangedItems projects a notification onto the verified
// source's already known native records. It never lets an alias become
// a playback route, nor manufactures an ID for an unproven counterpart.
func (s *Service) SubscriptionChangedItems(ctx context.Context, user accounts.User, changed []accounts.ID) ([]Item, error) {
	source, ok := accounts.SubscriptionSource(ctx, user.ID)
	if !ok || len(changed) == 0 {
		return nil, nil
	}
	catalogue, err := s.subscriptionCatalogue()
	if err != nil {
		return nil, err
	}
	ready, _, err := catalogue.SubscriptionCatalogueReady(ctx, user, source)
	if err != nil || !ready {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT i.id FROM items i WHERE
		split_part(i.key,'|',2) LIKE $3
		AND (i.id=ANY($2) OR EXISTS (
			SELECT 1 FROM vivoapk_personal_aliases a
			WHERE a.user_id=$1 AND a.original_item_id=ANY($2)
			AND (a.item_id=i.id OR a.series_id=i.id OR a.season_id=i.id)
		)) ORDER BY array_position($2::uuid[],i.id) NULLS LAST,i.id`,
		user.ID, changed, iptv.IDPrefix+source.String()+":%")
	if err != nil {
		return nil, err
	}
	ids := make([]accounts.ID, 0, len(changed))
	for rows.Next() {
		var id accounts.ID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return s.ItemsOf(ctx, user, ids, nil)
}

// itemsOf is ItemsOf in v, without administrators' edits.
func (s *Service) itemsOf(ctx context.Context, v view, ids []accounts.ID, kinds []Kind) ([]Item, error) {
	// The items show the user's language as far as it is kept, as
	// listings do (see shown).
	ctx = withListing(ctx)
	// The records are read together; libraries and identifiers without
	// one are described one by one.
	records, err := s.loadAll(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[accounts.ID]record, len(records))
	for _, r := range records {
		byID[r.ID] = r
	}
	gone, err := s.goneVideos(ctx, records)
	if err != nil {
		return nil, err
	}
	// Seasons and episodes are described from their series, and tracks
	// show their albums' artwork, read together rather than one by one.
	if ctx, err = s.withPreloaded(ctx, unloadedParents(ctx, records)); err != nil {
		return nil, err
	}
	found := make([]*Item, len(ids))
	// credited are the titles whose people are left to titlesFromTMDB.
	credited := make([]bool, len(ids))
	var g errgroup.Group
	g.SetLimit(8)
	for i, id := range ids {
		r, recorded := byID[id]
		_, isLibrary := v.library(id)
		switch {
		case gone[id]:
			continue
		case kinds == nil:
		case isLibrary && !slices.Contains(kinds, KindLibrary), recorded && !isLibrary && !slices.Contains(kinds, r.Kind):
			continue
		}
		g.Go(func() error {
			var item Item
			var err error
			if recorded && !isLibrary {
				item, credited[i], err = s.describedUncredited(ctx, v, r)
			} else {
				item, err = s.item(ctx, v, id)
			}
			if err != nil {
				if !errors.Is(err, ErrNotFound) {
					s.logger.Debug("An item could not be described", "item", id, "error", err)
				}
				return nil
			}
			if kinds == nil || slices.Contains(kinds, item.Kind) {
				found[i] = &item
			}
			return nil
		})
	}
	_ = g.Wait()
	var titles []*Item
	for i, item := range found {
		if item != nil && credited[i] {
			titles = append(titles, item)
		}
	}
	s.titlesFromTMDB(ctx, titles)
	s.localLengths(ctx, titles)
	items := make([]Item, 0, len(ids))
	for _, item := range found {
		if item != nil {
			items = append(items, *item)
		}
	}
	return items, nil
}

// unloadedParents returns the series of the seasons and episodes of
// records, and the albums of their tracks, each once, but those already
// read ahead in ctx, and albums among records: an album described with
// its songs may be stored anew as it is (see musicDetails), which a row
// read ahead would hide.
func unloadedParents(ctx context.Context, records []record) []accounts.ID {
	var parents []accounts.ID
	seen := map[accounts.ID]bool{}
	listed := make(map[accounts.ID]bool, len(records))
	for _, r := range records {
		listed[r.ID] = true
	}
	for _, r := range records {
		var id accounts.ID
		switch {
		case r.Kind == KindSeason || r.Kind == KindEpisode:
			id = r.seriesItemID()
		case AudioKind(r.Kind) && r.Music != nil && r.Addon != nil:
			ref := r.Music.albumRef(*r.Addon)
			if ref == "" || listed[itemID(ref)] {
				continue
			}
			id = itemID(ref)
		default:
			continue
		}
		if !seen[id] && !isPreloaded(ctx, id) {
			seen[id] = true
			parents = append(parents, id)
		}
	}
	return parents
}

// goneVideos are the items of records that are home videos no folder
// holds now: deleted, or their folder holding something else. Within 30
// days, a video found again is the same title (see localfiles.recognize).
// So are the plain videos no folder lists now, matched or gone, with
// their seasons and episodes: what users did with them went to the title
// they were matched to (see localfiles.follow).
func (s *Service) goneVideos(ctx context.Context, records []record) (map[accounts.ID]bool, error) {
	var videos []string
	held := func(r record) (string, bool) {
		if r.homeVideo() {
			return r.Meta.ID, true
		}
		return r.plainVideo()
	}
	for _, r := range records {
		if id, ok := held(r); ok {
			videos = append(videos, id)
		}
	}
	if len(videos) == 0 {
		return nil, nil
	}
	holding := map[string]bool{}
	if s.local != nil {
		var err error
		if holding, err = s.local.HeldVideos(ctx, videos); err != nil {
			return nil, err
		}
	}
	gone := map[accounts.ID]bool{}
	for _, r := range records {
		if id, ok := held(r); ok && !holding[id] {
			gone[r.ID] = true
		}
	}
	return gone, nil
}

func (s *Service) item(ctx context.Context, v view, id accounts.ID) (Item, error) {
	if l, ok := v.library(id); ok {
		item := l.item
		switch {
		case l.image == addons.LibraryImageAutomatic && !v.restricted():
			image := s.automaticImage(ctx, l.catalogSource(), func() string {
				r, err := s.load(ctx, id)
				if err != nil {
					return ""
				}
				return r.Poster
			})
			if image.url != "" {
				item.Images.Primary, item.WidePrimary = image.url, image.wide
			}
		case l.image == addons.LibraryImageGenerated:
			if image, shown := s.libraryImage(ctx, v, l); shown && image != "" {
				item.Images.Primary, item.WidePrimary = image, true
			}
		}
		return item, nil
	}
	if l, ok := v.smartList(id); ok {
		if err := s.shownSmartList(ctx, v, l); err != nil {
			return Item{}, err
		}
		items := []Item{l.item}
		if l.item.Kind == KindLibrary {
			s.withSmartLibraryImage(ctx, v, l, &items[0])
		}
		s.smartCollectionImages(ctx, v, items)
		return items[0], nil
	}
	if id == ReplayViewID {
		return s.replayView(ctx, v)
	}
	r, err := s.loadListed(ctx, v, id)
	if errors.Is(err, ErrNotFound) {
		if extra, err := s.extra(ctx, v, id); !errors.Is(err, ErrNotFound) {
			return extra, err
		}
		if channel, ok, err := s.unlistedVirtualChannel(ctx, v, id); ok || err != nil {
			return channel, err
		}
		if s.channelsOnly {
			return Item{}, ErrNotFound
		}
		if program, ok, err := s.findVirtualProgram(ctx, v, id); ok || err != nil {
			return program, err
		}
		return s.unsavedProgram(ctx, v, id)
	}
	if err != nil {
		return Item{}, err
	}
	// A plain video matched or gone is no more: its title has its users'
	// data (see goneVideos).
	if _, plain := r.plainVideo(); plain {
		gone, err := s.goneVideos(ctx, []record{r})
		if err != nil {
			return Item{}, err
		}
		if gone[r.ID] {
			return Item{}, ErrNotFound
		}
	}
	return s.described(ctx, v, r)
}

// described describes the item Polyfin recorded as r.
func (s *Service) described(ctx context.Context, v view, r record) (Item, error) {
	id := r.ID
	switch r.Kind {
	case KindCollection:
		if r.Meta == nil || r.Addon == nil {
			return Item{}, ErrNotFound
		}
		addon, ok := v.addon(*r.Addon)
		if !ok {
			return Item{}, ErrNotFound
		}
		if err := s.shownCollection(ctx, v, addon, r); err != nil {
			return Item{}, err
		}
		item := Item{ID: id, Kind: KindCollection, ParentID: deref(r.Parent)}
		s.fromMeta(&item, *r.Meta, v.country)
		items := []Item{item}
		s.addGenerated(ctx, v, items, []record{r})
		return items[0], nil
	case KindMovie, KindSeries, KindVideo, KindFolder:
		item, uncredited, err := s.describedTitle(ctx, v, r)
		if uncredited {
			s.titlesFromTMDB(ctx, []*Item{&item})
			s.localLengths(ctx, []*Item{&item})
		}
		return item, err
	case KindSeason, KindEpisode:
		series, meta, full, err := s.series(ctx, v, r.seriesItemID())
		if err != nil {
			return Item{}, err
		}
		switch {
		case r.Group != "":
			// A season of an episode order is one while the series shows
			// in it.
			if layout := s.layoutOf(ctx, series.ID, full, v.words); layout != nil && layout.group == r.Group {
				if season, ok := layout.season(id); ok {
					return layout.seasonItem(season, series, meta, videosByID(meta), s.now()), nil
				}
			}
		case r.Kind == KindSeason:
			for _, season := range seasons(series, meta, seasonPosters(meta), v.words, s.now()) {
				if season.ID == id {
					return season, nil
				}
			}
		default:
			for _, episode := range episodes(series, meta, seasonPosters(meta), nil, v.words, s.now()) {
				if episode.ID == id {
					found := []Item{episode}
					s.episodeLengthsOf(ctx, meta.ID, found)
					episode = found[0]
					if layout := s.layoutOf(ctx, series.ID, full, v.words); layout != nil {
						layout.place(&episode)
					}
					return episode, nil
				}
			}
		}
		return Item{}, ErrNotFound
	case KindPerson:
		if same, ok := r.sameAs(); ok {
			var err error
			if r, err = s.load(ctx, same); err != nil || r.Kind != KindPerson {
				return Item{}, ErrNotFound
			}
		}
		if _, err := s.credited(ctx, v, r); err != nil {
			return Item{}, err
		}
		return personItem(r.ID, r, v.peopleLanguage, s.now()), nil
	case KindChannel:
		return s.channel(ctx, v, r)
	case KindProgram:
		return s.program(ctx, v, r)
	case KindReplayFolder:
		return s.replayFolderItem(ctx, v, r)
	case KindReplay:
		return s.replayProgramme(ctx, v, r)
	case KindArtist, KindAlbum, KindTrack, KindAudiobook, KindMusicPlaylist:
		return s.musicDetails(ctx, v, r)
	default:
		return Item{}, ErrNotFound
	}
}

// describedUncredited is described, but for the people of a movie or a
// series, which it leaves to titlesFromTMDB: it reports
// whether it did.
func (s *Service) describedUncredited(ctx context.Context, v view, r record) (Item, bool, error) {
	switch r.Kind {
	case KindMovie, KindSeries, KindVideo, KindFolder:
		return s.describedTitle(ctx, v, r)
	}
	item, err := s.described(ctx, v, r)
	return item, false, err
}

// describedTitle describes the title Polyfin recorded as r, a movie, a
// series, a video or a folder, as described does, but for its people as
// TMDB credits them, which it leaves to titlesFromTMDB: it reports whether
// it did.
func (s *Service) describedTitle(ctx context.Context, v view, r record) (Item, bool, error) {
	id := r.ID
	// A title only an addon the user does not use knows is no title of
	// theirs, nor one its library no longer shows so.
	if s.withholdsHolder(ctx, v, r) || v.misplaced(r) {
		return Item{}, false, ErrNotFound
	}
	if r.folderVideo() {
		item, err := s.folderVideoItem(ctx, v, r)
		return item, false, err
	}
	if r.Meta == nil {
		return Item{}, false, ErrNotFound
	}
	meta := *r.Meta
	full, described := s.titleMeta(ctx, v, r)
	if described {
		meta = full
	}
	// An IPTV title that became a version of another is that title now:
	// lists of what users did, such as favorites, show it once, under the
	// other's item (see RelinkedTitle).
	if !described && r.Addon != nil && s.iptv != nil && strings.HasPrefix(meta.ID, iptv.IDPrefix) {
		if grouped, err := s.iptv.Grouped(ctx, *r.Addon, meta.ID); err != nil {
			return Item{}, false, err
		} else if grouped != "" {
			return Item{}, false, ErrNotFound
		}
	}
	// The preview of a title another user's own addon holds is that
	// user's: a title none of this user's addons describes is then none
	// of theirs. Their own addon, even one they do not use now, shows
	// them nothing of anyone else; an administrator edits every item.
	if !described && r.Addon != nil && v.others[*r.Addon] {
		return Item{}, false, ErrNotFound
	}
	// A restricted user's addons are the server's (see view): the
	// description gives the rating and genres.
	t := describedTraits(meta, v.country)
	if !described {
		t, _ = s.knownTraits(ctx, v, r)
	}
	// Jellyfin answers a title the user may not see as one that does not
	// exist.
	kind := r.Kind
	switch {
	case described && r.otherTitle():
		kind = otherKind(meta)
	case described && r.shownTitle():
		kind = shownKind(meta)
		// A title shown as a movie plays as one (see target).
		if kind != r.Kind {
			r.Kind = kind
			if err := s.save(ctx, []record{r}); err != nil {
				s.logger.Debug("The kind of a title could not be recorded", "title", r.Meta.ID, "error", err)
			}
		}
	}
	if !v.allows(kind, s.overriddenTraits(id, t)) {
		return Item{}, false, ErrNotFound
	}
	item := Item{ID: id, Kind: kind, ParentID: deref(r.Parent), Available: true}
	// The user's language changes what the title shows, never the facts
	// judged above.
	s.fromMeta(&item, s.shown(ctx, v, r.Meta.Type, r.Meta.ID, meta), v.country)
	// A local folder's title an addon describes was added when its catalog
	// last told (see record.Added).
	item.Added = cmp.Or(item.Added, r.Added)
	item.OfficialRating = t.rating
	switch {
	case kind == KindSeries && len(meta.Videos) > 0:
		item.Contents = contents(meta, nil, s.now())
	case kind == KindFolder && described:
		item.Contents = folderContents(meta, s.now())
	}
	// Apps show the credited people and open them by identifier: those of
	// an addon's description are recorded when it is fetched (see
	// fetchKeptMeta), those of an IPTV source's here, as it describes its
	// titles anew each time.
	if r.Addon != nil {
		if entry, ok := v.addon(*r.Addon); ok && entry.addon.IPTV() {
			return item, false, s.saveCredits(ctx, id, item.People, r.Confined)
		}
	}
	// While TMDB credits the title, its people are TMDB's (see
	// titlecredits.go).
	return item, true, nil
}

func deref(id *accounts.ID) accounts.ID {
	if id == nil {
		return accounts.ID{}
	}
	return *id
}

// series returns a series item and its complete metadata, with videos, as
// the user of v sees them (see shown), and its description itself, whose
// facts and episodes are those Polyfin records. A title shown as movies
// and shows is a series while its description has videos.
func (s *Service) series(ctx context.Context, v view, id accounts.ID) (Item, stremio.Meta, stremio.Meta, error) {
	item, shown, meta, _, err := s.describedSeries(ctx, v, id)
	return item, shown, meta, err
}

// seriesRecords is what the records of a series' seasons and episodes
// keep of the description they are made from (see describedSeries).
type seriesRecords struct {
	// addon described the series, or completed the description of one of
	// the server's IPTV sources when it is the user's own: its owner
	// decides whether the records replace the stored ones (see
	// savedData), so that a user's own description, or completion, never
	// replaces the records of a series the server's addons describe.
	addon accounts.ID
	// confined tells whether the records are confined to public
	// addresses (see record.Confined).
	confined bool
}

// describedSeries is series, which also tells what the records of its
// seasons and episodes keep (see seriesRecords): the posters of its
// seasons and the thumbnails of its episodes are the addon's that
// described the series, or the one's that completed its description,
// whichever addon listed it. They are confined when either addon is, or
// when the series is.
func (s *Service) describedSeries(ctx context.Context, v view, id accounts.ID) (Item, stremio.Meta, stremio.Meta, seriesRecords, error) {
	// A series' seasons and episodes need its details: they open it.
	ctx = iptv.Opening(ctx)
	r, err := s.load(ctx, id)
	if err != nil || r.Kind != KindSeries && !r.shownTitle() || v.withholds(r) || v.misplaced(r) {
		return Item{}, stremio.Meta{}, stremio.Meta{}, seriesRecords{}, ErrNotFound
	}
	meta, by, completedBy, ok := s.describeBy(ctx, v, r, false)
	if !ok || r.shownTitle() && shownKind(meta) != KindSeries || !v.allows(KindSeries, s.overriddenTraits(id, describedTraits(meta, v.country))) {
		return Item{}, stremio.Meta{}, stremio.Meta{}, seriesRecords{}, ErrNotFound
	}
	shown := s.shown(ctx, v, r.Meta.Type, r.Meta.ID, meta)
	item := Item{ID: id, Kind: KindSeries, ParentID: deref(r.Parent), Available: true}
	s.fromMeta(&item, shown, v.country)
	item.Added = cmp.Or(item.Added, r.Added)
	item.Contents = contents(meta, nil, s.now())
	owner := by.addon.ID
	if completedBy.addon.ID != (accounts.ID{}) && !completedBy.shared {
		owner = completedBy.addon.ID
	}
	return item, shown, meta, seriesRecords{addon: owner, confined: r.Confined || by.confined || completedBy.confined}, nil
}

func seasonNumbers(meta stremio.Meta) []int {
	var numbers []int
	for _, video := range meta.Videos {
		if n := int(video.Season); !slices.Contains(numbers, n) {
			numbers = append(numbers, n)
		}
	}
	slices.Sort(numbers)
	return numbers
}

// seasonPosters maps a series' season numbers to the seasons' own artwork,
// for those the addon gives one: by number, or in its list of season
// posters, which names no season. Metadata addons build that list from
// their database's seasons in order, specials (season 0) included or not,
// one image or null each. It is read only when it matches the seasons the
// videos name: as many, mapped in order of number, or one fewer while
// there are specials, mapped to the seasons but those. Any other length
// tells seasons the videos do not have, or lack ones they have, and which
// would be which cannot be told: the list is then left unread rather than
// show a season another's poster.
func seasonPosters(meta stremio.Meta) map[int]string {
	if meta.Extras == nil {
		return nil
	}
	posters := map[int]string{}
	numbers := seasonNumbers(meta)
	listed := meta.Extras.SeasonPosters
	if specials := slices.Index(numbers, 0); len(listed) == len(numbers)-1 && specials >= 0 {
		numbers = slices.Delete(numbers, specials, specials+1)
	}
	if len(listed) == len(numbers) {
		for i, number := range numbers {
			if listed[i] != "" {
				posters[number] = listed[i]
			}
		}
	}
	for number, poster := range meta.Extras.SeasonPosterByNumber {
		if n, err := strconv.Atoi(number); err == nil && poster != "" {
			posters[n] = poster
		}
	}
	return posters
}

// contents describes the episodes of a series, or of one season when
// season is set.
func contents(meta stremio.Meta, season *int, now time.Time) *Contents {
	c := &Contents{}
	if season == nil {
		c.Children = len(seasonNumbers(meta))
	}
	for _, video := range meta.Videos {
		if season != nil {
			if int(video.Season) != *season {
				continue
			}
			c.Children++
		}
		if !released(video, now) {
			continue
		}
		c.Released++
		c.Runtime += parseRuntime(string(video.Runtime))
		if date := parseDate(video.Released); date != nil && (c.LastReleased == nil || date.After(*c.LastReleased)) {
			c.LastReleased = date
		}
	}
	return c
}

// seasons lists a series' seasons; posters are their own artwork (see
// seasonPosters).
func seasons(series Item, meta stremio.Meta, posters map[int]string, w words, now time.Time) []Item {
	var result []Item
	for _, number := range seasonNumbers(meta) {
		item := Item{
			ID:           itemID(seasonKey(meta.ID, number)),
			Kind:         KindSeason,
			Name:         w.seasonName(number),
			ParentID:     series.ID,
			SeriesID:     series.ID,
			SeriesName:   series.Name,
			SeriesPoster: series.Images.Primary,
			IndexNumber:  number,
			Available:    true,
			Images:       Images{Primary: series.Images.Primary, Backdrop: series.Images.Backdrop},
			Contents:     contents(meta, &number, now),
			StremioType:  meta.Type,
			Added:        series.Added,
			StremioID:    meta.ID,
		}
		if poster := posters[number]; poster != "" {
			item.Images.Primary = poster
		}
		for _, video := range meta.Videos {
			if int(video.Season) != number {
				continue
			}
			if date := parseDate(video.Released); date != nil && (item.PremiereDate == nil || date.Before(*item.PremiereDate)) {
				item.PremiereDate = date
				item.ProductionYear = date.Year()
			}
		}
		result = append(result, item)
	}
	return result
}

// episodes lists the episodes of a series described by meta, as aired, of
// one season when season is set (see episodeOrder and episodeItem).
func episodes(series Item, meta stremio.Meta, posters map[int]string, season *int, w words, now time.Time) []Item {
	order := episodeOrder(meta, season)
	if len(order) == 0 {
		return nil
	}
	result := make([]Item, len(order))
	for i, video := range order {
		result[i] = episodeItem(series, meta, posters, w, now, meta.Videos[video])
	}
	return result
}

// episodeOrder returns the indexes of meta's videos in the order their
// episodes are listed as aired: by season, then number, those of one
// season only when season is set.
func episodeOrder(meta stremio.Meta, season *int) []int {
	order := make([]int, 0, len(meta.Videos))
	for i, video := range meta.Videos {
		if season == nil || int(video.Season) == *season {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if seasonA, seasonB := int(meta.Videos[a].Season), int(meta.Videos[b].Season); seasonA != seasonB {
			return seasonA - seasonB
		}
		return meta.Videos[a].EpisodeNumber() - meta.Videos[b].EpisodeNumber()
	})
	return order
}

// episodeItem describes video, an episode of the series described by
// meta, as episodes lists it.
func episodeItem(series Item, meta stremio.Meta, posters map[int]string, w words, now time.Time, video stremio.Video) Item {
	number := int(video.Season)
	item := Item{
		ID:                itemID(episodeKey(video.ID)),
		Kind:              KindEpisode,
		Name:              video.DisplayName(),
		ParentID:          itemID(seasonKey(meta.ID, number)),
		Overview:          video.Overview,
		PremiereDate:      parseDate(video.Released),
		Runtime:           parseRuntime(string(video.Runtime)),
		Images:            Images{Primary: video.Thumbnail, Backdrop: series.Images.Backdrop},
		SeriesID:          series.ID,
		SeriesName:        series.Name,
		SeriesPoster:      series.Images.Primary,
		SeasonName:        w.seasonName(number),
		SeasonPoster:      posters[number],
		IndexNumber:       video.EpisodeNumber(),
		ParentIndexNumber: number,
		Available:         released(video, now),
		StremioType:       meta.Type,
		StremioID:         video.ID,
		Added:             series.Added,
	}
	item.SeasonID = item.ParentID
	if item.Name == "" {
		item.Name = w.episodeName(item.IndexNumber)
	}
	if item.PremiereDate != nil {
		item.ProductionYear = item.PremiereDate.Year()
	}
	item.ProviderIDs = episodeIDs(video)
	return item
}

// episodeIDs returns an episode's own TMDB and TVDB identifiers, as its
// metadata addon gives them, under the names Jellyfin uses; nil when it
// gives neither. Its series' identifiers stay the series'.
func episodeIDs(video stremio.Video) map[string]string {
	tmdb, tvdb := video.MoviedbID.ID(), video.TvdbID.ID()
	if tmdb == 0 && tvdb == 0 {
		return nil
	}
	ids := make(map[string]string, 2)
	if tmdb > 0 {
		ids["Tmdb"] = strconv.Itoa(tmdb)
	}
	if tvdb > 0 {
		ids["Tvdb"] = strconv.Itoa(tvdb)
	}
	return ids
}

// Seasons lists a series' seasons, in its order (see episodeorder.go).
func (s *Service) Seasons(ctx context.Context, user accounts.User, seriesID accounts.ID) ([]Item, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	series, shown, meta, recorded, err := s.describedSeries(ctx, v, seriesID)
	if err != nil {
		return nil, err
	}
	posters := seasonPosters(meta)
	result := seasons(series, shown, posters, v.words, s.now())
	records := make([]record, 0, len(result))
	for _, season := range result {
		records = append(records, record{ID: season.ID, Key: seasonKey(meta.ID, season.IndexNumber), Kind: KindSeason, Addon: &recorded.addon,
			Parent: &series.ID, SeriesID: meta.ID, Season: season.IndexNumber, Poster: posters[season.IndexNumber], Confined: recorded.confined})
	}
	if layout := s.layoutOf(ctx, series.ID, meta, v.words); layout != nil {
		result = layout.seasonItems(result, series, shown, s.now())
		records = append(records, layout.records(series.ID, meta.ID)...)
	}
	return s.overridden(result), s.save(ctx, records)
}

// Episodes lists a series' episodes, of one season when seasonID is set:
// in the series' order (see episodeorder.go), where seasonID may be one of
// the order's seasons, unless ctx is marked InAiredOrder.
func (s *Service) Episodes(ctx context.Context, user accounts.User, seriesID accounts.ID, seasonID *accounts.ID) ([]Item, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	result, records, err := s.orderedEpisodes(ctx, v, seriesID, seasonID)
	if err != nil {
		return nil, err
	}
	return s.overridden(result), s.save(ctx, records)
}

// SeriesEpisodes lists the episodes of each of series as Episodes does,
// by series, leaving out those it cannot list. The series are read
// together, and the episodes recorded at once: Upcoming lists those of up
// to 50 series. It fails when the episodes could not be recorded.
func (s *Service) SeriesEpisodes(ctx context.Context, user accounts.User, series []accounts.ID) (map[accounts.ID][]Item, error) {
	return s.PickedEpisodes(ctx, user, series, func(_ accounts.ID, episodes []EpisodeOutline) []int {
		all := make([]int, len(episodes))
		for i := range all {
			all[i] = i
		}
		return all
	})
}

// orderedEpisodes lists a series' episodes for v as Episodes does, with
// the records of them, of the series' seasons, and of the seasons of its
// order.
func (s *Service) orderedEpisodes(ctx context.Context, v view, seriesID accounts.ID, seasonID *accounts.ID) ([]Item, []record, error) {
	series, shown, meta, recorded, err := s.describedSeries(ctx, v, seriesID)
	if err != nil {
		return nil, nil, err
	}
	var layout *episodeLayout
	if !inAiredOrder(ctx) {
		layout = s.layoutOf(ctx, series.ID, meta, v.words)
	}
	if layout == nil {
		result, records, err := listEpisodes(series, shown, meta, recorded, seasonID, v.words, s.now())
		s.episodeLengthsOf(ctx, meta.ID, result)
		return result, records, err
	}
	result, records, err := listEpisodes(series, shown, meta, recorded, nil, v.words, s.now())
	if err != nil {
		return nil, nil, err
	}
	s.episodeLengthsOf(ctx, meta.ID, result)
	result, found := layout.arrange(result, seasonID)
	if !found {
		return nil, nil, ErrSeasonNotFound
	}
	return result, append(records, layout.records(series.ID, meta.ID)...), nil
}

// episodes lists a series' episodes for v as aired, of one season when
// seasonID is set, and records them and the series' seasons.
func (s *Service) episodes(ctx context.Context, v view, seriesID accounts.ID, seasonID *accounts.ID) ([]Item, error) {
	series, shown, meta, recorded, err := s.describedSeries(ctx, v, seriesID)
	if err != nil {
		return nil, err
	}
	result, records, err := listEpisodes(series, shown, meta, recorded, seasonID, v.words, s.now())
	if err != nil {
		return nil, err
	}
	s.episodeLengthsOf(ctx, meta.ID, result)
	return s.overridden(result), s.save(ctx, records)
}

// listEpisodes lists the episodes of a series described (see
// describedSeries) as aired, of one season when seasonID is set, with the
// records of them and of the series' seasons, which keep what recorded
// tells.
func listEpisodes(series Item, shown, meta stremio.Meta, recorded seriesRecords, seasonID *accounts.ID, w words, now time.Time) ([]Item, []record, error) {
	var season *int
	if seasonID != nil {
		for _, number := range seasonNumbers(meta) {
			if itemID(seasonKey(meta.ID, number)) == *seasonID {
				season = &number
				break
			}
		}
		if season == nil {
			return nil, nil, ErrSeasonNotFound
		}
	}
	posters := seasonPosters(meta)
	// The episodes show the user's language; their records keep the
	// description's names and images.
	result := episodes(series, shown, posters, season, w, now)
	records := make([]record, 0, len(result)+len(seasonNumbers(meta)))
	for _, number := range seasonNumbers(meta) {
		records = append(records, record{ID: itemID(seasonKey(meta.ID, number)), Key: seasonKey(meta.ID, number), Kind: KindSeason, Addon: &recorded.addon,
			Parent: &series.ID, SeriesID: meta.ID, Season: number, Poster: posters[number], Confined: recorded.confined})
	}
	videos := make(map[string]stremio.Video, len(meta.Videos))
	for _, video := range meta.Videos {
		videos[video.ID] = video
	}
	for i, episode := range result {
		video := videos[episode.StremioID]
		records = append(records, record{ID: episode.ID, Key: episodeKey(video.ID), Kind: KindEpisode, Addon: &recorded.addon,
			Parent: &result[i].SeasonID, SeriesID: meta.ID, Season: episode.ParentIndexNumber, Video: &video, Confined: recorded.confined})
	}
	return result, records, nil
}

// Search looks a term up in the search catalogs of the user's addons and
// among the titles Polyfin keeps (see search), for titles of the given
// kinds, then among the titles administrators renamed.
func (s *Service) Search(ctx context.Context, user accounts.User, term string, kinds []Kind, limit int) ([]Item, error) {
	return s.searchFor(ctx, user, term, kinds, limit, false)
}

// searchFor is Search; within keeps the kept titles holding a long word
// of the term within one of their words, which the share search finds
// (see storedTitles).
func (s *Service) searchFor(ctx context.Context, user accounts.User, term string, kinds []Kind, limit int, within bool) ([]Item, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	items, err := s.search(ctx, v, term, kinds, limit, within)
	if err != nil {
		return nil, err
	}
	items = append(items, s.renamed(ctx, v, term, kinds, items, limit)...)
	return s.overridden(items), nil
}

// renamed returns the items of the given kinds an administrator renamed so
// that term matches their name, which the addons' searches know by another
// name: those of the user's addons, not already found nor hidden by the
// user, until there are limit items.
func (s *Service) renamed(ctx context.Context, v view, term string, kinds []Kind, found []Item, limit int) []Item {
	var result []Item
	for _, id := range s.renamedMatches(term) {
		if len(found)+len(result) >= limit {
			break
		}
		if v.hidden[id] || slices.ContainsFunc(found, func(item Item) bool { return item.ID == id }) {
			continue
		}
		r, err := s.load(ctx, id)
		if err != nil || !slices.Contains(kinds, r.Kind) || r.Addon == nil {
			continue
		}
		if _, ok := v.addon(*r.Addon); !ok {
			continue
		}
		if item, err := s.item(ctx, v, id); err == nil {
			result = append(result, item)
		}
	}
	return result
}

// searchLimit bounds the titles a search lists, whatever the app asks:
// search catalogs are read for their first page only, as Stremio apps
// read them.
const searchLimit = 100

// peopleGrace is how long a search waits for its people-search catalogs
// (see searchesPeople) once its title searches answered: people searches
// are often much slower, and their titles mostly come up in the title
// searches too.
const peopleGrace = 300 * time.Millisecond

// search looks a term up in the search catalogs of the user's addons: of
// those given a language (see languages.go), the user's translators only,
// whose results show the user's language, unless no addon without a
// language searches titles of a kind: then every translator searches
// them, for every user. Meanwhile, it looks the term up among the titles
// Polyfin keeps (see storedTitles). What both found is ranked by how its
// name matches the term (see searchrank.go), the addons' titles before
// the kept ones of the same match, and limit at most are kept; within
// is passed on to storedTitles.
func (s *Service) search(ctx context.Context, v view, term string, kinds []Kind, limit int, within bool) ([]Item, error) {
	limit = min(limit, searchLimit)
	var stored []record
	var storedErr error
	storing := make(chan struct{})
	go func() {
		defer close(storing)
		stored, storedErr = s.storedTitles(ctx, v, term, kinds, limit, within)
	}()
	// The catalogs of folders are those of videos (see titleKind).
	catalogKinds := kinds
	if slices.Contains(kinds, KindFolder) && !slices.Contains(kinds, KindVideo) {
		catalogKinds = append(slices.Clone(kinds), KindVideo)
	}
	sources := standInCatalogs(v, catalogKinds, true, func(entry installed, catalog stremio.Catalog) (source, bool) {
		return source{addon: entry, catalog: catalog, search: term, first: true}, searchable(catalog)
	})
	titles := s.searched(ctx, v, sources, limit, func() bool {
		<-storing
		return len(stored) > 0
	})
	<-storing
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if storedErr != nil {
		return nil, storedErr
	}
	t := newSearchTerm(term)
	// Those named least like the term are the ones left out.
	ranked(titles, func(l listed) match { return t.match(l.meta.Name) })
	titles = titles[:min(len(titles), limit)]
	found := make([]Item, 0, len(titles))
	listed := make([]record, 0, len(titles))
	var translators []bool
	for _, title := range titles {
		item, r, err := title.title(s, accounts.ID{}, v.country)
		if err != nil {
			continue
		}
		r.Parent = nil
		found, listed = append(found, item), append(listed, r)
		translators = append(translators, translator(title.src.addon) && !v.standIn(r.Meta.Type, r.Meta.ID, false))
	}
	s.shapeOthers(ctx, v, found, listed)
	var items []Item
	// matches are how the names the addons listed match the term: a
	// title keeps its rank when the user's language names it otherwise.
	var matches []match
	var records, translated []record
	for i, r := range listed {
		if r.shapedTitle() && !slices.Contains(kinds, found[i].Kind) {
			continue
		}
		items, matches = append(items, found[i]), append(matches, t.match(r.Meta.Name))
		if translators[i] {
			// What a translator found is described in its language: it
			// stands for the title only until another addon lists it, and
			// never replaces what another addon listed.
			preview := *r.Meta
			preview.Videos = nil
			r.Meta = &preview
			translated = append(translated, r)
		} else {
			records = append(records, r)
		}
	}
	items = s.withStored(ctx, v, items, stored, kinds)
	// A kept title keeps the rank of the name it was found by too.
	for _, item := range items[len(matches):] {
		matches = append(matches, t.match(item.Name, item.OriginalTitle))
	}
	s.translate(ctx, v, items)
	for i, item := range items {
		matches[i] = min(matches[i], t.match(item.Name, item.OriginalTitle))
	}
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	ranked(order, func(i int) match { return matches[i] })
	result := make([]Item, 0, min(len(items), limit))
	for _, i := range order[:min(len(order), limit)] {
		result = append(result, items[i])
	}
	return result, errors.Join(s.save(ctx, records), s.saveNew(ctx, translated))
}

// searched reads the first page of each search catalog, together, and
// interleaves their titles as merged does, those of the title searches
// first, then those of the people searches: they find titles by the name
// of someone credited in them, not by theirs. It answers once the title
// searches did, or at their deadline (see awaitSearches). It then waits
// peopleGrace more for the people searches, and only for them, within
// searchBound, when there are only people searches. Searches still
// running then answer for the next request: their pages are kept (see
// page). The title searches that held it past its patience or its bound
// are left out of the searches for a while (see lateSearch); those still
// running past the grace held nothing, and are not. The search of the
// titles Polyfin keeps, which stored tells whether it found any, counts
// as one more source, last in the order: one that found titles starts
// the deadline as an addon's search would, one that found none starts
// none. A search that only the kept titles answered before its patience
// leaves no addon out: the addons are merely slower than the database.
func (s *Service) searched(ctx context.Context, v view, sources []source, need int, stored func() bool) []listed {
	sources = slices.DeleteFunc(slices.Clone(sources), s.skipsSearch)
	lists := make([][]stremio.Meta, len(sources))
	asked, answered := make([]bool, len(sources)), make([]bool, len(sources))
	// succeeded are the sources that answered without an error.
	succeeded := make([]bool, len(sources))
	var mu sync.Mutex
	var all sync.WaitGroup
	fetches := make(chan struct{}, catalogFetches)
	// at is each title search's place among them, those the search waits
	// for; -1 for a people search, but when there are only those: the
	// search then waits for them, which start no deadline.
	at := make([]int, len(sources))
	titles := 0
	for i, src := range sources {
		at[i] = -1
		if !searchesPeople(src.catalog) {
			at[i] = titles
			titles++
		}
	}
	waited := titles
	if titles == 0 {
		for i := range at {
			at[i] = i
		}
		waited = len(sources)
	}
	answers := make(chan searchAnswer, len(sources)+1)
	storedAt := waited
	waited++
	var storedHit bool
	go func() {
		hit := stored()
		mu.Lock()
		storedHit = hit
		mu.Unlock()
		answers <- searchAnswer{at: storedAt, answered: hit, hit: hit}
	}()
	for i, src := range sources {
		all.Go(func() {
			fetches <- struct{}{}
			defer func() { <-fetches }()
			mu.Lock()
			asked[i] = true
			mu.Unlock()
			metas, _, err := s.window(ctx, v, src, 0, need)
			// An app that stops waiting cancels ctx: nothing failed.
			if err != nil && ctx.Err() == nil {
				s.logger.Warn("A search catalog could not be read", "addon", src.addon.addon.LogName(), "catalog", src.catalog.ID, "error", err)
			}
			mu.Lock()
			lists[i], answered[i], succeeded[i] = metas, true, err == nil
			mu.Unlock()
			switch {
			case titles == 0:
				answers <- searchAnswer{at: at[i]}
			case at[i] >= 0:
				answers <- searchAnswer{at: at[i], answered: err == nil, hit: err == nil && len(metas) > 0}
			}
		})
	}
	finished, late := s.awaitSearches(ctx, waited, answers, s.searchGrace)
	if finished && titles > 0 && titles < len(sources) {
		select {
		case <-done(&all):
		case <-time.After(peopleGrace):
		case <-ctx.Done():
		}
	}
	mu.Lock()
	defer mu.Unlock()
	// A search that ended at the patience the kept titles alone started,
	// no addon having answered but with an error, leaves no addon out: an
	// addon slower than they are is not late.
	if late && ctx.Err() == nil && (!storedHit || slices.Contains(succeeded, true)) {
		for i, src := range sources {
			if asked[i] && !answered[i] && !searchesPeople(src.catalog) && !own(src.addon.addon) {
				s.lateSearch(src)
			}
		}
	}
	var bySearch, byPeople []source
	var titleLists, peopleLists [][]stremio.Meta
	for i, src := range sources {
		if searchesPeople(src.catalog) {
			byPeople, peopleLists = append(byPeople, src), append(peopleLists, lists[i])
		} else {
			bySearch, titleLists = append(bySearch, src), append(titleLists, lists[i])
		}
	}
	result := interleave(bySearch, titleLists)
	seen := make(map[string]bool, len(result))
	for _, l := range result {
		seen[l.meta.ID] = true
	}
	for _, l := range interleave(byPeople, peopleLists) {
		if !seen[l.meta.ID] {
			result = append(result, l)
		}
	}
	return result
}

// done is closed once group is done.
func done(group *sync.WaitGroup) <-chan struct{} {
	closed := make(chan struct{})
	go func() {
		group.Wait()
		close(closed)
	}()
	return closed
}

// Ancestors lists the folders above an item, nearest first: a season and
// series for an episode, then the library or collection the title was listed
// in.
func (s *Service) Ancestors(ctx context.Context, user accounts.User, id accounts.ID) ([]Item, error) {
	item, err := s.Item(ctx, user, id)
	if err != nil {
		return nil, err
	}
	var result []Item
	for parent := item.ParentID; parent != (accounts.ID{}) && len(result) < 6; {
		folder, err := s.Item(ctx, user, parent)
		if err != nil {
			// A folder the user can no longer reach ends the chain.
			break
		}
		result = append(result, folder)
		parent = folder.ParentID
	}
	return result, nil
}

// Genres lists the genres a library's catalog can be narrowed to: only its
// own when the library is narrowed to one.
func (s *Service) Genres(ctx context.Context, user accounts.User, libraryID accounts.ID) ([]string, error) {
	v, err := s.view(ctx, user)
	if err != nil {
		return nil, err
	}
	l, ok := v.library(libraryID)
	if !ok {
		return nil, ErrNotFound
	}
	if l.genre != "" {
		return []string{l.genre}, nil
	}
	return slices.Clone(addons.Genres(l.catalog)), nil
}

// Artwork is an item's image as Artwork finds it. URL stands for it (see
// ImageTag); downloading it is confined to public addresses when Confined,
// unless Templated (see URLConfined). Generated, when set, is the image
// Polyfin draws for the item (see GeneratedImage): only Polyfin's own
// choice is one, never an artwork URL in the scheme of generated images.
// Templated tells the poster address template gave URL (see
// templatePoster), and Fallback is the addon's poster to download when
// URL cannot be, confined when Confined. Photo tells a person's photo,
// which PhotoFailed marks dead. Lookup is what stood for a poster TMDB
// gives before it was looked up, whose tag listings gave meanwhile (see
// Item.TMDBPoster).
type Artwork struct {
	URL       string
	Confined  bool
	Generated *GeneratedImage
	Templated bool
	Fallback  string
	Photo     bool
	Lookup    string
}

// URLConfined reports whether downloading URL is confined to public
// addresses: the poster address template is an administrator's, which may
// point to a server of the local network, so that its posters never are.
func (a Artwork) URLConfined() bool { return a.Confined && !a.Templated }

// Artwork returns an item's image: the artwork an administrator uploaded,
// else a local folder's (see Local.Artwork), else the addon's (see
// Uploaded), else its generated image, if any. It needs no user: Jellyfin
// apps load images without credentials, and artwork URLs carry no secret.
// A title's image its listing lacks is the one of its description,
// whichever addon gave it (see artworkView); an extra's Primary and
// Backdrop images are its title's (see extraArtwork).
func (s *Service) Artwork(ctx context.Context, id accounts.ID, imageType string) (Artwork, error) {
	if url, ok := s.UploadedArtwork(id, imageType); ok {
		return Artwork{URL: url}, nil
	}
	local := s.localArtwork()
	if url := local[id].URL(imageType); url != "" {
		return Artwork{URL: url}, nil
	}
	r, err := s.load(ctx, id)
	if errors.Is(err, ErrNotFound) {
		// A smart list shown as a collection has no record: its generated
		// image, if any, is remembered apart.
		if g := s.generatedArtwork(ctx, id, imageType); g != nil {
			return g.artwork(), nil
		}
		// Nor has an extra: it shows its title's.
		if found, ok, err := s.extraArtwork(ctx, id, imageType); ok {
			return found, err
		}
	}
	// An IPTV channel shows its line-up's logo at once, listed or not: the
	// admin app shows those of hidden channels too. One without a logo
	// shows its guide channel's icon (see guideIcons).
	if s.iptv != nil && strings.EqualFold(imageType, "Primary") && (errors.Is(err, ErrNotFound) || err == nil && r.Kind == KindChannel &&
		r.Meta != nil && strings.HasPrefix(r.Meta.ID, iptv.IDPrefix)) {
		logo, confined, lineupErr := s.iptv.Logo(ctx, id)
		if lineupErr == nil && logo == "" {
			logo, lineupErr = s.guideIcon(ctx, id)
		}
		switch {
		case lineupErr == nil && logo == "":
			return Artwork{}, ErrNotFound
		case lineupErr == nil:
			s.iptvHosts.logo(logo)
			return Artwork{URL: logo, Confined: confined}, nil
		case !errors.Is(lineupErr, stremio.ErrNotFound):
			return Artwork{}, lineupErr
		}
	}
	if err != nil {
		return Artwork{}, err
	}
	// A Replay folder shows its channel's artwork, as does a programme of
	// it whose guide gives no image.
	if r.Kind == KindReplayFolder || r.Kind == KindReplay && r.Video != nil && r.Video.Thumbnail == "" {
		return s.Artwork(ctx, itemID(channelKey(r.Channel)), imageType)
	}
	var images Images
	var fallback string
	var templated bool
	confined := r.Confined
	switch {
	case r.Kind == KindChannel && r.Meta != nil:
		images = channelImages(*r.Meta)
	case (r.Kind == KindProgram || r.Kind == KindReplay) && r.Video != nil:
		// The guide that listed the programme may come from another addon
		// than its channel: either one confines its artwork.
		images.Primary = r.Video.Thumbnail
		channel, err := s.load(ctx, itemID(channelKey(r.Channel)))
		confined = r.Confined || err != nil || channel.Confined
	case r.Meta != nil:
		item := Item{ID: r.ID, Kind: r.Kind}
		// Only the images and identifiers are read: no rating needed.
		s.fromMeta(&item, *r.Meta, "")
		images = item.Images
		template := s.settings().PosterTemplate
		_, templatable := PosterAddress(template, r.Kind, item.ProviderIDs)
		if images.URL(imageType) == "" || template != "" && !templatable && strings.EqualFold(imageType, "Primary") {
			// The description may give what the listing lacks: the image,
			// or the identifier the poster address template names.
			v, err := s.artworkView(ctx, r)
			if err != nil {
				return Artwork{}, err
			}
			if full, describer, ok := s.describedMeta(ctx, v, r, false, inDatabase); ok {
				listed := images
				s.fromMeta(&item, full, "")
				images = withLocal(item.Images, listed)
				if listed.URL(imageType) == "" {
					confined = confined || describer.confined
				}
			}
		}
		primary := strings.EqualFold(imageType, "Primary")
		if primary {
			item.Kind, item.Images = r.Kind, images
			fallback, templated = templatePoster(&item, template)
			images.Primary = item.Images.Primary
		}
		// A movie or series lacking the image, or whose own is dead, shows
		// TMDB's as kept (see withTMDBArtwork), unless the poster address
		// template gives its poster. It is kept by the identifiers of the
		// title's listing, as TMDBArtwork looks it up.
		if !(primary && templated) && s.titleArtworkShown() && s.lacking(images.URL(imageType)) {
			if url := s.keptTMDBImage(ctx, r.Kind, s.providerIDs(r.ID, *r.Meta), imageType); url != "" {
				confined = false
				if primary {
					images.Primary = url
				} else {
					images.Backdrop = url
				}
			}
		}
	case r.Kind == KindEpisode && r.Video != nil:
		// The thumbnail is the addon's that described the series when the
		// episode was recorded, which may be another than the one that
		// listed it: either one confines it, and so does a series that
		// is not found.
		images.Primary = r.Video.Thumbnail
		series, err := s.load(ctx, r.seriesItemID())
		confined = r.Confined || err != nil || series.Confined
	case r.Kind == KindPerson && r.Person != nil:
		images.Primary = r.personPhoto(s.now())
	case r.Kind == KindLibrary:
		// A library's automatic or generated image, when it was last
		// looked up.
		if g := s.generatedLibraryArtwork(ctx, r); g != nil && strings.EqualFold(imageType, "Primary") {
			return g.artwork(), nil
		}
		images.Primary = r.Poster
	case r.Music != nil:
		// Its own, else what it borrowed (see Service.musicArtwork).
		images.Primary = r.Music.Artwork
		if s.lacking(images.Primary) && r.Music.Borrowed != "" {
			images.Primary = r.Music.Borrowed
		}
	case r.Kind == KindSeason:
		series, err := s.load(ctx, r.seriesItemID())
		if err != nil || series.Meta == nil {
			return Artwork{}, ErrNotFound
		}
		// The season's own artwork, and its series', are read from the
		// series' complete metadata while it is kept, else as their last
		// listing recorded them: the images apps were given tags for,
		// without asking the addon again.
		v, err := s.artworkView(ctx, series)
		if err != nil {
			return Artwork{}, err
		}
		full, describer, described := s.describedMeta(ctx, v, series, false, inDatabase)
		images = withLocal(Images{Primary: cmp.Or(full.Poster, series.Meta.Poster), Backdrop: cmp.Or(full.Background, series.Meta.Background)},
			Images{Primary: local[series.ID].Primary, Backdrop: local[series.ID].Backdrop})
		// A season shows its series' artwork, local or uploaded, unless it
		// has its own.
		for _, imageType := range []string{"Primary", "Backdrop"} {
			if url, ok := s.UploadedArtwork(series.ID, imageType); ok {
				setImage(&images, imageType, url)
			}
		}
		// The poster the record keeps is the addon's that described the
		// series when the season was recorded, and confined as the record
		// tells; the one of the description read here is its describer's.
		poster, recorded := r.Poster, true
		if described && r.Group == "" {
			poster, recorded = seasonPosters(full)[r.Season], false
		}
		if poster != "" {
			images.Primary = poster
		}
		confined = series.Confined || describer.confined || recorded && r.Confined
	}
	url := images.URL(imageType)
	if url == "" && r.Kind == KindEpisode && strings.EqualFold(imageType, "Primary") {
		// An episode without an image shows a frame of its file (see
		// applyLocal).
		url = local[id].Frame
	}
	if url == "" && r.Kind == KindCollection && images.Primary == "" {
		// An addon's collection without a poster shows its generated
		// images, if any.
		if g := s.generatedArtwork(ctx, id, imageType); g != nil {
			return g.artwork(), nil
		}
	}
	// An addon's artwork in the scheme of generated images, kept from
	// before such artwork was dropped as it came in, is no image.
	if url == "" || strings.HasPrefix(url, generatedScheme) {
		return Artwork{}, ErrNotFound
	}
	return Artwork{URL: url, Confined: confined, Templated: templated, Fallback: fallback, Photo: r.Kind == KindPerson}, nil
}

// artworkView is the view a title's artwork is found with (see
// describedMeta): image requests come without a user, so the server's
// addons describe it, after the addon that listed it when that one is a
// user's own.
func (s *Service) artworkView(ctx context.Context, r record) (view, error) {
	v, err := s.view(ctx, accounts.User{})
	if err != nil || r.Addon == nil {
		return v, err
	}
	if _, ok := v.addon(*r.Addon); ok {
		return v, nil
	}
	addon, err := s.addons.Find(ctx, *r.Addon)
	switch {
	case errors.Is(err, addons.ErrNotFound):
		return v, nil
	case err != nil:
		return view{}, err
	case addon.Enabled:
		v.addons = append([]installed{{addon: addon, confined: r.Confined}}, v.addons...)
	}
	return v, nil
}
