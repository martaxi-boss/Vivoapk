package iptv

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/singleflight"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/drm"
	"github.com/moodiness/polyfin/internal/serverfile"
	"github.com/moodiness/polyfin/internal/stremio"
)

// Codes of the reasons a list could not be fetched, which the admin app
// shows.
const (
	errorUnreachable    = "unreachable"
	errorPrivateNetwork = "private_network"
	errorTooLarge       = "too_large"
	errorMalformed      = "malformed"
	errorRateLimited    = "rate_limited"
	// A list that is a file of the server is missing or unreadable, or is
	// a member's (see ErrLocalFile).
	errorFileUnreadable = "file_unreadable"
	errorFileRefused    = "file_refused"
)

// Backoff is how long after its failures-th failure in a row a list or a
// guide is tried again: 5 minutes, 15 minutes, then every hour, never later
// than interval (LiveTvRefreshHours), and not before after (what the
// provider asked, through Retry-After).
func Backoff(failures int, interval, after time.Duration) time.Duration {
	steps := []time.Duration{5 * time.Minute, 15 * time.Minute, time.Hour}
	wait := steps[min(max(failures, 1), len(steps))-1]
	return max(min(wait, interval), after)
}

// failureCode is the code the admin app shows for a failed download.
func failureCode(err error) string {
	switch {
	case errors.Is(err, stremio.ErrPrivateNetwork):
		return errorPrivateNetwork
	case errors.Is(err, ErrTooLarge):
		return errorTooLarge
	case errors.Is(err, ErrInvalidList), errors.Is(err, ErrLoginRefused):
		return errorMalformed
	case errors.Is(err, ErrRateLimited):
		return errorRateLimited
	case errors.Is(err, serverfile.ErrMissing), errors.Is(err, serverfile.ErrUnreadable):
		return errorFileUnreadable
	case errors.Is(err, ErrLocalFile):
		return errorFileRefused
	default:
		return errorUnreachable
	}
}

// Service stores the IPTV sources of the server and of each user, their
// line-ups, and answers the library's catalog, meta and stream requests for
// them.
type Service struct {
	db       *pgxpool.Pool
	addons   *addons.Store
	client   sourceOpener
	logger   *slog.Logger
	settings func() accounts.Settings
	now      func() time.Time
	flight   singleflight.Group
	// Bound commercial catalog download and commit memory across sources.
	catalogSlot chan struct{}
	// changed is told when a source's line-up changed (see OnChange).
	changed func(ctx context.Context, source accounts.ID)
	// retry is told of a channel whose streams an administrator asked to
	// try again (see UseRetry), nil until set.
	retry func(source, channel accounts.ID)
	// describe is told of a source whose titles are to be described with
	// the metadata addons once it changed (see UseDescribe), nil until
	// set.
	describe func(source accounts.ID)

	mu sync.Mutex
	// shown holds the channels each source shows, until its line-up
	// changes.
	shown map[accounts.ID][]stremio.Meta
	// archives holds the days of the archive of each source's channels
	// that show and have one (see Archives), until its line-up changes.
	archives map[accounts.ID]map[string]int
	// lists holds the lists previews of new accounts downloaded, for
	// listCache, so that previewing again or adding the source does not
	// download the list again.
	lists map[string]cachedList
	// described holds each source's counts of its titles described, for
	// DescribedLately, until its titles or options change.
	described map[accounts.ID]countedDescriptions

	// pacer spaces the requests to each provider host: lists and
	// details (see Pacer).
	pacer *Pacer

	// descriptions keeps titles' descriptions decoded (see
	// descriptions.go).
	descriptions descriptions
	// groups keeps each source's groups of titles, under mu, while its
	// version stays the same, and groupReads the read of them under way
	// for each source, while one is (see groupOf).
	groups     map[accounts.ID]*sourceGroups
	groupReads map[accounts.ID]*groupRead

	// scans are the tuners' channel scans under way, followed every
	// scanPoll (see Scan); tunerPort and tunerAddresses are where
	// discovery asks (see UseTunerDiscovery).
	scans          scans
	scanPoll       time.Duration
	tunerPort      int
	tunerAddresses []string
}

// listCache is how long the list a preview downloaded is kept, at most
// maxCachedLists of them.
const (
	listCache      = 5 * time.Minute
	maxCachedLists = 4
)

type cachedList struct {
	list downloaded
	at   time.Time
}

// fetchCached downloads the parts want names of an account, where it is
// (see located), taking those a preview downloaded within listCache; keep
// caches what it downloads.
func (s *Service) fetchCached(ctx context.Context, account Account, confined bool, known addons.Network, want parts, keep bool) (downloaded, error) {
	key := fmt.Sprint(account.Kind, "\x00", account.URL, "\x00", account.Server, "\x00", account.Username, "\x00", account.Password, "\x00",
		account.UserAgent, "\x00", confined)
	s.mu.Lock()
	for k, list := range s.lists {
		if s.now().Sub(list.at) > listCache {
			delete(s.lists, k)
		}
	}
	cached, ok := s.lists[key]
	s.mu.Unlock()
	missing := want
	if ok {
		missing = want.missing(cached.list.got)
	}
	if !missing.any() {
		return cached.list, nil
	}
	fetched, err := s.located(ctx, account, confined, known, missing)
	if err != nil {
		return downloaded{}, err
	}
	if ok {
		fetched.merge(cached.list)
	}
	if !keep {
		return fetched, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.lists[key]; !ok && len(s.lists) >= maxCachedLists {
		oldest := ""
		for k, list := range s.lists {
			if oldest == "" || list.at.Before(s.lists[oldest].at) {
				oldest = k
			}
		}
		delete(s.lists, oldest)
	}
	s.lists[key] = cachedList{list: fetched, at: s.now()}
	return fetched, nil
}

// New returns the IPTV service. settings gives LiveTvRefreshHours, read
// whenever lists due are looked for.
func New(db *pgxpool.Pool, store *addons.Store, client *stremio.Client, logger *slog.Logger, settings func() accounts.Settings) *Service {
	return &Service{db: db, addons: store, client: client, logger: logger, settings: settings, now: time.Now, catalogSlot:make(chan struct{},1),
		shown: map[accounts.ID][]stremio.Meta{}, archives: map[accounts.ID]map[string]int{}, lists: map[string]cachedList{}, pacer: Hosts,
		described: map[accounts.ID]countedDescriptions{}}
}

// OnChange sets what is told, after the change, that a source's line-up
// changed its channels: a refresh, new options. The library maps the
// line-up's channels to its guides again. It is called before the service
// is used.
func (s *Service) OnChange(changed func(ctx context.Context, source accounts.ID)) {
	s.changed = changed
}

// UseRetry sets what is told of a channel of a source, by its item
// identifier, whose streams an administrator asked to try again (see
// ForgetStreamHealth), so that those that failed to play are tried again
// at once (see playback.Service.RetryItem). It is called before the
// service is used.
func (s *Service) UseRetry(retry func(source, channel accounts.ID)) { s.retry = retry }

// UseDescribe sets what is told of a source that describes its titles
// with the metadata addons after each download (see
// Options.DescribeAfterDownload), once its list was downloaded, or its
// options or groups changed: the library describes those that need it,
// in the background (see library.Service.QueueTitleDescriptions). It is
// called before the service is used.
func (s *Service) UseDescribe(describe func(source accounts.ID)) { s.describe = describe }

// NewSource is an IPTV source to add: its name, its account, the XMLTV
// guide of its catalog (empty for none), its import options (nil for the
// defaults), and, for a server source, who uses it (see addons.UsedBy).
type NewSource struct {
	// InitiallyDisabled stages an authorized personal Xtream catalog in the
	// original creation transaction. It is not a public API setting.
	InitiallyDisabled bool
	// DeferredImport registers an empty, private, authorized Xtream source.
	// The original persistent refresh scheduler fills it; never fakes entries.
	DeferredImport bool
	// StableSubscription is internal to verified commercial provisioning;
	// it is never accepted from a client or a public source configuration.
	StableSubscription bool `json:"-"`
	Name    string
	Account Account
	Guide   string
	Options *OptionsPatch
	UsedBy  addons.UsedBy
}

// OptionsPatch changes import options: nil fields keep their values.
type OptionsPatch struct {
	Categories   *string   `json:"categories"`
	Channels     *string   `json:"channels"`
	Excluded     *[]string `json:"excluded"`
	NewChannels  *bool     `json:"newChannels"`
	Numbering    *string   `json:"numbering"`
	LiveTv       *bool     `json:"liveTv"`
	Movies       *bool     `json:"movies"`
	Series       *bool     `json:"series"`
	VODExcluded  *[]string `json:"vodExcluded"`
	VODLibraries *string   `json:"vodLibraries"`
	Enrichment   *bool     `json:"enrichment"`
	// MetadataNames names the titles after the metadata addons that
	// describe them (see titlenames.go).
	MetadataNames *bool `json:"metadataNames"`
	// DescribeAfterDownload describes, after each successful download,
	// the titles that need it with the metadata addons, in the background
	// (see titledescriptions.go).
	DescribeAfterDownload *bool `json:"describeAfterDownload"`
	// TitleVersions groups an Xtream account's titles of the same TMDB id
	// (see groups.go).
	TitleVersions *bool `json:"titleVersions"`
	// FavoritesOnly keeps only the channels marked favorite on a tuner.
	FavoritesOnly *bool `json:"favoritesOnly"`
}

// apply returns options with patch applied, checked.
func (o Options) apply(patch *OptionsPatch) (Options, error) {
	if patch != nil {
		set := func(field *string, value *string) {
			if value != nil {
				*field = *value
			}
		}
		turn := func(field *bool, value *bool) {
			if value != nil {
				*field = *value
			}
		}
		set(&o.Categories, patch.Categories)
		set(&o.Channels, patch.Channels)
		set(&o.Numbering, patch.Numbering)
		set(&o.VODLibraries, patch.VODLibraries)
		if patch.Excluded != nil {
			o.Excluded = *patch.Excluded
		}
		if patch.VODExcluded != nil {
			o.VODExcluded = *patch.VODExcluded
		}
		turn(&o.NewChannels, patch.NewChannels)
		turn(&o.LiveTv, patch.LiveTv)
		turn(&o.Movies, patch.Movies)
		turn(&o.Series, patch.Series)
		turn(&o.Enrichment, patch.Enrichment)
		turn(&o.MetadataNames, patch.MetadataNames)
		turn(&o.DescribeAfterDownload, patch.DescribeAfterDownload)
		turn(&o.TitleVersions, patch.TitleVersions)
		turn(&o.FavoritesOnly, patch.FavoritesOnly)
	}
	if o.Excluded == nil {
		o.Excluded = []string{}
	}
	if o.VODExcluded == nil {
		o.VODExcluded = []string{}
	}
	return o, o.check()
}

// LineupCounts count a source's line-up: its categories, those enabled;
// its channels, those enabled, those apps show (enabled, in an enabled
// category, with an enabled stream); those mapped to a guide channel or
// not; and those apps show that have an archive (see Archives).
type LineupCounts struct {
	Categories, EnabledCategories            int
	Channels, EnabledChannels, ShownChannels int
	Mapped, Unmapped                         int
	Archived                                 int
}

// Source describes an IPTV source: its addon, how many entries its list
// has, how its last fetch went (FetchedAt is the last success, CheckedAt
// the last attempt, Error the code of the last failure; NextAt is when it
// is fetched again), its import options and its line-up's counts.
type Source struct {
	Addon     addons.Addon
	Channels  int
	CheckedAt *time.Time
	FetchedAt *time.Time
	NextAt    *time.Time
	Error     string
	// MaxConnections is how many streams the account may play at once,
	// as an Xtream server says; nil when unknown, 0 for no limit.
	MaxConnections *int
	// UserAgent is the one its administrator set for its list and
	// streams, empty for the default (see Account).
	UserAgent string
	Options   Options
	Lineup    LineupCounts
	VOD       VODCounts
	// Tuner describes a tuner, nil for another source.
	Tuner *TunerState
}

// Add fetches an account's channel list and adds it to the scope as an
// IPTV source, its live TV catalog enabled, with its guide and its line-up
// made by its options. confined tells a member's source, of a user's own
// scope when the user is no administrator: it is kept on public
// addresses, for good. Any other is read where it is, which the source
// keeps (see located). A tuner named nothing takes the name it gives
// itself.
func (s *Service) Add(ctx context.Context, scope addons.Scope, source NewSource, confined bool) (addons.Addon, error) {
	if source.InitiallyDisabled && (scope.Owner==nil||source.Account.Kind!=addons.KindXtream){return addons.Addon{},ErrInvalidAddress}
	if source.DeferredImport && (!source.InitiallyDisabled||!confined||scope.Owner==nil||source.Account.Kind!=addons.KindXtream){return addons.Addon{},ErrInvalidAddress}
	if source.StableSubscription && (!source.InitiallyDisabled || !confined || scope.Owner == nil || source.Account.Kind != addons.KindXtream) {
		return addons.Addon{}, ErrInvalidAddress
	}
	tuner := source.Account.Kind == addons.KindHDHomeRun
	name, err := validName(source.Name)
	if err != nil && !(tuner && strings.TrimSpace(source.Name) == "") {
		return addons.Addon{}, err
	}
	address, err := source.Account.address()
	if err != nil {
		return addons.Addon{}, err
	}
	agent, err := validUserAgent(source.Account.UserAgent)
	if err != nil || tuner && agent != "" {
		return addons.Addon{}, ErrInvalidUserAgent
	}
	guide := strings.TrimSpace(source.Guide)
	if guide != "" {
		if _, file := serverfile.Path(guide); file && confined {
			return addons.Addon{}, ErrLocalFile
		}
		if guide, err = addons.GuideSource(guide); err != nil {
			return addons.Addon{}, err
		}
	}
	options, err := DefaultOptions().apply(source.Options)
	if err == nil {
		err = options.checkKind(source.Account.Kind)
	}
	if err != nil {
		return addons.Addon{}, err
	}
	account := accountOf(source.Account.Kind, address)
	account.UserAgent = agent
	var list downloaded
	if !source.DeferredImport {
		if confined&&source.Account.Kind==addons.KindXtream {
			if err:=s.acquireCatalog(ctx);err!=nil{return addons.Addon{},err};defer s.releaseCatalog()
		}
		list, err = s.fetchCached(ctx, account, confined, "", partsOf(options), false)
		if err != nil { return addons.Addon{},err }
	}
	if tuner {
		if name == "" {
			name, _ = validName(cmp.Or(list.tuner.FriendlyName, list.tuner.ModelNumber, "HDHomeRun"))
		}
		if err := s.tunerTaken(ctx, list.tuner.DeviceID, nil); err != nil {
			return addons.Addon{}, err
		}
	}
	if source.UsedBy.Listed && scope.Owner != nil {
		return addons.Addon{}, addons.ErrInvalidUsedBy
	}
	usedBy := addons.UsedBy{Groups: []accounts.ID{}, Users: []accounts.ID{}}
	at := s.now()
	create := s.addons.Create
	if source.StableSubscription {
		create = func(ctx context.Context, scope addons.Scope, _ string, address string, build func(accounts.ID) stremio.Manifest, setup func(pgx.Tx, addons.Addon) error) (addons.Addon, error) {
			return s.addons.CreateSubscription(ctx, scope, address, build, setup)
		}
	}
	addon, err := create(ctx, scope, source.Account.Kind, address,
		func(id accounts.ID) stremio.Manifest { return manifest(id, source.Account.Kind, name, options, nil) },
		func(tx pgx.Tx, addon addons.Addon) error {
			if _, err := tx.Exec(ctx, "INSERT INTO iptv_sources (addon_id, "+optionColumns+", user_agent) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)",
				append(append([]any{addon.ID}, options.values()...), agent)...); err != nil {
				return err
			}
			if guide != "" {
				if _, err := tx.Exec(ctx, `INSERT INTO live_guides (addon_id, catalog_type, catalog_id, position, url)
					SELECT addon_id, catalog_type, catalog_id, 1, $2 FROM libraries WHERE addon_id = $1 AND catalog_type = 'tv'`, addon.ID,
					s.addons.SealGuide(guide)); err != nil {
					return err
				}
			}
			if !source.DeferredImport {
				if err := s.stored(ctx, tx, addon.ID, list, at); err != nil {return err}
				if err := s.reconcile(ctx, tx, addon.ID, at, list.liveCategoryOrder); err != nil {return err}
			}
			if source.InitiallyDisabled {
				if _,err:=tx.Exec(ctx,"UPDATE addons SET enabled=false WHERE id=$1 AND owner_id=$2",addon.ID,scope.Owner);err!=nil{return err}
			}
			if !source.UsedBy.Listed{return nil}
			stored, err := addons.WriteUsedBy(ctx, tx, addon.ID, source.UsedBy)
			usedBy = stored
			return err
		})
	if err != nil {
		return addons.Addon{}, err
	}
	addon.UsedBy, addon.Network = usedBy, list.network
	if source.InitiallyDisabled{addon.Enabled=false}
	if !source.DeferredImport{s.analyzeTitles(ctx)}
	s.forget(addon.ID)
	// Its titles are known: a source that describes them after each
	// download describes them now.
	if !source.InitiallyDisabled{s.describeChanged(ctx, addon.ID)}
	return addon, nil
}

// Changes are what Update changes of a source: its name, its account, its
// User-Agent (Account's is not read) and its import options.
type Changes struct {
	Name      *string
	Account   *Account
	UserAgent *string
	Options   *OptionsPatch
}

// Update changes a source of the scope. A new account, or a new
// User-Agent, is fetched first, and kept only if its list could be read.
// New options, or a new list, reconcile the line-up at once.
func (s *Service) Update(ctx context.Context, scope addons.Scope, id accounts.ID, changes Changes, confined bool) error {
	current, err := s.source(ctx, scope, id)
	if err != nil {
		return err
	}
	addon := current.Addon
	name, address := addon.Manifest.Name, addon.ManifestURL
	if changes.Name != nil {
		if name, err = validName(*changes.Name); err != nil {
			return err
		}
	}
	options, err := current.Options.apply(changes.Options)
	if err == nil {
		err = options.checkKind(addon.Kind)
	}
	if err != nil {
		return err
	}
	agent := current.UserAgent
	if changes.UserAgent != nil {
		agent, err = validUserAgent(*changes.UserAgent)
		if err != nil || addon.Tuner() && agent != "" {
			return ErrInvalidUserAgent
		}
	}
	var list downloaded
	refetched := changes.Account != nil || agent != current.UserAgent
	if refetched {
		account, known := accountOf(addon.Kind, address), addon.Network
		if changes.Account != nil {
			account = *changes.Account
			account.Kind = addon.Kind
			// What an Xtream account's edit leaves out keeps its current
			// value: the server, the username and the password, each. An
			// address alone is a playlist's, and gives an account nothing.
			if account.Kind == addons.KindXtream {
				left := func(value string) bool { return strings.TrimSpace(value) == "" }
				if left(account.Server) && left(account.Username) && left(account.Password) {
					return ErrInvalidAddress
				}
				kept := accountOf(addon.Kind, addon.ManifestURL)
				if left(account.Server) {
					account.Server = kept.Server
				}
				if left(account.Username) {
					account.Username = kept.Username
				}
				if left(account.Password) {
					account.Password = kept.Password
				}
			}
			if address, err = account.address(); err != nil {
				return err
			}
			account, known = accountOf(addon.Kind, address), ""
		}
		account.UserAgent = agent
		if list, err = s.located(ctx, account, confined, known, partsOf(options)); err != nil {
			return err
		}
		if list.tuner != nil {
			if err := s.tunerTaken(ctx, list.tuner.DeviceID, &id); err != nil {
				return err
			}
		}
	} else if addon.Kind == addons.KindXtream {
		// The parts of an Xtream account turned on are downloaded first;
		// those of an M3U playlist were stored with it.
		if need := partsOf(options).missing(partsOf(current.Options)); need.any() {
			account := accountOf(addon.Kind, address)
			account.UserAgent = agent
			if list, err = s.fetchCached(ctx, account, confined, addon.Network, need, false); err != nil {
				return err
			}
		}
	}
	at := s.now()
	_, err = s.addons.Update(ctx, scope, id, addon.Kind, address, renamed(addon.Manifest, name), func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE iptv_sources SET ("+optionColumns+", user_agent) = ($2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17) WHERE addon_id = $1",
			append(append([]any{id}, options.values()...), agent)...); err != nil {
			return err
		}
		if err := s.stored(ctx, tx, id, list, at); err != nil {
			return err
		}
		if refetched || changes.Options != nil {
				return s.reconcile(ctx, tx, id, at, list.liveCategoryOrder)
		}
		return nil
	})
	if err == nil && (refetched || changes.Options != nil) {
		s.analyzeTitles(ctx)
		s.lineupChanged(ctx, id)
	}
	s.forget(id)
	return err
}

// checkKind checks options against the kind of source they are of: a tuner
// has live channels only, only a tuner keeps its favorites alone, and only
// an Xtream account's titles give the TMDB ids versions are grouped by,
// and the TMDB or IMDb ids its titles are described by in the background.
func (o Options) checkKind(kind string) error {
	tuner := kind == addons.KindHDHomeRun
	if tuner && (o.Movies || o.Series || !o.LiveTv) || !tuner && o.FavoritesOnly || kind != addons.KindXtream && (o.TitleVersions || o.DescribeAfterDownload) {
		return ErrInvalidOptions
	}
	return nil
}

// ErrTunerAdded reports a tuner that is a source already.
var ErrTunerAdded = errors.New("the tuner is a source already")

// tunerTaken reports ErrTunerAdded when another source than self is the
// tuner of device: its tuners would be counted twice.
func (s *Service) tunerTaken(ctx context.Context, device string, self *accounts.ID) error {
	if device == "" {
		return nil
	}
	var taken bool
	err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM iptv_sources i JOIN addons a ON a.id = i.addon_id
		WHERE a.kind = $1 AND i.tuner_device = $2 AND a.id IS DISTINCT FROM $3)`, addons.KindHDHomeRun, device, self).Scan(&taken)
	if err == nil && taken {
		err = ErrTunerAdded
	}
	return err
}

// interval is how long a list or guide fetched is kept: the settings'
// LiveTvRefreshHours.
func (s *Service) interval() time.Duration {
	return time.Duration(s.settings().LiveTvRefreshHours) * time.Hour
}

// Due reports whether a list or guide last tried at checked is due at now:
// at retry after a failure, else once interval passed.
func Due(checked, retry *time.Time, interval time.Duration, now time.Time) bool {
	switch {
	case retry != nil:
		return !now.Before(*retry)
	case checked != nil:
		return now.Sub(*checked) >= interval
	}
	return true
}

// lineupChanged forgets a source's shown channels and tells OnChange,
// then UseDescribe while the source describes its titles after each
// download.
func (s *Service) lineupChanged(ctx context.Context, source accounts.ID) {
	s.forget(source)
	if s.changed != nil {
		s.changed(ctx, source)
	}
	s.describeChanged(ctx, source)
}

// Refresh fetches a source's list again now and reconciles its line-up.
// How it went is stored with the source; the error is only for an
// unknown source or the database.
func (s *Service) Refresh(ctx context.Context, scope addons.Scope, id accounts.ID, confined bool) error {
	current, err := s.source(ctx, scope, id)
	if err != nil {
		return err
	}
	return s.refresh(ctx, current.Addon, confined)
}

// RefreshDue fetches the lists not fetched for the settings'
// LiveTvRefreshHours, or whose failure's backoff ended (see Backoff), or
// every list when all is set, one after the other, of the enabled sources
// of every scope. A list that is a file of the server is read again as
// soon as it changed, or became unreadable (see serverfile.Changed). A
// source that does not tell yet where it is (see addons.Network) is due
// too, unless its last fetch failed: its list tells it.
func (s *Service) RefreshDue(ctx context.Context, all bool) error {
	return s.refreshDue(ctx,all,false)
}

// RefreshPending uses the existing fetched_at/next_try_at state and the
// original importer. It survives restart without another job database.
func(s *Service)RefreshPending(ctx context.Context)error{return s.refreshDue(ctx,false,true)}
func(s *Service)refreshDue(ctx context.Context,all,pending bool)error{
	rows, err := s.db.Query(ctx, `SELECT a.id, a.kind, a.manifest_url, a.manifest, a.enabled, a.refreshed_at, coalesce(a.name, ''),
		`+addons.MemberSQL("a")+`, coalesce(a.network, ''), i.checked_at, i.next_try_at, i.error
		FROM iptv_sources i JOIN addons a ON a.id = i.addon_id LEFT JOIN users u ON u.id=a.owner_id
		WHERE a.enabled AND (u.provider_issuer IS DISTINCT FROM $2 OR (NOT u.is_disabled AND (u.ends_at IS NULL OR u.ends_at>now())))
		AND (NOT $1 OR (u.provider_issuer=$2 AND i.fetched_at IS NULL))`,pending,accounts.MegaOTTIssuer)
	if err != nil {
		return err
	}
	type due struct {
		addon    addons.Addon
		confined bool
		checked  *time.Time
		failure  string
		now      bool
	}
	var list []due
	var d due
	var manifestJSON []byte
	var retry *time.Time
	var checked *time.Time
	if _, err := pgx.ForEachRow(rows, []any{&d.addon.ID, &d.addon.Kind, &d.addon.ManifestURL, &manifestJSON, &d.addon.Enabled,
		&d.addon.RefreshedAt, &d.addon.ChosenName, &d.confined, &d.addon.Network, &checked, &retry, &d.failure}, func() error {
		// A list whose address the key cannot decrypt is not fetched: it
		// counts as not set (see addons.Sealing).
		if d.addon.ManifestURL = s.addons.OpenAddress(d.addon.ManifestURL); d.addon.ManifestURL == "" {
			return nil
		}
		d.now = all || Due(checked, retry, s.interval(), s.now()) || d.addon.Network == "" && retry == nil
		// The time is copied: the next row is scanned where it is.
		d.checked = nil
		if checked != nil {
			at := *checked
			d.checked = &at
		}
		if _, file := serverfile.Path(d.addon.ManifestURL); !d.now && !file {
			return nil
		}
		d.addon.Manifest = stremio.Manifest{}
		if err := json.Unmarshal(manifestJSON, &d.addon.Manifest); err != nil {
			return err
		}
		list = append(list, d)
		return nil
	}); err != nil {
		return err
	}
	for _, d := range list {
		if !d.now && !serverfile.Changed(d.addon.ManifestURL, d.checked, d.failure == errorFileUnreadable) {
			continue
		}
		if err := s.refresh(ctx, d.addon, d.confined); err != nil {
			return err
		}
	}
	return nil
}

// refresh fetches a source's list, stores it and reconciles the line-up,
// once at a time for each source; a failure keeps the last list. confined
// tells a member's source; any other is read where it is, which the list
// tells again (see located).
func (s *Service) refresh(ctx context.Context, addon addons.Addon, confined bool) error {
	_, err, _ := s.flight.Do(addon.ID.String(), func() (any, error) {
		if confined&&addon.Kind==addons.KindXtream{
			if err:=s.acquireCatalog(ctx);err!=nil{return nil,err};defer s.releaseCatalog()
		}
		// Bind a commercial refresh to the exact authorization generation
		// observed before downloading. A revoke followed by a renewal must
		// not publish a catalogue downloaded under the old authorization.
		var commercial, permitted bool
		var epoch int64
		if err := s.db.QueryRow(ctx, `SELECT coalesce(u.provider_issuer=$2,false), coalesce(u.subscription_epoch,0),
			u.provider_issuer IS DISTINCT FROM $2 OR (a.enabled AND NOT u.is_disabled AND (u.ends_at IS NULL OR u.ends_at>clock_timestamp()))
			FROM addons a LEFT JOIN users u ON u.id=a.owner_id WHERE a.id=$1`, addon.ID, accounts.MegaOTTIssuer).Scan(&commercial, &epoch, &permitted); err != nil {
			return nil, err
		}
		if !permitted {
			return nil, nil
		}
		at := s.now()
		options, err := loadOptions(ctx, s.db, addon.ID)
		if err != nil {
			return nil, err
		}
		account, err := s.storedAccount(ctx, addon)
		if err != nil {
			return nil, err
		}
		list, err := s.located(ctx, account, confined, addon.Network, partsOf(options))
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			code := failureCode(err)
			var after time.Duration
			if limited, ok := errors.AsType[*RateLimitError](err); ok {
				after = limited.RetryAfter
			}
			var failures int
			if err := s.db.QueryRow(ctx, "SELECT failures FROM iptv_sources WHERE addon_id = $1", addon.ID).Scan(&failures); err != nil {
				return nil, err
			}
			next := at.Add(Backoff(failures+1, s.interval(), after))
			s.logger.Warn("An IPTV channel list could not be fetched", "source", addon.LogName(), "reason", code, "retry", next.Sub(at).Round(time.Second))
			_, err := s.db.Exec(ctx, `UPDATE iptv_sources SET checked_at = $2, error = $3, failures = failures + 1, next_try_at = $4
				WHERE addon_id = $1 AND (NOT $5::boolean OR EXISTS (
					SELECT 1 FROM addons a JOIN users u ON u.id=a.owner_id
					WHERE a.id=$1 AND a.enabled AND u.provider_issuer=$6 AND u.subscription_epoch=$7
					AND NOT u.is_disabled AND (u.ends_at IS NULL OR u.ends_at>clock_timestamp())))`,
				addon.ID, at, code, next, commercial, accounts.MegaOTTIssuer, epoch)
			return nil, err
		}
		published:=false
		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
			var currentCommercial, permitted bool
			var currentEpoch int64
			if e := tx.QueryRow(ctx, `SELECT coalesce(u.provider_issuer=$2,false), coalesce(u.subscription_epoch,0),
				u.provider_issuer IS DISTINCT FROM $2 OR (a.enabled AND NOT u.is_disabled AND (u.ends_at IS NULL OR u.ends_at>clock_timestamp()))
				FROM addons a LEFT JOIN users u ON u.id=a.owner_id WHERE a.id=$1 FOR UPDATE OF a`, addon.ID, accounts.MegaOTTIssuer).Scan(&currentCommercial, &currentEpoch, &permitted); e != nil {
				return e
			}
			if !permitted || currentCommercial != commercial || (commercial && currentEpoch != epoch) {
				return nil
			}
			if err := s.stored(ctx, tx, addon.ID, list, at); err != nil {
				return err
			}
			if err := s.reconcile(ctx, tx, addon.ID, at, list.liveCategoryOrder); err != nil {
				return err
			}
			// Recheck after COPY and reconciliation, including the original
			// authorization epoch. Lock the owner through publication.
			if commercial {
				var active bool
				err := tx.QueryRow(ctx, `SELECT NOT u.is_disabled AND (u.ends_at IS NULL OR u.ends_at > clock_timestamp())
					FROM users u JOIN addons a ON a.owner_id=u.id
					WHERE a.id=$1 AND a.enabled AND u.provider_issuer=$2 AND u.subscription_epoch=$3
					FOR SHARE OF u`, addon.ID, accounts.MegaOTTIssuer, epoch).Scan(&active)
				if errors.Is(err, pgx.ErrNoRows) {
					return errPublicationRevoked
				}
				if err != nil {
					return err
				}
				if !active {
					return errPublicationRevoked
				}
			}
			published = true
			return nil
		})
		if errors.Is(err, errPublicationRevoked) {
			return nil, nil
		}
		if err == nil && published {
			s.analyzeTitles(ctx)
			s.lineupChanged(ctx, addon.ID)
		}
		return nil, err
	})
	return err
}

// NativeAccount is for trusted internal provisioning, never for a client
// response or a log. The original source address and User-Agent are opened
// only after verifying ownership of the source.
func (s *Service) NativeAccount(ctx context.Context, scope addons.Scope, id accounts.ID) (Account, error) {
	addon, err := s.addons.InScope(ctx, scope, id)
	if err != nil {
		return Account{}, err
	}
	if addon.Kind != addons.KindXtream {
		return Account{}, ErrInvalidAddress
	}
	return s.storedAccount(ctx, addon)
}

// storedAccount reads back a source's account: the one its address
// stores (see accountOf), with its User-Agent.
func (s *Service) storedAccount(ctx context.Context, addon addons.Addon) (Account, error) {
	account := accountOf(addon.Kind, addon.ManifestURL)
	err := s.db.QueryRow(ctx, "SELECT user_agent FROM iptv_sources WHERE addon_id = $1", addon.ID).Scan(&account.UserAgent)
	return account, err
}

// storeDownload stores the parts a download brought: its list's entries,
// an Xtream account's movies and series.
func storeDownload(ctx context.Context, tx pgx.Tx, source accounts.ID, list downloaded, at time.Time, seal artworkSealer) error {
	if list.got.live {
		if err := storeList(ctx, tx, source, list.entries, at, seal); err != nil {
			return err
		}
	}
	if list.got.any() {
		if _, err := tx.Exec(ctx, "UPDATE iptv_sources SET checked_at = $2, fetched_at = $2, error = '', failures = 0, next_try_at = NULL WHERE addon_id = $1", source, at); err != nil {
			return err
		}
	}
	if list.tuner != nil {
		if err := storeTuner(ctx, tx, source, *list.tuner); err != nil {
			return err
		}
	}
	if !list.xtream {
		return nil
	}
	if list.connections != nil {
		if _, err := tx.Exec(ctx, "UPDATE iptv_sources SET max_connections = $2 WHERE addon_id = $1", source, *list.connections); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, "UPDATE iptv_sources SET timezone = $2 WHERE addon_id = $1", source, list.timezone); err != nil {
		return err
	}
	if list.got.movies {
		if err := storeTitles(ctx, tx, source, typeMovie, list.movies, nil, seal); err != nil {
			return err
		}
	}
	if list.got.series {
		if err := storeTitles(ctx, tx, source, typeSeries, list.series, nil, seal); err != nil {
			return err
		}
	}
	return nil
}

// storeList replaces a source's stored list with a list fetched at at.
func storeList(ctx context.Context, tx pgx.Tx, source accounts.ID, entries []Entry, at time.Time, seal artworkSealer) error {
	if addons.SubscriptionSourceID(source) && len(entries) > 0 && seal == nil {
		return errDetailArtworkUnsealed
	}
	if _, err := tx.Exec(ctx, "DELETE FROM iptv_entries WHERE addon_id = $1", source); err != nil {
		return err
	}
	keys := map[string]bool{}
	rows := make([][]any, 0, len(entries))
	for _, e := range entries {
		key := entryKey(e)
		for n := 2; keys[key]; n++ {
			key = entryKey(e) + "-" + strconv.Itoa(n)
		}
		keys[key] = true
		headers := e.Headers
		if headers == nil {
			headers = map[string]string{}
		}
		var number *int
		if e.Number > 0 {
			number = &e.Number
		}
		kind := cmp.Or(e.Kind, kindLive)
		var season, episode *int
		if kind == KindEpisode {
			season, episode = &e.Season, &e.Episode
		}
		// Fingerprint the original entries, not randomized ciphertext.
		// Only the rows written by COPY contain sealed artwork.
		logo := e.Logo
		if seal != nil {
			var err error
			if logo, err = seal(logo); err != nil {
				return err
			}
		}
		rows = append(rows, []any{source, key, len(rows) + 1, e.Name, number, logo, e.Group, e.GuideID, e.URL, headers, kind, e.Series, season, episode,
			e.Catchup.Type, e.Catchup.Days, e.Catchup.Source, e.GuideNumber, e.Favorite, e.Protection})
	}
	shared, err := storeCommercialLive(ctx, tx, source, entries, rows)
	if err != nil { return err }
	if !shared {
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"iptv_entries"},
		[]string{"addon_id", "key", "position", "name", "number", "logo", "group_title", "guide_id", "url", "headers", "kind", "series_name", "season", "episode",
			"catchup", "catchup_days", "catchup_source", "guide_number", "favorite", "protection"},
		pgx.CopyFromRows(rows)); err != nil {
		return err
	}
	}
	_, err = tx.Exec(ctx, "UPDATE iptv_sources SET checked_at = $2, fetched_at = $2, error = '', failures = 0, next_try_at = NULL WHERE addon_id = $1", source, at)
	return err
}

// entryKey identifies an entry within its source: by the provider's own
// identifier, else by its name, group and guide identifier, which keep an
// entry's identity when its address, holding credentials, changes.
func entryKey(e Entry) string {
	if e.ID != "" {
		return e.ID
	}
	sum := sha256.Sum256([]byte(e.Name + "\x00" + e.Group + "\x00" + e.GuideID))
	return hex.EncodeToString(sum[:8])
}

// ensureLineup reconciles a source's line-up once, for a source added
// before line-ups existed.
func (s *Service) ensureLineup(ctx context.Context, source accounts.ID) error {
	var pending bool
	err := s.db.QueryRow(ctx, "SELECT lineup_at IS NULL FROM iptv_sources WHERE addon_id = $1", source).Scan(&pending)
	if errors.Is(err, pgx.ErrNoRows) {
		return addons.ErrNotFound
	}
	if err != nil || !pending {
		return err
	}
	_, err, _ = s.flight.Do("lineup "+source.String(), func() (any, error) {
		return nil, pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.reconcile(ctx, tx, source, s.now()) })
	})
	if err == nil {
		s.lineupChanged(ctx, source)
	}
	return err
}

// Source describes one of the scope's IPTV sources.
func (s *Service) Source(ctx context.Context, scope addons.Scope, id accounts.ID) (Source, error) {
	return s.source(ctx, scope, id)
}

// shownSQL selects, joined as l with its category as c, the channels apps
// show: enabled, in an enabled category, with an enabled stream that Polyfin
// can play (see playableSQL). A channel whose every enabled stream names
// a DRM Polyfin does not support stays out of apps.
const shownSQL = `l.enabled AND c.enabled AND EXISTS (SELECT 1 FROM iptv_streams s
	LEFT JOIN vivoapk_iptv_entries e ON e.addon_id = s.addon_id AND e.key = s.key
	WHERE s.addon_id = l.addon_id AND s.channel_id = l.id AND s.enabled AND ` + playableSQL + `)`

// playableSQL tells a stream s, joined with its entry as e, whose list
// names no licence Polyfin cannot have (see drm.Protection.Unsupported). A
// custom stream has no entry, so names none.
const playableSQL = `coalesce(e.protection->>'license', '') IN ('', '` + drm.ClearKey + `')`

func (s *Service) source(ctx context.Context, scope addons.Scope, id accounts.ID) (Source, error) {
	list, err := s.addons.Addons(ctx, scope)
	if err != nil {
		return Source{}, err
	}
	index := slices.IndexFunc(list, func(a addons.Addon) bool { return a.ID == id && a.IPTV() })
	if index < 0 {
		return Source{}, addons.ErrNotFound
	}
	if err := s.ensureLineup(ctx, id); err != nil {
		return Source{}, err
	}
	source := Source{Addon: list[index]}
	o := &source.Options
	var retry *time.Time
	err = s.db.QueryRow(ctx, `SELECT checked_at, fetched_at, error, next_try_at, max_connections, user_agent, `+optionColumns+`,
		(SELECT count(*) FROM vivoapk_iptv_entries WHERE addon_id = $1) FROM iptv_sources WHERE addon_id = $1`, id).
		Scan(append(append([]any{&source.CheckedAt, &source.FetchedAt, &source.Error, &retry, &source.MaxConnections, &source.UserAgent}, o.fields()...),
			&source.Channels)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Source{}, addons.ErrNotFound
	}
	if err != nil {
		return Source{}, err
	}
	if retry != nil {
		source.NextAt = retry
	} else if source.CheckedAt != nil {
		next := source.CheckedAt.Add(s.interval())
		source.NextAt = &next
	}
	n := &source.Lineup
	err = s.db.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM iptv_categories WHERE addon_id = $1),
		(SELECT count(*) FROM iptv_categories WHERE addon_id = $1 AND enabled),
		count(*), count(*) FILTER (WHERE l.enabled), count(*) FILTER (WHERE `+shownSQL+`),
		count(*) FILTER (WHERE m.guide_id IS NOT NULL), count(*) FILTER (WHERE `+shownSQL+` AND `+archiveSQL+` IS NOT NULL)
		FROM iptv_lineup l JOIN iptv_categories c ON c.id = coalesce(l.moved_to, l.category_id)
		LEFT JOIN live_guide_maps m ON m.addon_id = l.addon_id AND m.catalog_type = 'tv' AND m.catalog_id = $2 AND m.channel_id = l.item_id
		WHERE l.addon_id = $1`, id, catalogID).Scan(&n.Categories, &n.EnabledCategories, &n.Channels, &n.EnabledChannels, &n.ShownChannels, &n.Mapped,
		&n.Archived)
	n.Unmapped = n.Channels - n.Mapped
	if err != nil {
		return Source{}, err
	}
	source.VOD, err = s.vodCounts(ctx, id)
	if err == nil && source.Addon.Tuner() {
		t := &TunerState{Scan: s.scanState(id)}
		err = s.db.QueryRow(ctx, "SELECT tuner_device, tuner_model, tuner_failure, tuner_failed_at FROM iptv_sources WHERE addon_id = $1", id).
			Scan(&t.Device, &t.Model, &t.Failure, &t.FailedAt)
		source.Tuner = t
	}
	return source, err
}

// forget drops what is remembered of a source's channels, and the counts
// of its titles described (see DescribedLately).
func (s *Service) forget(source accounts.ID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.shown, source)
	delete(s.archives, source)
	delete(s.described, source)
}

// channelColumns are what a channel's meta is made of, from l joined with
// its source as i and its category as c. A tuner's channel without a fixed
// number shows the tuner's ("5.1") while the source keeps the provider's.
const channelColumns = `l.id, coalesce(l.name, l.provider_name), coalesce(l.logo, l.provider_logo), l.description,
	coalesce(c.name, c.provider_name), coalesce(l.number, CASE WHEN i.numbering = 'provider' THEN l.provider_number END, 0), l.guide_id,
	CASE WHEN l.number IS NULL AND i.numbering = 'provider' THEN l.provider_guide_number ELSE '' END, c.key`

const channelJoins = `FROM iptv_lineup l JOIN iptv_sources i ON i.addon_id = l.addon_id
	JOIN iptv_categories c ON c.id = coalesce(l.moved_to, l.category_id)`

func (s *Service) scanMeta(source accounts.ID, row pgx.Row) (stremio.Meta, error) {
	var id, name, logo, description, category, guide, guideNumber, group string
	var number int
	if err := row.Scan(&id, &name, &logo, &description, &category, &number, &guide, &guideNumber, &group); err != nil {
		return stremio.Meta{}, err
	}
	if addons.SubscriptionSourceID(source) {
		logo = s.addons.OpenAddress(logo)
	}
	meta := stremio.Meta{ID: prefix(source) + id, Type: "tv", Name: name, Logo: logo, Description: description, ChannelNumber: number, GuideID: guide,
		GuideNumber: guideNumber, ChannelGroup: group}
	if category != "" {
		meta.Genres = stremio.Names{category}
	}
	return meta, nil
}

// Channels lists the channels a source shows, in its line-up's order
// (category, then channel), as its live TV catalog's entries: their
// category is their genre, their number the fixed one, else the
// provider's unless the source numbers by place.
func (s *Service) Channels(ctx context.Context, source accounts.ID) ([]stremio.Meta, error) {
	s.mu.Lock()
	metas, ok := s.shown[source]
	s.mu.Unlock()
	if ok {
		return metas, nil
	}
	if err := s.ensureLineup(ctx, source); err != nil {
		return nil, err
	}
	result, err, _ := s.flight.Do("channels "+source.String(), func() (any, error) {
		rows, err := s.db.Query(ctx, "SELECT "+channelColumns+" "+channelJoins+" WHERE l.addon_id = $1 AND i.live_tv AND "+shownSQL+
			" ORDER BY c.position, l.sort, l.id", source)
		if err != nil {
			return nil, err
		}
		metas, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (stremio.Meta, error) { return s.scanMeta(source, row) })
		if err != nil {
			return nil, err
		}
		if metas == nil {
			metas = []stremio.Meta{}
		}
		s.mu.Lock()
		s.shown[source] = metas
		s.mu.Unlock()
		return metas, nil
	})
	if err != nil {
		return nil, err
	}
	return result.([]stremio.Meta), nil
}

// MappingChannels lists every channel of a source's line-up, shown or not,
// in line-up order, for mapping them to guide channels.
func (s *Service) MappingChannels(ctx context.Context, source accounts.ID) ([]stremio.Meta, error) {
	if err := s.ensureLineup(ctx, source); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, "SELECT "+channelColumns+" "+channelJoins+" WHERE l.addon_id = $1 ORDER BY c.position, l.sort, l.id", source)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (stremio.Meta, error) { return s.scanMeta(source, row) })
}

// Logo finds the logo a line-up channel shows, by its item identifier,
// shown or not, so that the admin app shows every channel's: the
// administrator's, else the provider's. confined tells whether it is
// downloaded from public addresses only: the provider's as what its
// source names is (see addons.Addon.Confined); one chosen for the channel
// as who chose it may, a member's alone confined. A channel no line-up
// has is stremio.ErrNotFound.
func (s *Service) Logo(ctx context.Context, item accounts.ID) (string, bool, error) {
	var logo string
	var confined bool
	err := s.db.QueryRow(ctx, `SELECT coalesce(l.logo, l.provider_logo),
		CASE WHEN l.logo IS NOT NULL THEN `+addons.MemberSQL("a")+` ELSE `+addons.ConfinedSQL("a")+` END
		FROM iptv_lineup l JOIN addons a ON a.id = l.addon_id WHERE l.item_id = $1`, item).Scan(&logo, &confined)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, stremio.ErrNotFound
	}
	return s.addons.OpenAddress(logo), confined, err
}

// ChannelSource finds the source whose line-up has a channel, by its item
// identifier, shown or not. A channel no line-up has is
// stremio.ErrNotFound.
func (s *Service) ChannelSource(ctx context.Context, item accounts.ID) (accounts.ID, error) {
	var source accounts.ID
	err := s.db.QueryRow(ctx, "SELECT addon_id FROM iptv_lineup WHERE item_id = $1", item).Scan(&source)
	if errors.Is(err, pgx.ErrNoRows) {
		return accounts.ID{}, stremio.ErrNotFound
	}
	return source, err
}

// Meta describes a channel, a movie or a series of a source by its
// Stremio identifier, while it shows: the others play no more than they
// are listed (see titleMeta for movies and series).
func (s *Service) Meta(ctx context.Context, source accounts.ID, id string) (stremio.Meta, error) {
	key, ok := strings.CutPrefix(id, prefix(source))
	if !ok {
		return stremio.Meta{}, stremio.ErrNotFound
	}
	if movie, ok := strings.CutPrefix(key, "vod:"); ok {
		return s.titleMeta(ctx, source, typeMovie, movie)
	}
	if series, ok := strings.CutPrefix(key, "series:"); ok {
		return s.titleMeta(ctx, source, typeSeries, series)
	}
	meta, err := s.scanMeta(source, s.db.QueryRow(ctx, "SELECT "+channelColumns+" "+channelJoins+" WHERE l.addon_id = $1 AND l.id = $2 AND i.live_tv AND "+shownSQL,
		source, key))
	if errors.Is(err, pgx.ErrNoRows) {
		return stremio.Meta{}, stremio.ErrNotFound
	}
	return meta, err
}

// streamOrder orders a channel's streams s: the administrator's order,
// then the provider's (best quality first).
const streamOrder = `(s.sort IS NULL), s.sort, s.rank, s.key`

// Streams lists the enabled streams of a channel that shows, best first:
// its entries' addresses, requested with the headers their list gives and
// the source's User-Agent (see streamAgent), with how their list says
// they are encrypted, and its custom streams. Each is labelled by its
// quality. Streams that failed last (see ReportStream) come after the
// others, and those found dead or silent are left out until their backoff
// ends (see hidden). A replay's stream is its programme's address in the
// provider's archive (see ReplayID).
func (s *Service) Streams(ctx context.Context, source accounts.ID, id string) ([]stremio.Stream, error) {
	if key, ok := strings.CutPrefix(id, prefix(source)); ok && playsAsVOD(key) {
		return s.vodStreams(ctx, source, key)
	} else if ok && strings.HasPrefix(key, replayKey) {
		return s.replayStreams(ctx, source, key)
	}
	meta, err := s.Meta(ctx, source, id)
	if errors.Is(err, stremio.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("IPTV channel: %w", err)
	}
	agent, err := s.streamAgent(ctx, source)
	if err != nil {
		return nil, err
	}
	// A custom stream's address is its owner's choice, not the source's:
	// it is reached as that owner may (see stremio.Stream.Confined).
	rows, err := s.db.Query(ctx, `SELECT s.label, coalesce(s.custom_url, e.url), coalesce(e.headers, '{}'), e.protection,
		coalesce(s.health_url, ''), s.ok_at, s.failure, s.failed_at, s.failures, s.custom_url IS NOT NULL,
		(SELECT `+addons.MemberSQL("a")+` FROM addons a WHERE a.id = s.addon_id) FROM iptv_streams s
		LEFT JOIN vivoapk_iptv_entries e ON e.addon_id = s.addon_id AND e.key = s.key
		WHERE s.addon_id = $1 AND s.channel_id = $2 AND s.enabled AND (s.custom_url IS NOT NULL OR e.url IS NOT NULL)
		ORDER BY `+streamOrder, source, strings.TrimPrefix(id, prefix(source)))
	if err != nil {
		return nil, err
	}
	var healthy, failing []stremio.Stream
	now := s.now()
	var label, address, checked string
	var headers map[string]string
	var protection *drm.Protection
	var h health
	var custom, member bool
	if _, err := pgx.ForEachRow(rows, []any{&label, &address, &headers, &protection, &checked, &h.okAt, &h.failure, &h.failedAt, &h.failures,
		&custom, &member}, func() error {
		address = s.addons.OpenAddress(address)
		if address == "" {
			headers, protection = nil, nil
			return nil
		}
		stream := stremio.Stream{Name: meta.Name, Description: label, URL: address, Protection: protection}
		if custom {
			stream.Confined = new(member)
		}
		agent.apply(&stream, headers)
		switch {
		case checked != addressHash(address) || h.failure == nil:
			healthy = append(healthy, stream)
		case !h.hidden(now):
			failing = append(failing, stream)
		}
		// pgx decodes JSON into the map given: each row starts empty.
		headers, protection = nil, nil
		return nil
	}); err != nil {
		return nil, err
	}
	return append(healthy, failing...), nil
}

func(s *Service)acquireCatalog(ctx context.Context)error{
 select{case s.catalogSlot<-struct{}{}:return nil;case <-ctx.Done():return ctx.Err()}
}
func(s *Service)releaseCatalog(){<-s.catalogSlot}

// A revoked subscription cannot publish a downloaded catalogue.
var errPublicationRevoked = errors.New("subscription revoked before catalogue publication")
