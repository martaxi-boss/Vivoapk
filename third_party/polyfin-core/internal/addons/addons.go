// Package addons stores the Stremio and Eclipse addons of the server and of
// each user, and which of their catalogs are shown as libraries.
package addons

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/eclipse"
	"github.com/moodiness/polyfin/internal/secrets"
	"github.com/moodiness/polyfin/internal/serverfile"
	"github.com/moodiness/polyfin/internal/stremio"
)

// DefaultLibraries bounds how many libraries a scope gets automatically when
// addons are installed; it is not a limit on the libraries an administrator
// enables. Each library adds a row to the home screen of Jellyfin apps, but
// a live TV catalog, whose channels go to Live TV: those are not counted,
// and always become libraries (see RowLibrary).
const DefaultLibraries = 20

// MaxLibraryItems bounds the titles a library may be set to list at most,
// as the server's catalog limit is bounded.
const MaxLibraryItems = 20000

var (
	ErrNotFound           = errors.New("addon not found")
	ErrExists             = errors.New("addon already installed")
	ErrInvalidOrder       = errors.New("the order must list every addon of the scope once")
	ErrInvalidLibrary     = errors.New("unknown or unbrowsable catalog")
	ErrInvalidLibraryName = errors.New("library names are 1 to 64 printable characters")
	// ErrInvalidLibraryGenre reports a genre a catalog does not offer, or a
	// genre given to a catalog that takes none (see Filterable).
	ErrInvalidLibraryGenre = errors.New("a library's genre is one its catalog offers")
	// ErrInvalidLibraryMaxItems reports a maximum outside 1 to
	// MaxLibraryItems, or given to a catalog that takes none.
	ErrInvalidLibraryMaxItems = errors.New("a library's maximum is a whole number from 1 to 20,000")
	ErrInvalidGuideURL        = errors.New("guide addresses are http or https URLs of at most 4096 characters, or files of the server")
	ErrTooManyGuides          = errors.New("a live TV catalog has at most 10 guides")
	ErrInvalidGuide           = errors.New("unknown guide")
	// ErrNotStremio reports an IPTV source asked for a manifest.
	ErrNotStremio = errors.New("not a Stremio addon")
	// ErrNotEclipse reports settings given to an addon that has none.
	ErrNotEclipse = errors.New("not an Eclipse addon")
	// ErrInvalidLanguage reports a language given to an addon that is no
	// language code, or to one that takes none (see SetLanguage).
	ErrInvalidLanguage = errors.New("invalid addon language")
	// ErrKindChanged reports a new address of an addon that serves another
	// kind of addon than it did.
	ErrKindChanged = errors.New("the address serves another kind of addon")
	// ErrInvalidUsedBy reports a Used by setting given to a user's own
	// addon, or naming a group or a user that does not exist.
	ErrInvalidUsedBy = errors.New("invalid Used by setting")
	// ErrUsedByEveryone reports a group given to, or taken from, a server
	// addon used by everyone, whose Used by lists no one (see SetGroupUse).
	ErrUsedByEveryone = errors.New("the addon is used by everyone")
	// ErrInvalidName reports an addon's name longer than MaxNameLength or
	// not printable.
	ErrInvalidName = errors.New("addon names are 1 to 64 printable characters")
	// ErrNotRenamable reports a name given to one of Polyfin's own
	// sources, which their own settings name (see SetName).
	ErrNotRenamable = errors.New("only Stremio and Eclipse addons take a name of their own")
)

// MaxNameLength bounds, in characters, the name an addon is given.
const MaxNameLength = 64

// Scope owns addons: the server (no owner) or one user.
type Scope struct {
	Owner *accounts.ID
}

// Shared is the scope of the server's addons.
func Shared() Scope { return Scope{} }

// Personal is the scope of a user's own addons.
func Personal(user accounts.ID) Scope { return Scope{Owner: &user} }

// Kinds of addons: Stremio addons and Eclipse music addons, installed from
// their manifest, Polyfin's own IPTV sources, an M3U playlist, an Xtream
// Codes account or an HDHomeRun tuner, which answer as an addon with one
// live TV catalog (see package iptv), and its local folders, which answer
// as an addon with one catalog of the titles their files were matched to
// (see package localfiles).
const (
	KindStremio   = "stremio"
	KindEclipse   = "eclipse"
	KindM3U       = "m3u"
	KindXtream    = "xtream"
	KindHDHomeRun = "hdhomerun"
	KindLocal     = "local"
)

// Addon is an installed Stremio or Eclipse addon, an IPTV source or a
// local folder. For an IPTV source, ManifestURL is the address of its
// list, which embeds its credentials, and Manifest describes its live TV
// catalog. For a local folder, ManifestURL is the folder's path in the
// container. For an Eclipse addon, Music is its manifest, Manifest what
// libraries see of it (its name, icon and catalog rows, and
// eclipse.MyMusic, see eclipse.Manifest.Stremio), and Settings the values
// chosen for its settings. A local music folder has a Music manifest too,
// which its catalog rows give (see localMusic). ManifestURL is empty for
// an address stored encrypted that POLYFIN_SECRET_KEY cannot decrypt (see
// Sealing): it counts as not set, as other secrets do.
type Addon struct {
	ID          accounts.ID
	Kind        string
	ManifestURL string
	Manifest    stremio.Manifest
	Music       *eclipse.Manifest
	Settings    map[string]string
	Enabled     bool
	RefreshedAt time.Time
	// ChosenName is the name a Stremio or Eclipse addon was given in
	// Polyfin, empty for its manifest's (see Name and SetName). A refresh
	// of its manifest keeps it.
	ChosenName string
	// LibraryKeys are the catalogs whose libraries keep the identifier
	// they took from another catalog key: the type and identifier their
	// catalog had when the library was made, before its type or its
	// identifier changed (see Library.Key and LibraryKey).
	LibraryKeys []KeptKey
	// NewCatalogs are the live TV catalogs a manifest downloaded again
	// added after the addon was installed, still in its manifest, and
	// those that were off when the server took up the mark (migration
	// new_catalogs): Polyfin makes no library of them on its own, and
	// Library.New tells them until a save of the libraries that showed
	// them (see store and SetLibraries).
	NewCatalogs []CatalogKey
	// Language is the language of the descriptions of a server addon, as
	// its manifest address configures it, empty for none: it describes
	// titles for the users who chose that language only, not for others
	// (see SetLanguage).
	Language string
	// UsedBy is who uses a server addon (see UsedBy); a user's own addon
	// is used by everyone, its owner being the only one to see it.
	UsedBy UsedBy
	// Network is where the addon is, as the connection that last read its
	// manifest or its list tells; empty when it is not told yet (see
	// Network and Confined).
	Network Network
	// titleCatalogs are its catalogs of other videos whose enabled library
	// shows their titles as movies and shows, or as movies (see
	// Library.ShowAs and ShowsTitles).
	titleCatalogs []catalogRef
}

// catalogRef names a catalog of an addon by its type and identifier.
type catalogRef struct {
	catalogType, catalogID string
}

// ShowsAsTitles reports whether the enabled library of the addon's catalog
// of other videos of catalogType and catalogID shows its titles as the
// movies and series they make (see ShowsTitles), wherever they are listed
// or found.
func (a Addon) ShowsAsTitles(catalogType, catalogID string) bool {
	return slices.Contains(a.titleCatalogs, catalogRef{catalogType, catalogID})
}

// UsedBy is who uses a server addon: everyone, the default, or only the
// groups and users listed, which may leave every administrator out. A
// user who does not use an addon gets nothing from it: no library, no
// title only it knows, no version, subtitle or channel.
type UsedBy struct {
	// Listed limits the addon to Groups and Users; unset, everyone uses
	// it, and the lists are empty.
	Listed bool
	Groups []accounts.ID
	Users  []accounts.ID
}

// Uses reports whether user uses an addon set to u: always while everyone
// does; otherwise when they are listed, or the group they belong to is,
// whether they follow its settings or keep their own. A request without a
// user, made with an API key or by the server's own work, uses every
// addon.
func (u UsedBy) Uses(user accounts.User) bool {
	if !u.Listed || user.ID == (accounts.ID{}) {
		return true
	}
	return slices.Contains(u.Users, user.ID) || user.GroupID != nil && slices.Contains(u.Groups, *user.GroupID)
}

// Name is the name Polyfin shows the addon under: the one it was given,
// else its manifest's.
func (a Addon) Name() string { return cmp.Or(a.ChosenName, a.Manifest.Name) }

// LogName names the addon in logs: its name, then its manifest's in
// parentheses when it was given another, so that a log still tells which
// addon it is.
func (a Addon) LogName() string {
	if a.ChosenName == "" || a.ChosenName == a.Manifest.Name {
		return a.Manifest.Name
	}
	return a.ChosenName + " (" + a.Manifest.Name + ")"
}

// Stremio reports whether the addon is a Stremio addon, whose resources
// are asked for over HTTP.
func (a Addon) Stremio() bool { return a.Kind == KindStremio }

// IPTV reports whether the addon is one of Polyfin's own IPTV sources.
func (a Addon) IPTV() bool {
	return a.Kind == KindM3U || a.Kind == KindXtream || a.Kind == KindHDHomeRun
}

// Tuner reports whether the addon is an HDHomeRun tuner, an IPTV source
// of the local network.
func (a Addon) Tuner() bool { return a.Kind == KindHDHomeRun }

// Local reports whether the addon is one of Polyfin's own local folders.
func (a Addon) Local() bool { return a.Kind == KindLocal }

// Eclipse reports whether the addon is an Eclipse music addon.
func (a Addon) Eclipse() bool { return a.Kind == KindEclipse && a.Music != nil }

// HasMusic reports whether the addon answers as an Eclipse addon: an
// Eclipse addon, or a local music folder.
func (a Addon) HasMusic() bool { return a.Music != nil }

// ConfigureURL is the address of the addon's configure page, and whether
// it has one: a Stremio or Eclipse addon whose manifest declares itself
// configurable, at a manifest URL ending in manifest.json (see
// stremio.ConfigureURL). IPTV sources and local folders have none. The
// address holds the addon's settings and keys: it is never logged.
func (a Addon) ConfigureURL() (string, bool) {
	if !a.Stremio() && !a.Eclipse() || !a.Manifest.BehaviorHints.Configurable {
		return "", false
	}
	return stremio.ConfigureURL(a.ManifestURL)
}

// Configurable reports whether the addon has a configure page (see
// ConfigureURL).
func (a Addon) Configurable() bool {
	_, ok := a.ConfigureURL()
	return ok
}

// ListsVersions reports whether the addon lists streams of movies or
// episodes: versions of titles, which the version rules order.
func (a Addon) ListsVersions() bool {
	return a.Manifest.ServesType("stream", "movie") || a.Manifest.ServesType("stream", "series")
}

// Library is a catalog of an addon of the scope, shown as a library when
// Enabled.
type Library struct {
	AddonID     accounts.ID
	AddonName   string
	Catalog     stremio.Catalog
	Name        *string
	Enabled     bool
	AddonActive bool
	// Key is the catalog type and identifier the library takes its
	// identifier from: those its catalog had when the library was made,
	// kept when its type or its identifier changed since, as a local
	// folder's type does when it holds something else (see
	// Addon.LibraryKey). Zero is read as the catalog's own.
	Key CatalogKey
	// Filterable tells that the library takes a Genre and MaxItems: a
	// catalog of titles or collections, not of live TV or music.
	Filterable bool
	// Genre is the genre an enabled library lists, one of its catalog's
	// GenreChoices, empty for the whole catalog. MaxItems is the most titles
	// it lists, and each of its collections, in place of the server's
	// catalog limit, lower or higher; 0 for that limit.
	Genre    string
	MaxItems int
	// HideInMenus leaves an enabled library out of the web player's top
	// bar, the bar's More menu and its side menu; it keeps its home screen
	// row, and other apps keep listing it. Always false for a live TV
	// catalog, which makes no menu entry, and for a disabled catalog.
	HideInMenus bool
	// SkipLocal leaves out of an enabled library of movies or series the
	// titles a local folder's library lists, by the same identifier, for
	// the users who see that folder's library (see library.view); always
	// false for a catalog that cannot (see Skippable). Skippable tells
	// whether it can.
	SkipLocal bool
	Skippable bool
	// ShowAs is how an enabled library shows its catalog's titles, one of
	// ShowAsChoices: ShowAsHomeVideos, ShowAsMoviesAndShows or
	// ShowAsMovies for a catalog of other videos, ShowAsListed or
	// ShowAsMoviesAndShows for a catalog of movies or series,
	// ShowAsMoviesAndShows, ShowAsShows or ShowAsMovies for an anime
	// catalog. Empty while none is chosen, or for a catalog that takes
	// none: a catalog of other videos is then shown as home videos until
	// Polyfin decides from its first page (see DecidedShowAs and
	// Store.DecideShowAs), an anime catalog as movies and shows, the
	// others as listed.
	ShowAs        string
	ShowAsChoices []string
	// New tells a live TV catalog that is not a library, which a manifest
	// downloaded again added after the addon was installed (see
	// Addon.NewCatalogs).
	New bool
	// Image is how an enabled library finds the image apps show on its
	// tile: LibraryImageNone, LibraryImageAutomatic or
	// LibraryImageGenerated. An image uploaded for the library's item wins
	// over all three (see library.LibraryImages).
	Image string
	// Guides are the XMLTV guides of an enabled live TV catalog, in order;
	// nil for any other library. GuideChannels counts the catalog's channels
	// when they were last mapped to guide channels, GuideMapped those mapped.
	Guides        []Guide
	GuideChannels int
	GuideMapped   int
}

// Filterable reports whether a catalog of addon takes a genre and a
// maximum as a library: catalogs of titles and collections do, live TV and
// music catalogs do not.
func Filterable(addon Addon, catalog stremio.Catalog) bool {
	return catalog.Type != "tv" && !addon.HasMusic()
}

// Skippable reports whether a library of a catalog of addon may leave out
// the titles local folders hold (see Library.SkipLocal): a catalog of
// movies or series of an addon, not of a local folder, an IPTV source or
// a music addon, whose titles are their own.
func Skippable(addon Addon, catalog stremio.Catalog) bool {
	return !addon.Local() && !addon.IPTV() && !addon.HasMusic() &&
		slices.Contains([]string{"movie", "anime.movie", "series", "anime.series", "anime"}, catalog.Type)
}

// The ways a library may show its catalog's titles (see Library.ShowAs).
// ShowAsHomeVideos shows those of a catalog of other videos as folders of
// videos, and videos; ShowAsListed shows those of a catalog of movies or
// series in a library of that type. ShowAsMoviesAndShows shows them in a
// library without a type, as Jellyfin's mixed libraries: a catalog of
// other videos as movies and series made of its titles (see
// library.shownTitle), a catalog of movies or series as each title's own
// kind. ShowAsShows and ShowAsMovies show those of an anime catalog, each
// as its own kind, in a library of shows or of movies, whose tabs apps
// fill with series only or movies only; ShowAsMovies shows those of a
// catalog of other videos as the movies and series ShowAsMoviesAndShows
// makes of them, in a library of movies, for the apps that draw only
// movies' and shows' cards as posters.
const (
	ShowAsHomeVideos     = "home_videos"
	ShowAsListed         = "listed"
	ShowAsMoviesAndShows = "movies_and_shows"
	ShowAsShows          = "shows"
	ShowAsMovies         = "movies"
)

// ShowAsChoices lists the ways a library of a catalog of addon may show
// its titles, the default first: home videos, movies and shows or movies
// for a catalog of OtherVideos; as listed or movies and shows for a
// catalog of movies or series, and movies and shows, shows or movies for
// an anime catalog, of an addon, not of a local folder, an IPTV source or
// a music addon, which have their own; none for any other.
func ShowAsChoices(addon Addon, catalog stremio.Catalog) []string {
	stremioAddon := !addon.Local() && !addon.IPTV() && !addon.HasMusic()
	switch {
	case OtherVideos(addon, catalog):
		return []string{ShowAsHomeVideos, ShowAsMoviesAndShows, ShowAsMovies}
	case stremioAddon && slices.Contains([]string{"movie", "anime.movie", "series", "anime.series"}, catalog.Type):
		return []string{ShowAsListed, ShowAsMoviesAndShows}
	case stremioAddon && catalog.Type == "anime":
		return []string{ShowAsMoviesAndShows, ShowAsShows, ShowAsMovies}
	}
	return nil
}

// ShowsTitles reports whether a library of a catalog of other videos shown
// as showAs shows its titles as the movies and series their videos make
// (see library.shownTitle), rather than as folders and videos: as movies
// and shows, or as movies. Both list the same items.
func ShowsTitles(showAs string) bool {
	return showAs == ShowAsMoviesAndShows || showAs == ShowAsMovies
}

// OtherVideos reports whether a catalog of addon lists other videos, which
// its library shows as home videos unless it shows them as movies and
// shows, or as movies (see Library.ShowAs): a catalog of a type Polyfin
// has no use of its own for (see OtherType), of an addon that is not a
// music addon.
func OtherVideos(addon Addon, catalog stremio.Catalog) bool {
	return !addon.HasMusic() && OtherType(catalog.Type)
}

// DecidedShowAs is how a library of a catalog of other videos shows its
// titles when none was chosen, as the titles of the catalog's first page
// tell: as movies and shows when it lists some and each is a movie or a
// series by its own type, as an addon of lists of movies and shows types
// them, which a library of home videos would show none of; as home videos
// otherwise. A library shown so has items of the same identifiers either
// way: those of movies and series.
func DecidedShowAs(first []stremio.Meta) string {
	if len(first) == 0 {
		return ""
	}
	for _, meta := range first {
		switch meta.Type {
		case "movie", "anime.movie", "series", "anime.series", "anime":
		default:
			return ShowAsHomeVideos
		}
	}
	return ShowAsMoviesAndShows
}

// OtherType reports whether titles of a Stremio type are other videos:
// other, channel, and every type Polyfin has no use of its own for (see
// knownType).
func OtherType(stremioType string) bool {
	return stremioType == "other" || stremioType == "channel" || !knownType(stremioType)
}

// knownType reports whether Polyfin has a use of its own for a Stremio
// type: movies, series and anime, other and channel videos, collections,
// live TV, the rows of Eclipse music addons, and Polyfin's own types, as
// its home videos' and extras'. A title without a type is not known
// either way.
func knownType(stremioType string) bool {
	switch stremioType {
	case "", "movie", "anime.movie", "series", "anime.series", "anime", "other", "channel", "collection", "tv":
		return true
	}
	return eclipse.CatalogType(stremioType) || strings.HasPrefix(stremioType, "polyfin.")
}

// Genres lists the genres a catalog offers in its genre filter, in order.
func Genres(catalog stremio.Catalog) []string {
	for _, extra := range catalog.Extra {
		if extra.Name == "genre" {
			return extra.Options
		}
	}
	return nil
}

// GenreChoices lists the genres a library of catalog may be narrowed to:
// those of its genre filter, unless the catalog requires a genre and
// offers a single one, which it always lists.
func GenreChoices(catalog stremio.Catalog) []string {
	for _, extra := range catalog.Extra {
		if extra.Name == "genre" {
			if extra.IsRequired && len(extra.Options) < 2 {
				return nil
			}
			return extra.Options
		}
	}
	return nil
}

// The images a library may find on its own (see Library.Image): none,
// one found in its catalog, or one Polyfin draws from its first titles
// (see library.GeneratedImage).
const (
	LibraryImageNone      = "none"
	LibraryImageAutomatic = "automatic"
	LibraryImageGenerated = "generated"
)

// NewLibraryImage is the image a library of a catalog of catalogType
// finds when it is made: a movie or series library gets one Polyfin draws,
// as Jellyfin draws one for its libraries; the others, none. Libraries
// made before keep the image they had.
func NewLibraryImage(catalogType string) string {
	if catalogType == "movie" || catalogType == "series" {
		return LibraryImageGenerated
	}
	return LibraryImageNone
}

// MaxGuides bounds the guides of a live TV catalog.
const MaxGuides = 10

// Guide is an XMLTV guide of a live TV catalog: its address, which may
// embed credentials, empty when the key cannot decrypt it (see Sealing),
// and how its last download went. FetchedAt is the last
// success, CheckedAt the last attempt; Channels and Programmes count what
// the last success held, Generation names it; Error is the code of the last
// failure, empty after a success.
type Guide struct {
	ID         accounts.ID
	Position   int
	URL        string
	Generation int
	CheckedAt  *time.Time
	FetchedAt  *time.Time
	Channels   int
	Programmes int
	Error      string
}

const guideColumns = "g.id, g.position, g.url, g.generation, g.checked_at, g.fetched_at, g.channels, g.programmes, g.error"

func scanGuide(box *secrets.Box, row pgx.Row, extra ...any) (Guide, error) {
	var g Guide
	err := row.Scan(append(extra, &g.ID, &g.Position, &g.URL, &g.Generation, &g.CheckedAt, &g.FetchedAt, &g.Channels, &g.Programmes, &g.Error)...)
	g.URL = OpenAddress(box, g.URL)
	return g, err
}

// LibraryKey identifies a catalog of an addon.
type LibraryKey struct {
	AddonID     accounts.ID
	CatalogType string
	CatalogID   string
}

// LibraryChoice selects a catalog as a library, with an optional name,
// optionally narrowed to a genre and limited to MaxItems titles, and
// possibly left out of the web player's menus (see Library). ShowAs is
// empty for none chosen.
type LibraryChoice struct {
	AddonID     accounts.ID
	CatalogType string
	CatalogID   string
	Name        *string
	Genre       *string
	MaxItems    *int
	HideInMenus bool
	SkipLocal   bool
	ShowAs      string
}

// Store is the addons repository. Reads of the addons and libraries are
// served from a snapshot of every scope, kept while Watch follows the
// changes made to them (see current).
type Store struct {
	db     *pgxpool.Pool
	client *stremio.Client

	// changes counts the changes made to the addons, libraries and guides
	// since the store was made: the store's own writes, once stored, and
	// those the database notifies, whoever made them. A snapshot read
	// after the count reached n holds every change counted up to n.
	changes atomic.Uint64
	// watching is set while Watch listens to the database's notifications;
	// snapshots are only kept then, as no change would be missed.
	watching atomic.Bool
	// snapshot is the last snapshot read; loading serializes reads of the
	// database, so that a burst of requests reads one snapshot.
	snapshot atomic.Pointer[snapshot]
	loading  sync.Mutex
	// cleanup runs with each removal (see SetCleanup), carry with each
	// manifest that renames catalogs (see SetCarry), reconfine when where
	// a source is changes (see SetReconfine).
	cleanup   Cleanup
	carry     CarryRenames
	reconfine Reconfine
	// locateWait waits before the sources that could not be read are read
	// again (see LocateSources), and reports false when ctx ended first;
	// nil but in tests.
	locateWait func(ctx context.Context, d time.Duration) bool
	// box seals and opens the addresses that embed credentials (see
	// Sealing).
	box *secrets.Box
}

// Option configures a Store.
type Option func(*Store)

// Sealing has the store seal with box, as other secrets are, the
// addresses of the addons and IPTV sources it stores (see
// secrets.SealsAddress) and those of their guides, which embed their keys
// and passwords, and open those it reads. An address installed twice in a
// scope is told by its fingerprint (see secrets.Box.Fingerprint).
func Sealing(box *secrets.Box) Option {
	return func(s *Store) { s.box = box }
}

func New(db *pgxpool.Pool, client *stremio.Client, options ...Option) *Store {
	s := &Store{db: db, client: client}
	for _, option := range options {
		option(s)
	}
	return s
}

// storedAddress returns what the addons table stores for the address of
// an addon of kind, sealed when the store has a key and the kind's
// address is sealed (see secrets.SealsAddress), and the fingerprint it is
// told by: nil for an address stored as it is, which tells itself.
func (s *Store) storedAddress(kind, address string) (string, *string) {
	if !s.box.Enabled() || !secrets.SealsAddress(kind) {
		return address, nil
	}
	fingerprint := s.box.Fingerprint(address)
	return s.box.Seal(address), &fingerprint
}

// storeAddress sets, in an update of addons, the address to $3, as
// storedAddress gives it, and its fingerprint to $6. An address whose
// fingerprint is the same keeps the value stored: a refresh does not
// encrypt it again.
const storeAddress = "manifest_url = CASE WHEN address_key = $6 THEN manifest_url ELSE $3 END, address_key = $6"

// SealGuide returns what the live_guides table stores for a guide's
// address: sealed when the store has a key (see Sealing).
func (s *Store) SealGuide(address string) string { return s.box.Seal(address) }

// GuideArtworkPrefix distinguishes encrypted artwork with an owner-scoped
// equality digest. The digest is used only for comparing native snapshots,
// not for access control. The original AES-GCM box still seals the URL.
const GuideArtworkPrefix = "vivoapk-art:v1:"

func (s *Store) SealGuideArtwork(owner accounts.ID, address string) (string, error) {
	if address == "" {
		return "", nil
	}
	if !s.box.Enabled() || owner == (accounts.ID{}) {
		return "", errors.New("commercial guide artwork requires the native key")
	}
	digest := s.box.Fingerprint("vivoapk.guide-artwork.v1\x00"+owner.String()+"\x00"+address)
	return GuideArtworkPrefix + digest + ":" + s.box.Seal(address), nil
}

// OpenAddress opens an address of an addon, an IPTV source or a guide as
// the database stores it (see Sealing), for those who read it there: empty
// when the key cannot decrypt it, which counts as not set.
func (s *Store) OpenAddress(stored string) string { return OpenAddress(s.box, stored) }

// OpenAddress opens stored with box, empty when box cannot (see
// Store.OpenAddress).
func OpenAddress(box *secrets.Box, stored string) string {
	if wrapped, ok := strings.CutPrefix(stored, GuideArtworkPrefix); ok {
		digest, sealed, ok := strings.Cut(wrapped, ":")
		if !ok || len(digest) != 64 || !secrets.Sealed(sealed) {
			return ""
		}
		stored = sealed
	}
	address, err := box.Open(stored)
	if err != nil {
		return ""
	}
	return address
}

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// scanAddon reads a row of addonColumns, then the extra columns, its
// address opened (see OpenAddress).
func (s *Store) scanAddon(row pgx.Row, extra ...any) (Addon, error) {
	var addon Addon
	var manifest []byte
	err := row.Scan(append([]any{&addon.ID, &addon.Kind, &addon.ManifestURL, &manifest, &addon.Settings, &addon.Enabled, &addon.RefreshedAt,
		&addon.ChosenName, &addon.LibraryKeys, &addon.NewCatalogs, &addon.Language, &addon.UsedBy.Listed, &addon.UsedBy.Groups, &addon.UsedBy.Users,
		&addon.Network}, extra...)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return addon, ErrNotFound
	}
	if err != nil {
		return addon, err
	}
	addon.ManifestURL = OpenAddress(s.box, addon.ManifestURL)
	if addon.Kind == KindEclipse {
		var music eclipse.Manifest
		if err := json.Unmarshal(manifest, &music); err != nil {
			return addon, err
		}
		addon.Music, addon.Manifest = &music, music.Stremio()
		return addon, nil
	}
	if err := json.Unmarshal(manifest, &addon.Manifest); err != nil {
		return addon, err
	}
	if addon.Kind == KindLocal {
		if music := localMusic(addon.Manifest); music != nil {
			addon.Music, addon.Manifest = music, music.Stremio()
		}
	}
	return addon, nil
}

// localMusic is the Eclipse manifest of a local music folder, whose
// catalogs are Eclipse rows: it answers searches, and every track it lists
// is music. Nil for any other folder.
func localMusic(m stremio.Manifest) *eclipse.Manifest {
	if len(m.Catalogs) == 0 || slices.ContainsFunc(m.Catalogs, func(c stremio.Catalog) bool { return !eclipse.CatalogType(c.Type) }) {
		return nil
	}
	music := &eclipse.Manifest{ID: m.ID, Name: m.Name, Version: m.Version, Description: m.Description, Resources: []string{"search"},
		Types: m.Types, ContentType: eclipse.ContentMusic}
	for _, c := range m.Catalogs {
		if c.ID != eclipse.MyMusic {
			music.Catalogs = append(music.Catalogs, eclipse.Catalog{ID: c.ID, Type: c.Type, Name: c.Name})
		}
	}
	return music
}

// addonColumns are the columns scanAddon reads, of the addons table, named
// addons in the query.
const addonColumns = `id, kind, manifest_url, manifest, settings, enabled, refreshed_at, coalesce(name, ''), library_keys, new_catalogs, language, used_by = 'listed',
	ARRAY(SELECT u.group_id FROM addon_users u WHERE u.addon_id = addons.id AND u.group_id IS NOT NULL ORDER BY u.group_id),
	ARRAY(SELECT u.user_id FROM addon_users u WHERE u.addon_id = addons.id AND u.user_id IS NOT NULL ORDER BY u.user_id),
	coalesce(network, '')`

// Addons lists the scope's addons in order. The addons, their manifests
// and settings are shared with other callers: they must not be changed.
func (s *Store) Addons(ctx context.Context, scope Scope) ([]Addon, error) {
	snap, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	list := snap.scopes[ownerOf(scope)].addons
	if list == nil {
		return []Addon{}, nil
	}
	return slices.Clone(list), nil
}

func (s *Store) addons(ctx context.Context, db queryer, scope Scope) ([]Addon, error) {
	rows, err := db.Query(ctx, "SELECT "+addonColumns+" FROM addons WHERE owner_id IS NOT DISTINCT FROM $1 ORDER BY position, created_at", scope.Owner)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Addon, error) { return s.scanAddon(row) })
}

func (s *Store) addon(ctx context.Context, db queryer, scope Scope, id accounts.ID) (Addon, error) {
	return s.scanAddon(db.QueryRow(ctx, "SELECT "+addonColumns+" FROM addons WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2", id, scope.Owner))
}

// InScope returns the addon id of the scope, read from the database:
// ErrNotFound when it is another scope's, or no addon's.
func (s *Store) InScope(ctx context.Context, scope Scope, id accounts.ID) (Addon, error) {
	return s.addon(ctx, s.db, scope, id)
}

// Unread is an addon whose stored manifest predates the configure hint
// (see HintsUnread), and whether its requests must stay on public
// addresses (see Addon.Confined).
type Unread struct {
	Addon    Addon
	Confined bool
}

// HintsUnread lists the Stremio and Eclipse addons, the server's then
// users' own, whose stored manifest predates the configure hint, which
// Polyfin did not keep before: their behaviorHints.configurable is yet
// to be read (see ReadHint and SetHint).
func (s *Store) HintsUnread(ctx context.Context) ([]Unread, error) {
	rows, err := s.db.Query(ctx, "SELECT "+addonColumns+", "+ConfinedSQL("addons")+`
		FROM addons WHERE NOT hints_read AND kind IN ($1, $2) ORDER BY owner_id NULLS FIRST, position, created_at`, KindStremio, KindEclipse)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Unread, error) {
		var u Unread
		var err error
		u.Addon, err = s.scanAddon(row, &u.Confined)
		return u, err
	})
}

// ReadHint downloads the manifest of addon and reads its configure hint
// alone: nothing else of the manifest is kept. confined keeps the request
// on public addresses (see stremio.Client).
func (s *Store) ReadHint(ctx context.Context, addon Addon, confined bool) (bool, error) {
	body, err := s.client.Fetch(ctx, addon.ManifestURL, addon.ManifestURL, confined)
	if err != nil {
		return false, err
	}
	var manifest struct {
		BehaviorHints struct {
			Configurable bool `json:"configurable"`
		} `json:"behaviorHints"`
	}
	if err := json.Unmarshal(body, &manifest); err != nil {
		return false, fmt.Errorf("%w: %v", stremio.ErrInvalidManifest, err)
	}
	return manifest.BehaviorHints.Configurable, nil
}

// SetHint stores the configure hint read of the addon id's manifest, and
// marks it read. Only the hint changes: the rest of the stored manifest,
// its libraries and when it was refreshed stay as they are. It reports
// false, changing nothing, when the hint was stored meanwhile, by a
// refresh or a new address, or the addon was removed.
func (s *Store) SetHint(ctx context.Context, id accounts.ID, configurable bool) (bool, error) {
	tag, err := s.db.Exec(ctx, `UPDATE addons SET hints_read = true,
		manifest = CASE WHEN $2 THEN manifest || jsonb_build_object('behaviorHints',
			coalesce(manifest->'behaviorHints', '{}'::jsonb) || '{"configurable": true}'::jsonb) ELSE manifest END
		WHERE id = $1 AND NOT hints_read`, id, configurable)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	s.changed()
	return true, nil
}

// Find returns an installed addon by identifier, whoever installed it.
// Like Addons, it is shared with other callers.
func (s *Store) Find(ctx context.Context, id accounts.ID) (Addon, error) {
	snap, err := s.current(ctx)
	if err != nil {
		return Addon{}, err
	}
	addon, ok := snap.addons[id]
	if !ok {
		return Addon{}, ErrNotFound
	}
	return addon, nil
}

// FindOwner returns an installed addon by identifier, as Find does, and
// the user who installed it, the zero ID for one of the server's. While
// Watch follows the changes, it is answered from memory.
func (s *Store) FindOwner(ctx context.Context, id accounts.ID) (Addon, accounts.ID, error) {
	snap, err := s.current(ctx)
	if err != nil {
		return Addon{}, accounts.ID{}, err
	}
	addon, ok := snap.addons[id]
	if !ok {
		return Addon{}, accounts.ID{}, ErrNotFound
	}
	return addon, snap.owners[id], nil
}

// All returns every addon installed, by anyone, in no order.
func (s *Store) All(ctx context.Context) ([]Addon, error) {
	snap, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]Addon, 0, len(snap.addons))
	for _, addon := range snap.addons {
		list = append(list, addon)
	}
	return list, nil
}

// Names maps the key of each addon installed, by anyone, to the name it is
// listed under: its base address (see stremio.BaseURL), by which the
// metrics count its requests, never shown.
func (s *Store) Names(ctx context.Context) (map[string]string, error) {
	snap, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(snap.addons))
	for _, addon := range snap.addons {
		names[stremio.BaseURL(addon.ManifestURL)] = addon.Name()
	}
	return names, nil
}

// fetched is a downloaded manifest: its normalized URL, the kind of addon
// it describes, what is stored of it, what libraries see of it, and the
// network it was read from (see Network).
type fetched struct {
	url      string
	kind     string
	encoded  []byte
	manifest stremio.Manifest
	network  Network
}

// fetch normalizes a manifest URL and downloads the manifest, telling a
// Stremio addon's from an Eclipse addon's by what it declares. An Eclipse
// addon may also be given by its base address, without /manifest.json,
// as Eclipse takes it. confined tells a member's addon, whose manifest is
// read from public addresses only. Any other is read where it is, on the
// local network or on the internet, which the manifest fetched then
// tells, known being what was told of it before (see Locate): only an
// answer that is a manifest tells it.
func (s *Store) fetch(ctx context.Context, rawURL string, confined bool, known Network) (fetched, error) {
	manifestURL, err := stremio.NormalizeManifestURL(rawURL)
	based := false
	if errors.Is(err, stremio.ErrInvalidManifestURL) {
		if candidate, ok := eclipseManifestURL(rawURL); ok {
			manifestURL, err, based = candidate, nil, true
		}
	}
	if err != nil {
		return fetched{}, err
	}
	readCtx := ctx
	if !confined {
		readCtx = stremio.Locating(ctx)
	}
	f, network, err := Locate(ctx, manifestURL, confined, known, func(confined bool) (fetched, error) {
		return s.read(readCtx, manifestURL, based, confined)
	})
	f.network = network
	return f, err
}

// read downloads the manifest at manifestURL, confined to public
// addresses or else from local addresses only (see stremio.Client), based
// telling an address given as an Eclipse addon's base address.
func (s *Store) read(ctx context.Context, manifestURL string, based, confined bool) (fetched, error) {
	body, err := s.client.Fetch(ctx, manifestURL, manifestURL, confined)
	switch {
	case errors.Is(err, stremio.ErrNotFound):
		return fetched{}, fmt.Errorf("%w: HTTP 404", stremio.ErrUnreachable)
	case errors.Is(err, stremio.ErrInvalidResponse):
		return fetched{}, fmt.Errorf("%w: %v", stremio.ErrInvalidManifest, err)
	case err != nil:
		return fetched{}, err
	}
	if eclipse.Detect(body) {
		music, err := eclipse.ParseManifest(body)
		if err != nil {
			return fetched{}, fmt.Errorf("%w: %w", stremio.ErrInvalidManifest, err)
		}
		encoded, err := json.Marshal(music)
		return fetched{url: manifestURL, kind: KindEclipse, encoded: encoded, manifest: music.Stremio()}, err
	}
	if based {
		// Only Eclipse addons are installed by their base address.
		return fetched{}, stremio.ErrInvalidManifestURL
	}
	manifest, err := stremio.ParseManifest(body)
	if err != nil {
		return fetched{}, err
	}
	encoded, err := json.Marshal(manifest)
	return fetched{url: manifestURL, kind: KindStremio, encoded: encoded, manifest: manifest}, err
}

// eclipseManifestURL is the manifest URL of an addon given by its base
// address, such as https://addon.example/{token}/: an http or https URL
// without credentials nor query, naming a folder rather than a file;
// the manifest is /manifest.json in it.
func eclipseManifestURL(raw string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery {
		return "", false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", false
	}
	// A base address is a folder: an address naming a file is no addon's.
	if last := parsed.Path[strings.LastIndex(parsed.Path, "/")+1:]; strings.Contains(last, ".") {
		return "", false
	}
	parsed.Scheme, parsed.Fragment, parsed.RawFragment = scheme, "", ""
	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/manifest.json"
	parsed.RawPath = ""
	return parsed.String(), true
}

// Install adds an addon at the end of the scope and enables some of its
// catalogs as libraries (see enableDefaults). A server addon is used by
// everyone. confined tells a member installs it: its manifest is read
// from public addresses only. An administrator's is read where it is,
// which the addon keeps (see Addon.Network).
func (s *Store) Install(ctx context.Context, scope Scope, rawURL string, confined bool) (Addon, error) {
	return s.InstallFor(ctx, scope, rawURL, confined, UsedBy{})
}

// InstallFor is Install for a server addon used by usedBy from the start
// (see WriteUsedBy).
func (s *Store) InstallFor(ctx context.Context, scope Scope, rawURL string, confined bool, usedBy UsedBy) (Addon, error) {
	if usedBy.Listed && scope.Owner != nil {
		return Addon{}, ErrInvalidUsedBy
	}
	defer s.changed()
	f, err := s.fetch(ctx, rawURL, confined, "")
	if err != nil {
		return Addon{}, err
	}
	var addon Addon
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lockScope(ctx, tx, scope); err != nil {
			return err
		}
		stored, fingerprint := s.storedAddress(f.kind, f.url)
		addon, err = s.scanAddon(tx.QueryRow(ctx, `INSERT INTO addons (owner_id, kind, manifest_url, address_key, manifest, position, network)
			VALUES ($1, $2, $3, $4, $5, (SELECT coalesce(max(position), 0) + 1 FROM addons WHERE owner_id IS NOT DISTINCT FROM $1), $6)
			RETURNING `+addonColumns, scope.Owner, f.kind, stored, fingerprint, f.encoded, f.network.stored()))
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrExists
		}
		if err != nil {
			return err
		}
		if usedBy.Listed {
			if addon.UsedBy, err = WriteUsedBy(ctx, tx, addon.ID, usedBy); err != nil {
				return err
			}
		}
		return enableDefaults(ctx, tx, scope, addon)
	})
	return addon, err
}

// WriteUsedBy sets, in tx, who uses the server addon id, as SetUsedBy
// does, and returns the setting as stored: each group and user once, in
// order, and no list for everyone. Polyfin's own sources call it from
// the setup they give Create, as they are added.
func WriteUsedBy(ctx context.Context, tx pgx.Tx, id accounts.ID, usedBy UsedBy) (UsedBy, error) {
	stored := UsedBy{Listed: usedBy.Listed, Groups: []accounts.ID{}, Users: []accounts.ID{}}
	if usedBy.Listed {
		stored.Groups, stored.Users = sortedIDs(usedBy.Groups), sortedIDs(usedBy.Users)
	}
	mode := "everyone"
	if stored.Listed {
		mode = "listed"
	}
	tag, err := tx.Exec(ctx, "UPDATE addons SET used_by = $2 WHERE id = $1 AND owner_id IS NULL", id, mode)
	if err != nil {
		return UsedBy{}, err
	}
	if tag.RowsAffected() == 0 {
		return UsedBy{}, ErrNotFound
	}
	if _, err := tx.Exec(ctx, "DELETE FROM addon_users WHERE addon_id = $1", id); err != nil {
		return UsedBy{}, err
	}
	// The rows are written in the order of their keys, groups then users,
	// as concurrent writers take them.
	_, err = tx.Exec(ctx, `INSERT INTO addon_users (addon_id, group_id, user_id)
		SELECT $1::uuid, g, NULL::uuid FROM unnest($2::uuid[]) g UNION ALL SELECT $1::uuid, NULL::uuid, u FROM unnest($3::uuid[]) u`,
		id, stored.Groups, stored.Users)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return UsedBy{}, ErrInvalidUsedBy
	}
	return stored, err
}

// sortedIDs returns ids sorted, each once.
func sortedIDs(ids []accounts.ID) []accounts.ID {
	sorted := append([]accounts.ID{}, ids...)
	slices.SortFunc(sorted, func(a, b accounts.ID) int { return bytes.Compare(a[:], b[:]) })
	return slices.Compact(sorted)
}

// SetUsedBy sets who uses one of the server's addons: everyone, or only
// the groups and users listed. It answers ErrNotFound for an addon that
// is not the server's, and ErrInvalidUsedBy for a group or a user that
// does not exist.
func (s *Store) SetUsedBy(ctx context.Context, id accounts.ID, usedBy UsedBy) (Addon, error) {
	defer s.changed()
	var addon Addon
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		stored, err := WriteUsedBy(ctx, tx, id, usedBy)
		if err != nil {
			return err
		}
		addon, err = s.addon(ctx, tx, Shared(), id)
		addon.UsedBy = stored
		return err
	})
	return addon, err
}

// SetGroupUse lists the group among those who use the server addon id,
// or takes it off the list, leaving the rest of its Used by as it is:
// two changes made at once, to one addon or to two, both stay. It
// reports whether the list changed, and answers ErrNotFound for an addon
// that is not the server's, ErrUsedByEveryone, changing nothing, for one
// used by everyone, and ErrInvalidUsedBy for a group that does not
// exist.
func (s *Store) SetGroupUse(ctx context.Context, id, group accounts.ID, uses bool) (Addon, bool, error) {
	defer s.changed()
	var addon Addon
	var changed bool
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// The addon's row is locked first, as WriteUsedBy's update does:
		// a change of its whole setting waits, or is waited for.
		var listed bool
		err := tx.QueryRow(ctx, "SELECT used_by = 'listed' FROM addons WHERE id = $1 AND owner_id IS NULL FOR UPDATE", id).Scan(&listed)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !listed {
			return ErrUsedByEveryone
		}
		var tag pgconn.CommandTag
		if uses {
			tag, err = tx.Exec(ctx, `INSERT INTO addon_users (addon_id, group_id) VALUES ($1, $2)
				ON CONFLICT (addon_id, group_id) WHERE group_id IS NOT NULL DO NOTHING`, id, group)
		} else {
			tag, err = tx.Exec(ctx, "DELETE FROM addon_users WHERE addon_id = $1 AND group_id = $2", id, group)
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrInvalidUsedBy
		}
		if err != nil {
			return err
		}
		changed = tag.RowsAffected() > 0
		addon, err = s.addon(ctx, tx, Shared(), id)
		return err
	})
	return addon, changed, err
}

// Create adds an IPTV source or a local folder of kind at the end of the
// scope, with address as its manifest URL and the manifest build makes from
// its new identifier; setup stores, in the same transaction, what the
// source needs. Its catalogs are enabled whatever the number of libraries:
// they are the source's reason to be.
func (s *Store) Create(ctx context.Context, scope Scope, kind, address string, build func(accounts.ID) stremio.Manifest,
	setup func(pgx.Tx, Addon) error) (Addon, error) {
	return s.create(ctx, scope, kind, address, nil, build, setup)
}

// SubscriptionSourceID reports an identifier from the reserved commercial
// UUID namespace. Ordinary native addons are generated as UUID version 4.
// A missing commercial source must never fall back to an unlimited source.
func SubscriptionSourceID(id accounts.ID) bool {
	return id[6]>>4 == 8 && id[8]&0xc0 == 0x80
}

// CreateSubscription recreates the native namespace of the exact same
// verified commercial account after its catalogue was retired. The ID
// is an opaque keyed digest, scoped to the immutable native owner and
// exact account address; no extra table, catalogue or credential copy.
// Changed addresses (including changed credentials) deliberately receive
// different IDs: stream identifiers cannot be assumed equivalent.
func (s *Store) CreateSubscription(ctx context.Context, scope Scope, address string, build func(accounts.ID) stremio.Manifest,
	setup func(pgx.Tx, Addon) error) (Addon, error) {
	if scope.Owner == nil || !s.box.Enabled() || address == "" {
		return Addon{}, ErrInvalidUsedBy
	}
	digest := s.box.Fingerprint("vivoapk.subscription.source.v1\x00" + scope.Owner.String() + "\x00" + address)
	id, err := accounts.ParseID(digest[:32])
	if err != nil {
		return Addon{}, err
	}
	// RFC 9562 custom UUID version and variant.
	id[6] = (id[6] & 0x0f) | 0x80
	id[8] = (id[8] & 0x3f) | 0x80
	return s.create(ctx, scope, KindXtream, address, &id, build, setup)
}

func (s *Store) create(ctx context.Context, scope Scope, kind, address string, stable *accounts.ID, build func(accounts.ID) stremio.Manifest,
	setup func(pgx.Tx, Addon) error) (Addon, error) {
	defer s.changed()
	var addon Addon
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lockScope(ctx, tx, scope); err != nil {
			return err
		}
		if stable != nil {
			// Expired accounts may be renewed only after the provider's
			// verified login, but local or shared accounts may never use
			// this path. No upsert: an occupied ID is an error.
			var commercial bool
			if err := tx.QueryRow(ctx, "SELECT provider_only AND provider_issuer=$2 AND NOT is_administrator AND NOT is_disabled FROM users WHERE id=$1 FOR SHARE",
				scope.Owner, accounts.MegaOTTIssuer).Scan(&commercial); err != nil {
				return err
			}
			if !commercial {
				return ErrInvalidUsedBy
			}
		}
		// A local folder is on the server itself; any other source tells
		// where it is with its list (see SetNetwork).
		var network Network
		if kind == KindLocal {
			network = NetworkLocal
		}
		var id accounts.ID
		stored, fingerprint := s.storedAddress(kind, address)
		err := tx.QueryRow(ctx, `INSERT INTO addons (owner_id, kind, manifest_url, address_key, manifest, position, network, id)
			VALUES ($1, $2, $3, $4, '{}', (SELECT coalesce(max(position), 0) + 1 FROM addons WHERE owner_id IS NOT DISTINCT FROM $1), $5, coalesce($6::uuid, gen_random_uuid()))
			RETURNING id`, scope.Owner, kind, stored, fingerprint, network.stored(), stable).Scan(&id)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrExists
		}
		if err != nil {
			return err
		}
		encoded, err := json.Marshal(build(id))
		if err != nil {
			return err
		}
		if addon, err = s.scanAddon(tx.QueryRow(ctx, "UPDATE addons SET manifest = $2 WHERE id = $1 RETURNING "+addonColumns, id, encoded)); err != nil {
			return err
		}
		var last int
		if err := tx.QueryRow(ctx, `SELECT coalesce(max(l.position), 0) FROM libraries l
			JOIN addons a ON a.id = l.addon_id WHERE a.owner_id IS NOT DISTINCT FROM $1`, scope.Owner).Scan(&last); err != nil {
			return err
		}
		// A music folder's My music is enabled by hand, as for an addon
		// with rows.
		for _, catalog := range addon.Manifest.Catalogs {
			if catalog.ID == eclipse.MyMusic {
				continue
			}
			last++
			if _, err := tx.Exec(ctx, "INSERT INTO libraries (addon_id, catalog_type, catalog_id, position, image) VALUES ($1, $2, $3, $4, $5)",
				addon.ID, catalog.Type, catalog.ID, last, NewLibraryImage(catalog.Type)); err != nil {
				return err
			}
		}
		return setup(tx, addon)
	})
	return addon, err
}

// Update changes an IPTV source's or a local folder's address and
// manifest, keeping its libraries: a catalog whose type changes, its
// identifier kept, keeps its library, and the library its identifier (see
// Library.Key). setup stores, in the same transaction, what changes
// with them. It answers ErrNotFound for an addon of another kind.
func (s *Store) Update(ctx context.Context, scope Scope, id accounts.ID, kind, address string, manifest stremio.Manifest,
	setup func(pgx.Tx) error) (Addon, error) {
	defer s.changed()
	encoded, err := json.Marshal(manifest)
	if err != nil {
		return Addon{}, err
	}
	var addon Addon
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var raw []byte
		var keys []KeptKey
		err := tx.QueryRow(ctx, "SELECT manifest, library_keys FROM addons WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2 AND kind = $3 FOR UPDATE",
			id, scope.Owner, kind).Scan(&raw, &keys)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var old stremio.Manifest
		if err := json.Unmarshal(raw, &old); err != nil {
			return err
		}
		moved, err := retypeLibraries(ctx, tx, scope, id, old, manifest)
		if err != nil {
			return err
		}
		stored, fingerprint := s.storedAddress(kind, address)
		addon, err = s.scanAddon(tx.QueryRow(ctx, `UPDATE addons SET `+storeAddress+`, manifest = $4, library_keys = $5, refreshed_at = now()
			WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2 RETURNING `+addonColumns, id, scope.Owner, stored, encoded,
			settleKeys(keys, manifest, moved), fingerprint))
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrExists
		}
		if err != nil {
			return err
		}
		return setup(tx)
	})
	return addon, err
}

// retypeLibraries moves, in tx, the libraries of an addon's catalogs
// whose type changes from manifest old to manifest, their identifiers
// kept, to their new type, and returns the catalogs moved, by their new
// key, with the key each had (see settleKeys).
func retypeLibraries(ctx context.Context, tx pgx.Tx, scope Scope, id accounts.ID, old, manifest stremio.Manifest) (map[CatalogKey]CatalogKey, error) {
	moved := map[CatalogKey]CatalogKey{}
	for _, before := range old.Catalogs {
		if _, kept := manifest.Catalog(before.Type, before.ID); kept {
			continue
		}
		i := slices.IndexFunc(manifest.Catalogs, func(c stremio.Catalog) bool {
			_, existed := old.Catalog(c.Type, c.ID)
			return c.ID == before.ID && !existed
		})
		if i < 0 {
			continue
		}
		after := CatalogKey{Type: manifest.Catalogs[i].Type, ID: before.ID}
		if _, taken := moved[after]; taken {
			continue
		}
		if len(moved) == 0 {
			if err := lockScope(ctx, tx, scope); err != nil {
				return nil, err
			}
		}
		if _, err := tx.Exec(ctx, "UPDATE libraries SET catalog_type = $4 WHERE addon_id = $1 AND catalog_type = $2 AND catalog_id = $3",
			id, before.Type, before.ID, after.Type); err != nil {
			return nil, err
		}
		moved[after] = CatalogKey{Type: before.Type, ID: before.ID}
	}
	return moved, nil
}

// SyncCatalogs replaces an IPTV source's manifest, in tx, as its options
// and lists change its catalogs: a browsable catalog it gains becomes an
// enabled library at the end of its scope's libraries, one it loses (or
// that is no longer browsable) loses its library, guides included.
// Libraries the administrator turned off stay off.
func SyncCatalogs(ctx context.Context, tx pgx.Tx, id accounts.ID, manifest stremio.Manifest) error {
	var owner *accounts.ID
	var raw []byte
	if err := tx.QueryRow(ctx, "SELECT owner_id, manifest FROM addons WHERE id = $1 FOR UPDATE", id).Scan(&owner, &raw); err != nil {
		return err
	}
	var old stremio.Manifest
	if err := json.Unmarshal(raw, &old); err != nil {
		return err
	}
	if err := lockScope(ctx, tx, Scope{Owner: owner}); err != nil {
		return err
	}
	encoded, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE addons SET manifest = $2 WHERE id = $1", id, encoded); err != nil {
		return err
	}
	for _, catalog := range old.Catalogs {
		if kept, ok := manifest.Catalog(catalog.Type, catalog.ID); !ok || !kept.Browsable() {
			if _, err := tx.Exec(ctx, "DELETE FROM libraries WHERE addon_id = $1 AND catalog_type = $2 AND catalog_id = $3", id, catalog.Type,
				catalog.ID); err != nil {
				return err
			}
		}
	}
	var last int
	if err := tx.QueryRow(ctx, `SELECT coalesce(max(l.position), 0) FROM libraries l
		JOIN addons a ON a.id = l.addon_id WHERE a.owner_id IS NOT DISTINCT FROM $1`, owner).Scan(&last); err != nil {
		return err
	}
	for _, catalog := range manifest.Catalogs {
		if _, existed := old.Catalog(catalog.Type, catalog.ID); existed || !catalog.Browsable() {
			continue
		}
		last++
		if _, err := tx.Exec(ctx, "INSERT INTO libraries (addon_id, catalog_type, catalog_id, position, image) VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING",
			id, catalog.Type, catalog.ID, last, NewLibraryImage(catalog.Type)); err != nil {
			return err
		}
	}
	return nil
}

// enableDefaults makes libraries of a new addon's catalogs, those
// EnabledByDefault: its live TV catalogs, and the others until the scope
// has DefaultLibraries that are RowLibrary.
func enableDefaults(ctx context.Context, tx pgx.Tx, scope Scope, addon Addon) error {
	var count, last int
	err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE l.catalog_type <> 'tv'), coalesce(max(l.position), 0) FROM libraries l
		JOIN addons a ON a.id = l.addon_id WHERE a.owner_id IS NOT DISTINCT FROM $1`, scope.Owner).Scan(&count, &last)
	if err != nil {
		return err
	}
	for _, catalog := range addon.Manifest.Catalogs {
		if !addon.EnabledByDefault(catalog) {
			continue
		}
		if RowLibrary(catalog.Type) {
			if count >= DefaultLibraries {
				continue
			}
			count++
		}
		last++
		if _, err := tx.Exec(ctx, "INSERT INTO libraries (addon_id, catalog_type, catalog_id, position, image) VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING",
			addon.ID, catalog.Type, catalog.ID, last, NewLibraryImage(catalog.Type)); err != nil {
			return err
		}
	}
	return nil
}

// RowLibrary reports whether a library of a catalog of catalogType adds a
// row to the home screen of Jellyfin apps, and so counts toward
// DefaultLibraries: any but a live TV catalog, whose channels go to Live
// TV.
func RowLibrary(catalogType string) bool { return catalogType != "tv" }

// EnabledByDefault reports whether installing the addon makes a library of
// catalog: a live TV catalog always, another while its scope has fewer
// than DefaultLibraries (see enableDefaults). An addon that
// groups its catalogs into collections already says how to organize them:
// its browsable collection catalogs become the libraries. Otherwise its
// browsable movie, series and live TV catalogs do, or an Eclipse addon's
// catalog rows, else, for one declaring none, its eclipse.MyMusic.
func (a Addon) EnabledByDefault(catalog stremio.Catalog) bool {
	switch {
	case !catalog.Browsable():
		return false
	case a.HasMusic():
		return eclipse.CatalogType(catalog.Type) && (catalog.ID != eclipse.MyMusic || len(a.Music.Catalogs) == 0)
	case slices.ContainsFunc(a.Manifest.Catalogs, func(c stremio.Catalog) bool { return c.Type == "collection" && c.Browsable() }):
		return catalog.Type == "collection"
	}
	return catalog.Type == "movie" || catalog.Type == "series" || catalog.Type == "tv"
}

// lockScope serializes changes to the order of a scope's addons and
// libraries.
func lockScope(ctx context.Context, tx pgx.Tx, scope Scope) error {
	key := "polyfin.addons.shared"
	if scope.Owner != nil {
		key = "polyfin.addons." + scope.Owner.String()
	}
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", key)
	return err
}

// SetEnabled turns an addon on or off; a disabled addon keeps its libraries.
func (s *Store) SetEnabled(ctx context.Context, scope Scope, id accounts.ID, enabled bool) (Addon, error) {
	defer s.changed()
	return s.scanAddon(s.db.QueryRow(ctx, "UPDATE addons SET enabled = $3 WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2 RETURNING "+addonColumns,
		id, scope.Owner, enabled))
}

// SetLanguage names the language of a server addon's descriptions, empty
// for none (see Addon.Language): a language code (see
// accounts.MetadataLanguageCode). Only the server's Stremio addons have
// one: ErrInvalidLanguage refuses one for a user's addon or Polyfin's own
// sources, whose descriptions are not configured by their address.
func (s *Store) SetLanguage(ctx context.Context, scope Scope, id accounts.ID, language string) (Addon, error) {
	if language != "" && (scope.Owner != nil || !accounts.MetadataLanguageCode(language)) {
		return Addon{}, ErrInvalidLanguage
	}
	defer s.changed()
	addon, err := s.scanAddon(s.db.QueryRow(ctx, `UPDATE addons SET language = $3
		WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2 AND (kind = $4 OR $3 = '') RETURNING `+addonColumns,
		id, scope.Owner, language, KindStremio))
	if errors.Is(err, ErrNotFound) && language != "" {
		if _, findErr := s.addon(ctx, s.db, scope, id); findErr == nil {
			return Addon{}, ErrInvalidLanguage
		}
	}
	return addon, err
}

// SetName gives a Stremio or Eclipse addon a name of its own, trimmed, of
// 1 to MaxNameLength printable characters; an empty name, or its
// manifest's, gives it back its manifest's name, which it then follows.
// Two addons may share a name. Polyfin's own sources are named by their
// own settings: ErrNotRenamable refuses them.
func (s *Store) SetName(ctx context.Context, scope Scope, id accounts.ID, name string) (Addon, error) {
	name = strings.TrimSpace(name)
	if !validName(name) {
		return Addon{}, ErrInvalidName
	}
	defer s.changed()
	addon, err := s.scanAddon(s.db.QueryRow(ctx, `UPDATE addons SET name = nullif(nullif($3, ''), manifest->>'name')
		WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2 AND kind IN ($4, $5) RETURNING `+addonColumns,
		id, scope.Owner, name, KindStremio, KindEclipse))
	if errors.Is(err, ErrNotFound) {
		if _, findErr := s.addon(ctx, s.db, scope, id); findErr == nil {
			return Addon{}, ErrNotRenamable
		}
	}
	return addon, err
}

// Languages lists, sorted and each once, the languages the server's
// addons were given (see Addon.Language): those users may choose to see
// their titles in.
func (s *Store) Languages(ctx context.Context) ([]string, error) {
	list, err := s.Addons(ctx, Shared())
	if err != nil {
		return nil, err
	}
	languages := []string{}
	for _, addon := range list {
		if addon.Language != "" && !slices.Contains(languages, addon.Language) {
			languages = append(languages, addon.Language)
		}
	}
	slices.Sort(languages)
	return languages, nil
}

// SetSettings replaces the values chosen for an Eclipse addon's settings,
// checked against its manifest (see eclipse.Manifest.CheckSettings). A
// setting left out is sent with its default.
func (s *Store) SetSettings(ctx context.Context, scope Scope, id accounts.ID, values map[string]string) (Addon, error) {
	defer s.changed()
	var addon Addon
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		current, err := s.scanAddon(tx.QueryRow(ctx, "SELECT "+addonColumns+" FROM addons WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2 FOR UPDATE",
			id, scope.Owner))
		if err != nil {
			return err
		}
		if !current.Eclipse() {
			return ErrNotEclipse
		}
		checked, err := current.Music.CheckSettings(values)
		if err != nil {
			return err
		}
		encoded, err := json.Marshal(checked)
		if err != nil {
			return err
		}
		addon, err = s.scanAddon(tx.QueryRow(ctx, "UPDATE addons SET settings = $2 WHERE id = $1 RETURNING "+addonColumns, id, encoded))
		return err
	})
	return addon, err
}

// Replace installs a new manifest URL for an addon, keeping the libraries
// whose catalogs still exist or were renamed (see matchRenames), and tells
// which libraries followed a new identifier and which were removed. The
// address must serve the same kind of addon: a Stremio addon stays one,
// and so does an Eclipse addon. Where the addon is is told anew, by the
// new address (see Install).
func (s *Store) Replace(ctx context.Context, scope Scope, id accounts.ID, rawURL string, confined bool) (Addon, CatalogChanges, error) {
	addon, err := s.addon(ctx, s.db, scope, id)
	if err != nil {
		return Addon{}, CatalogChanges{}, err
	} else if !addon.Stremio() && !addon.Eclipse() {
		return Addon{}, CatalogChanges{}, ErrNotStremio
	}
	f, err := s.fetch(ctx, rawURL, confined, "")
	if err != nil {
		return Addon{}, CatalogChanges{}, err
	}
	if f.kind != addon.Kind {
		return Addon{}, CatalogChanges{}, ErrKindChanged
	}
	return s.store(ctx, scope, id, f, 0)
}

// Refresh downloads an addon's manifest again, and tells which libraries
// followed a new identifier and which were removed, as Replace does.
// Where the addon is is told again: one that no longer answers on the
// network it was on is read from the other (see Locate).
func (s *Store) Refresh(ctx context.Context, scope Scope, id accounts.ID, confined bool) (Addon, CatalogChanges, error) {
	return s.refresh(ctx, scope, id, confined, 0)
}

// refresh is Refresh, but for confirmAfter: unless zero, the manifest is
// held while it would remove a library whose catalog was first found
// missing less than confirmAfter ago (see holdRemovals).
func (s *Store) refresh(ctx context.Context, scope Scope, id accounts.ID, confined bool, confirmAfter time.Duration) (Addon, CatalogChanges, error) {
	addon, err := s.addon(ctx, s.db, scope, id)
	if err != nil {
		return Addon{}, CatalogChanges{}, err
	}
	if !addon.Stremio() && !addon.Eclipse() {
		return Addon{}, CatalogChanges{}, ErrNotStremio
	}
	f, err := s.fetch(ctx, addon.ManifestURL, confined, addon.Network)
	if err != nil {
		return Addon{}, CatalogChanges{}, err
	}
	if f.kind != addon.Kind {
		return Addon{}, CatalogChanges{}, ErrKindChanged
	}
	return s.store(ctx, scope, id, f, confirmAfter)
}

// store saves a manifest downloaded again: a new address, or a refresh.
// The library of a catalog renamed follows its new identifier, keeping its
// own, and what names the catalog follows it too (see SetCarry); the
// library of a catalog gone is removed, unless confirmAfter holds the
// manifest (see refresh). Once stored, no catalog of the addon is missing.
func (s *Store) store(ctx context.Context, scope Scope, id accounts.ID, f fetched, confirmAfter time.Duration) (Addon, CatalogChanges, error) {
	var changes CatalogChanges
	// A manifest held stores nothing apps see.
	defer func() {
		if len(changes.Held) == 0 {
			s.changed()
		}
	}()
	manifestURL, encoded, manifest := f.url, f.encoded, f.manifest
	var addon Addon
	var after func()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		old, err := s.scanAddon(tx.QueryRow(ctx, "SELECT "+addonColumns+" FROM addons WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2 FOR UPDATE",
			id, scope.Owner))
		if err != nil {
			return err
		}
		renames := matchRenames(old.Manifest, manifest)
		if confirmAfter > 0 {
			held, err := holdRemovals(ctx, tx, old, manifest, renames, confirmAfter)
			if err != nil {
				return err
			}
			if len(held) > 0 {
				addon, changes = old, CatalogChanges{Held: held}
				return nil
			}
		}
		moved := make(map[CatalogKey]CatalogKey, len(renames))
		for _, r := range renames {
			moved[CatalogKey{Type: r.CatalogType, ID: r.To}] = CatalogKey{Type: r.CatalogType, ID: r.From}
		}
		// The manifest downloaded holds the configure hint: no background
		// read of it is left to make (see HintsUnread).
		stored, fingerprint := s.storedAddress(old.Kind, manifestURL)
		addon, err = s.scanAddon(tx.QueryRow(ctx, `UPDATE addons SET `+storeAddress+`, manifest = $4, library_keys = $5, refreshed_at = now(),
			hints_read = true, network = $7, new_catalogs = $8
			WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2 RETURNING `+addonColumns, id, scope.Owner, stored, encoded,
			settleKeys(old.LibraryKeys, manifest, moved), fingerprint, f.network.stored(), settleNew(old, manifest, moved)))
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrExists
		}
		if err != nil {
			return err
		}
		if changes, err = followLibraries(ctx, tx, scope, old, manifest, renames); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM missing_catalogs WHERE addon_id = $1", id); err != nil {
			return err
		}
		// What was kept of the addon follows where it is now.
		if addon.Network != old.Network {
			if err := s.reconfined(ctx, tx, &id); err != nil {
				return err
			}
		}
		if len(renames) == 0 || s.carry == nil {
			return nil
		}
		after, err = s.carry(ctx, tx, addon, renames)
		return err
	})
	if err != nil {
		return Addon{}, CatalogChanges{}, err
	}
	if after != nil {
		after()
	}
	return addon, changes, nil
}

// Cleanup deletes, in the transaction that removes an addon, what the
// addon brought to the rest of the database, and returns what to forget
// once the removal is stored (see SetCleanup).
type Cleanup func(ctx context.Context, tx pgx.Tx, removed Addon) (after func(), err error)

// SetCleanup has Remove run cleanup with each removal; the foreign keys
// alone remove the addon's own tables.
func (s *Store) SetCleanup(cleanup Cleanup) { s.cleanup = cleanup }

// Remove uninstalls an addon with its libraries, and what the cleanup
// set deletes with them, in one transaction, and returns it.
func (s *Store) Remove(ctx context.Context, scope Scope, id accounts.ID) (Addon, error) {
	defer s.changed()
	var removed Addon
	var after func()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var err error
		removed, err = s.scanAddon(tx.QueryRow(ctx, "SELECT "+addonColumns+" FROM addons WHERE id = $1 AND owner_id IS NOT DISTINCT FROM $2 FOR UPDATE",
			id, scope.Owner))
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM addons WHERE id = $1", id); err != nil {
			return err
		}
		if s.cleanup == nil {
			return nil
		}
		after, err = s.cleanup(ctx, tx, removed)
		return err
	})
	if err != nil {
		return Addon{}, err
	}
	if after != nil {
		after()
	}
	return removed, nil
}

// Installed returns every addon installed, by anyone, as tx reads them,
// and holds them as they are until tx ends: a refresh, a change or a
// removal waits for it. The cleanup of what removed addons left (see
// library's leftovers.go) tells what is gone from them.
func (s *Store) Installed(ctx context.Context, tx pgx.Tx) ([]Addon, error) {
	rows, err := tx.Query(ctx, "SELECT "+addonColumns+" FROM addons FOR SHARE")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Addon, error) { return s.scanAddon(row) })
}

// Reorder sets the order of the scope's addons; ids must list each of them
// exactly once.
func (s *Store) Reorder(ctx context.Context, scope Scope, ids []accounts.ID) error {
	defer s.changed()
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lockScope(ctx, tx, scope); err != nil {
			return err
		}
		current, err := s.addons(ctx, tx, scope)
		if err != nil {
			return err
		}
		if len(ids) != len(current) {
			return ErrInvalidOrder
		}
		for _, addon := range current {
			if !slices.Contains(ids, addon.ID) {
				return ErrInvalidOrder
			}
		}
		for position, id := range ids {
			if _, err := tx.Exec(ctx, "UPDATE addons SET position = $2 WHERE id = $1", id, position+1); err != nil {
				return err
			}
		}
		return nil
	})
}

// Libraries lists every catalog of the scope's addons: enabled libraries
// first in their order, then the other catalogs by addon and manifest order.
func (s *Store) Libraries(ctx context.Context, scope Scope) ([]Library, error) {
	snap, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	return slices.Clone(snap.scopes[ownerOf(scope)].libraries), nil
}

// libraries reads a scope's libraries, in db (see Libraries).
func (s *Store) libraries(ctx context.Context, db queryer, scope Scope) ([]Library, error) {
	installed, err := s.addons(ctx, db, scope)
	if err != nil {
		return nil, err
	}
	const ofScope = " WHERE a.owner_id IS NOT DISTINCT FROM $1"
	rows, err := libraryRows(ctx, db, ofScope, scope.Owner)
	if err != nil {
		return nil, err
	}
	guides, err := s.guideRows(ctx, db, ofScope, scope.Owner)
	if err != nil {
		return nil, err
	}
	return listLibraries(installed, rows, guides), nil
}

// libraryRow is a row of the libraries table, an enabled library, with
// the owner of its addon.
type libraryRow struct {
	owner             *accounts.ID
	key               LibraryKey
	name              *string
	channels, matched int
	image             string
	genre             *string
	maxItems          *int
	hideInMenus       bool
	skipLocal         bool
	showAs            *string
}

// libraryRows reads the libraries filter selects, l being the library
// and a its addon, in order.
func libraryRows(ctx context.Context, db queryer, filter string, args ...any) ([]libraryRow, error) {
	rows, err := db.Query(ctx, `SELECT a.owner_id, l.addon_id, l.catalog_type, l.catalog_id, l.name, l.guide_channels, l.guide_matched, l.image,
		l.genre, l.max_items, l.hide_in_menus, l.skip_local, l.show_as FROM libraries l JOIN addons a ON a.id = l.addon_id`+filter+" ORDER BY l.position", args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (libraryRow, error) {
		var r libraryRow
		err := row.Scan(&r.owner, &r.key.AddonID, &r.key.CatalogType, &r.key.CatalogID, &r.name, &r.channels, &r.matched, &r.image,
			&r.genre, &r.maxItems, &r.hideInMenus, &r.skipLocal, &r.showAs)
		return r, err
	})
}

// guideRow is a row of live_guides, with its catalog and the owner of its
// addon.
type guideRow struct {
	owner *accounts.ID
	key   LibraryKey
	guide Guide
}

// guideRows reads the guides filter selects, g being the guide and a its
// addon, in order.
func (s *Store) guideRows(ctx context.Context, db queryer, filter string, args ...any) ([]guideRow, error) {
	rows, err := db.Query(ctx, `SELECT a.owner_id, g.addon_id, g.catalog_type, g.catalog_id, `+guideColumns+`
		FROM live_guides g JOIN addons a ON a.id = g.addon_id`+filter+" ORDER BY g.position", args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (guideRow, error) {
		var r guideRow
		var err error
		r.guide, err = scanGuide(s.box, row, &r.owner, &r.key.AddonID, &r.key.CatalogType, &r.key.CatalogID)
		return r, err
	})
}

// listLibraries makes a scope's libraries from its addons, its library
// rows and the guides of its catalogs, each in order: the enabled
// libraries first, those whose addon and catalog still exist, then the
// other catalogs by addon and manifest order.
func listLibraries(installed []Addon, rows []libraryRow, guides []guideRow) []Library {
	byID := make(map[accounts.ID]Addon, len(installed))
	for _, addon := range installed {
		byID[addon.ID] = addon
	}
	var enabled []Library
	chosen := map[LibraryKey]int{} // index in enabled
	for _, row := range rows {
		addon, ok := byID[row.key.AddonID]
		if !ok {
			continue
		}
		catalog, ok := addon.Manifest.Catalog(row.key.CatalogType, row.key.CatalogID)
		if !ok {
			continue
		}
		chosen[row.key] = len(enabled)
		library := Library{AddonID: addon.ID, AddonName: addon.Name(), Catalog: catalog, Key: addon.LibraryKey(catalog.Type, catalog.ID),
			Name: row.name, Enabled: true, AddonActive: addon.Enabled, Filterable: Filterable(addon, catalog), Image: row.image,
			HideInMenus: row.hideInMenus, Skippable: Skippable(addon, catalog), ShowAsChoices: ShowAsChoices(addon, catalog)}
		library.SkipLocal = row.skipLocal && library.Skippable
		// A choice the catalog no longer takes, its type having changed,
		// is none.
		if row.showAs != nil && slices.Contains(library.ShowAsChoices, *row.showAs) {
			library.ShowAs = *row.showAs
		}
		// A genre the catalog no longer offers lists the whole catalog.
		if row.genre != nil && library.Filterable && slices.Contains(GenreChoices(catalog), *row.genre) {
			library.Genre = *row.genre
		}
		if row.maxItems != nil && library.Filterable {
			library.MaxItems = *row.maxItems
		}
		if catalog.Type == "tv" {
			library.Guides, library.GuideChannels, library.GuideMapped = []Guide{}, row.channels, row.matched
		}
		enabled = append(enabled, library)
	}
	for _, g := range guides {
		if i, ok := chosen[g.key]; ok && enabled[i].Guides != nil {
			enabled[i].Guides = append(enabled[i].Guides, g.guide)
		}
	}
	result := enabled
	for _, addon := range installed {
		for _, catalog := range addon.Manifest.Catalogs {
			if _, ok := chosen[LibraryKey{AddonID: addon.ID, CatalogType: catalog.Type, CatalogID: catalog.ID}]; ok {
				continue
			}
			result = append(result, Library{AddonID: addon.ID, AddonName: addon.Name(), Catalog: catalog,
				Key: addon.LibraryKey(catalog.Type, catalog.ID), AddonActive: addon.Enabled, Filterable: Filterable(addon, catalog),
				Skippable: Skippable(addon, catalog), ShowAsChoices: ShowAsChoices(addon, catalog), Image: NewLibraryImage(catalog.Type),
				New: slices.Contains(addon.NewCatalogs, CatalogKey{Type: catalog.Type, ID: catalog.ID})})
		}
	}
	return result
}

// SetLibraries replaces the scope's libraries with choices, in order. A
// choice's genre must be one its catalog offers, and its maximum from 1 to
// MaxLibraryItems, on a Filterable catalog; an empty genre lists the whole
// catalog. A live TV catalog may not be hidden from the menus, only a
// Skippable catalog may leave out the titles local folders hold, and a
// library shows its titles as one of its ShowAsChoices. A library given
// no ShowAs keeps the one it had, which Polyfin may have decided (see
// DecideShowAs). Saved, the libraries no longer tell as new the catalogs
// of shown, those the saving page showed as new; a catalog a refresh
// marked since keeps its mark (see Addon.NewCatalogs).
func (s *Store) SetLibraries(ctx context.Context, scope Scope, choices []LibraryChoice, shown ...LibraryKey) ([]Library, error) {
	defer s.changed()
	for i, choice := range choices {
		if choice.Genre != nil && *choice.Genre == "" {
			choices[i].Genre = nil
		}
		if choice.MaxItems != nil && (*choice.MaxItems < 1 || *choice.MaxItems > MaxLibraryItems) {
			return nil, ErrInvalidLibraryMaxItems
		}
		if choice.Name == nil {
			continue
		}
		name := strings.TrimSpace(*choice.Name)
		if name == "" {
			choices[i].Name = nil
			continue
		}
		if !validName(name) {
			return nil, ErrInvalidLibraryName
		}
		choices[i].Name = &name
	}
	var result []Library
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lockScope(ctx, tx, scope); err != nil {
			return err
		}
		installed, err := s.addons(ctx, tx, scope)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, choice := range choices {
			index := slices.IndexFunc(installed, func(a Addon) bool { return a.ID == choice.AddonID })
			if index < 0 {
				return ErrInvalidLibrary
			}
			catalog, ok := installed[index].Manifest.Catalog(choice.CatalogType, choice.CatalogID)
			unique := fmt.Sprintf("%s\x00%s\x00%s", choice.AddonID, choice.CatalogType, choice.CatalogID)
			if !ok || !catalog.Browsable() || seen[unique] {
				return ErrInvalidLibrary
			}
			seen[unique] = true
			filterable := Filterable(installed[index], catalog)
			if choice.Genre != nil && (!filterable || !slices.Contains(GenreChoices(catalog), *choice.Genre)) {
				return ErrInvalidLibraryGenre
			}
			if choice.MaxItems != nil && !filterable {
				return ErrInvalidLibraryMaxItems
			}
			if choice.HideInMenus && catalog.Type == "tv" || choice.SkipLocal && !Skippable(installed[index], catalog) ||
				choice.ShowAs != "" && !slices.Contains(ShowAsChoices(installed[index], catalog), choice.ShowAs) {
				return ErrInvalidLibrary
			}
		}
		// Libraries kept keep their guide: only those dropped are deleted,
		// with their guides.
		rows, err := tx.Query(ctx, `SELECT addon_id, catalog_type, catalog_id FROM libraries WHERE addon_id IN
			(SELECT id FROM addons WHERE owner_id IS NOT DISTINCT FROM $1)`, scope.Owner)
		if err != nil {
			return err
		}
		var existing LibraryKey
		var dropped []LibraryKey
		if _, err := pgx.ForEachRow(rows, []any{&existing.AddonID, &existing.CatalogType, &existing.CatalogID}, func() error {
			if !seen[fmt.Sprintf("%s\x00%s\x00%s", existing.AddonID, existing.CatalogType, existing.CatalogID)] {
				dropped = append(dropped, existing)
			}
			return nil
		}); err != nil {
			return err
		}
		for _, key := range dropped {
			if _, err := tx.Exec(ctx, "DELETE FROM libraries WHERE addon_id = $1 AND catalog_type = $2 AND catalog_id = $3",
				key.AddonID, key.CatalogType, key.CatalogID); err != nil {
				return err
			}
		}
		for position, choice := range choices {
			if _, err := tx.Exec(ctx, `INSERT INTO libraries (addon_id, catalog_type, catalog_id, name, position, genre, max_items, hide_in_menus,
				skip_local, show_as, image)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''), $11) ON CONFLICT (addon_id, catalog_type, catalog_id) DO UPDATE
				SET name = excluded.name, position = excluded.position, genre = excluded.genre, max_items = excluded.max_items,
				hide_in_menus = excluded.hide_in_menus, skip_local = excluded.skip_local, show_as = coalesce(excluded.show_as, libraries.show_as)`,
				choice.AddonID, choice.CatalogType, choice.CatalogID, choice.Name, position+1, choice.Genre, choice.MaxItems,
				choice.HideInMenus, choice.SkipLocal, choice.ShowAs, NewLibraryImage(choice.CatalogType)); err != nil {
				return err
			}
		}
		// The marks the page showed of the scope's addons that have some,
		// cleared in one statement, however many keys the save names.
		marked := map[accounts.ID]bool{}
		for _, a := range installed {
			marked[a.ID] = len(a.NewCatalogs) > 0
		}
		var addonIDs []accounts.ID
		var types, ids []string
		for _, key := range shown {
			if marked[key.AddonID] {
				addonIDs, types, ids = append(addonIDs, key.AddonID), append(types, key.CatalogType), append(ids, key.CatalogID)
			}
		}
		if len(addonIDs) > 0 {
			if _, err := tx.Exec(ctx, `UPDATE addons a SET new_catalogs = (SELECT coalesce(jsonb_agg(k ORDER BY n), '[]')
				FROM jsonb_array_elements(a.new_catalogs) WITH ORDINALITY AS m(k, n)
				WHERE NOT EXISTS (SELECT 1 FROM unnest($2::uuid[], $3::text[], $4::text[]) AS s(addon, type, id)
					WHERE s.addon = a.id AND s.type = k->>'type' AND s.id = k->>'id'))
				WHERE a.id = ANY($2) AND a.owner_id IS NOT DISTINCT FROM $1 AND a.new_catalogs <> '[]'`,
				scope.Owner, addonIDs, types, ids); err != nil {
				return err
			}
		}
		result, err = s.libraries(ctx, tx, scope)
		return err
	})
	return result, err
}

// DecideShowAs stores how the enabled library of a catalog of other videos
// shows its titles while none is chosen (see DecidedShowAs): it reports
// whether it did, which it does not once an administrator or a user chose
// one, or Polyfin decided one before. A choice the catalog no longer
// takes, its type having changed, is none.
func (s *Store) DecideShowAs(ctx context.Context, key LibraryKey, showAs string) (bool, error) {
	if showAs != ShowAsHomeVideos && showAs != ShowAsMoviesAndShows {
		return false, ErrInvalidLibrary
	}
	tag, err := s.db.Exec(ctx, `UPDATE libraries SET show_as = $4 WHERE addon_id = $1 AND catalog_type = $2 AND catalog_id = $3
		AND (show_as IS NULL OR show_as NOT IN ('home_videos', 'movies_and_shows', 'movies'))`, key.AddonID, key.CatalogType, key.CatalogID, showAs)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	s.changed()
	return true, nil
}

// SetLibraryImage sets how one of the scope's enabled libraries finds its
// image (see Library.Image). It answers ErrInvalidLibrary for a catalog
// that is not an enabled library of the scope, or a live TV catalog, which
// makes none.
func (s *Store) SetLibraryImage(ctx context.Context, scope Scope, key LibraryKey, image string) error {
	defer s.changed()
	if image != LibraryImageNone && image != LibraryImageAutomatic && image != LibraryImageGenerated {
		return ErrInvalidLibrary
	}
	tag, err := s.db.Exec(ctx, `UPDATE libraries l SET image = $5 FROM addons a WHERE a.id = l.addon_id AND l.addon_id = $1
		AND l.catalog_type = $2 AND l.catalog_id = $3 AND l.catalog_type <> 'tv' AND a.owner_id IS NOT DISTINCT FROM $4`,
		key.AddonID, key.CatalogType, key.CatalogID, scope.Owner, image)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidLibrary
	}
	return nil
}

// GuideSource checks a guide's address and returns the one it is kept
// under: an http or https URL of at most 4096 characters, or a file of the
// server by its path (see serverfile.Path), which must be readable now.
// Only an administrator's guide may be a file (see the admin API).
func GuideSource(address string) (string, error) {
	address = strings.TrimSpace(address)
	if path, ok := serverfile.Path(address); ok && len(path) <= 4096 {
		return path, serverfile.Check(path)
	}
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.Host == "" || len(address) > 4096 {
		return "", ErrInvalidGuideURL
	}
	return address, nil
}

// lockCatalog locks one of the scope's enabled live TV catalogs in tx.
func lockCatalog(ctx context.Context, tx pgx.Tx, scope Scope, key LibraryKey) error {
	var found int
	err := tx.QueryRow(ctx, `SELECT 1 FROM libraries l JOIN addons a ON a.id = l.addon_id
		WHERE l.addon_id = $1 AND l.catalog_type = $2 AND l.catalog_id = $3 AND l.catalog_type = 'tv'
		AND a.owner_id IS NOT DISTINCT FROM $4 FOR UPDATE OF l`, key.AddonID, key.CatalogType, key.CatalogID, scope.Owner).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidLibrary
	}
	return err
}

func (s *Store) catalogGuides(ctx context.Context, db queryer, key LibraryKey) ([]Guide, error) {
	rows, err := db.Query(ctx, "SELECT "+guideColumns+` FROM live_guides g
		WHERE g.addon_id = $1 AND g.catalog_type = $2 AND g.catalog_id = $3 ORDER BY g.position`, key.AddonID, key.CatalogType, key.CatalogID)
	if err != nil {
		return nil, err
	}
	guides, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Guide, error) { return scanGuide(s.box, row) })
	if guides == nil {
		guides = []Guide{}
	}
	return guides, err
}

// SetGuide sets the address of the first XMLTV guide of one of the scope's
// enabled live TV catalogs; an empty address removes that guide. A new
// address forgets what the previous one gave. It reports whether the
// address changed.
func (s *Store) SetGuide(ctx context.Context, scope Scope, key LibraryKey, rawURL string) (bool, error) {
	defer s.changed()
	guideURL := strings.TrimSpace(rawURL)
	if guideURL != "" {
		var err error
		if guideURL, err = GuideSource(guideURL); err != nil {
			return false, err
		}
	}
	changed := false
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lockCatalog(ctx, tx, scope, key); err != nil {
			return err
		}
		guides, err := s.catalogGuides(ctx, tx, key)
		if err != nil {
			return err
		}
		switch {
		case len(guides) > 0 && guides[0].URL == guideURL, len(guides) == 0 && guideURL == "":
			return nil
		case len(guides) > 0:
			_, err = tx.Exec(ctx, "DELETE FROM live_guides WHERE id = $1", guides[0].ID)
			if err != nil {
				return err
			}
		}
		changed = true
		if guideURL == "" {
			_, err = tx.Exec(ctx, `UPDATE live_guides SET position = position - 1 WHERE addon_id = $1 AND catalog_type = $2 AND catalog_id = $3`,
				key.AddonID, key.CatalogType, key.CatalogID)
			if err != nil {
				return err
			}
			return recountMapped(ctx, tx, key)
		}
		_, err = tx.Exec(ctx, "INSERT INTO live_guides (addon_id, catalog_type, catalog_id, position, url) VALUES ($1, $2, $3, 1, $4)",
			key.AddonID, key.CatalogType, key.CatalogID, s.SealGuide(guideURL))
		return err
	})
	return changed, err
}

// GuideAddress is a guide of SetGuides: one already in the list, by ID,
// or an address.
type GuideAddress struct {
	ID  *accounts.ID
	URL string
}

// SetGuides replaces the XMLTV guides of one of the scope's enabled live
// TV catalogs, in order. A guide given by its ID, or whose address is
// already in the list, keeps what it downloaded. It reports the guides
// that are new.
func (s *Store) SetGuides(ctx context.Context, scope Scope, key LibraryKey, list []GuideAddress) ([]accounts.ID, error) {
	defer s.changed()
	if len(list) > MaxGuides {
		return nil, ErrTooManyGuides
	}
	for i := range list {
		if list[i].ID == nil {
			source, err := GuideSource(list[i].URL)
			if err != nil {
				return nil, err
			}
			list[i].URL = source
		}
	}
	var added []accounts.ID
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := lockCatalog(ctx, tx, scope, key); err != nil {
			return err
		}
		current, err := s.catalogGuides(ctx, tx, key)
		if err != nil {
			return err
		}
		kept := map[accounts.ID]int{}
		for position, entry := range list {
			index := slices.IndexFunc(current, func(g Guide) bool {
				_, taken := kept[g.ID]
				return !taken && (entry.ID != nil && g.ID == *entry.ID || entry.ID == nil && g.URL == entry.URL)
			})
			if index < 0 {
				if entry.ID != nil {
					return ErrInvalidGuide
				}
				continue
			}
			kept[current[index].ID] = position + 1
		}
		for _, g := range current {
			if _, ok := kept[g.ID]; !ok {
				if _, err := tx.Exec(ctx, "DELETE FROM live_guides WHERE id = $1", g.ID); err != nil {
					return err
				}
			}
		}
		// Positions are moved out of the way before they are set.
		if _, err := tx.Exec(ctx, `UPDATE live_guides SET position = position + 1000 WHERE addon_id = $1 AND catalog_type = $2 AND catalog_id = $3`,
			key.AddonID, key.CatalogType, key.CatalogID); err != nil {
			return err
		}
		for position, entry := range list {
			index := slices.IndexFunc(current, func(g Guide) bool { return kept[g.ID] == position+1 })
			if index >= 0 {
				if _, err := tx.Exec(ctx, "UPDATE live_guides SET position = $2 WHERE id = $1", current[index].ID, position+1); err != nil {
					return err
				}
				continue
			}
			var id accounts.ID
			if err := tx.QueryRow(ctx, `INSERT INTO live_guides (addon_id, catalog_type, catalog_id, position, url) VALUES ($1, $2, $3, $4, $5)
				RETURNING id`, key.AddonID, key.CatalogType, key.CatalogID, position+1, s.SealGuide(entry.URL)).Scan(&id); err != nil {
				return err
			}
			added = append(added, id)
		}
		return recountMapped(ctx, tx, key)
	})
	return added, err
}

// recountMapped counts again a catalog's channels mapped to a guide
// channel, once guides went away with their mappings.
func recountMapped(ctx context.Context, tx pgx.Tx, key LibraryKey) error {
	_, err := tx.Exec(ctx, `UPDATE libraries l SET guide_matched = least(guide_channels, (SELECT count(*) FROM live_guide_maps m
		WHERE m.addon_id = l.addon_id AND m.catalog_type = l.catalog_type AND m.catalog_id = l.catalog_id AND m.guide_id IS NOT NULL))
		WHERE l.addon_id = $1 AND l.catalog_type = $2 AND l.catalog_id = $3`, key.AddonID, key.CatalogType, key.CatalogID)
	return err
}

// LiveCatalog is a live TV catalog, and what reaching it needs. Confined
// is true when its addon's requests, and those for the addresses its
// answers name, may only reach public addresses (see Addon.Confined).
// Member is true for one of a user's own catalogs when that user is no
// administrator (see Member): what its owner gave it themselves, as its
// guides' addresses, may only be on public addresses then, wherever its
// addon is.
type LiveCatalog struct {
	Scope    Scope
	Key      LibraryKey
	Addon    Addon
	Catalog  stremio.Catalog
	Confined bool
	Member   bool
	Guides   []Guide
}

// LiveCatalogs lists the enabled live TV catalogs of enabled addons, of
// every scope, with their guides, those with a guide only when guided is
// set, in no particular order.
func (s *Store) LiveCatalogs(ctx context.Context, guided bool) ([]LiveCatalog, error) {
	filter := ""
	if guided {
		filter = " AND EXISTS (SELECT 1 FROM live_guides g WHERE g.addon_id = l.addon_id AND g.catalog_type = l.catalog_type AND g.catalog_id = l.catalog_id)"
	}
	return s.liveCatalogs(ctx, filter)
}

// LiveCatalogOf returns one of the scope's enabled live TV catalogs, whether
// its addon is turned on or not.
func (s *Store) LiveCatalogOf(ctx context.Context, scope Scope, key LibraryKey) (LiveCatalog, error) {
	catalogs, err := s.liveCatalogsOf(ctx, ` AND l.addon_id = $1 AND l.catalog_type = $2 AND l.catalog_id = $3
		AND a.owner_id IS NOT DISTINCT FROM $4`, false, key.AddonID, key.CatalogType, key.CatalogID, scope.Owner)
	if err == nil && len(catalogs) == 0 {
		err = ErrInvalidLibrary
	}
	if err != nil {
		return LiveCatalog{}, err
	}
	return catalogs[0], nil
}

func (s *Store) liveCatalogs(ctx context.Context, filter string, args ...any) ([]LiveCatalog, error) {
	return s.liveCatalogsOf(ctx, filter, true, args...)
}

func (s *Store) liveCatalogsOf(ctx context.Context, filter string, enabledOnly bool, args ...any) ([]LiveCatalog, error) {
	if enabledOnly {
		filter += " AND a.enabled"
	}
	rows, err := s.db.Query(ctx, `SELECT a.id, a.kind, a.manifest_url, a.manifest, a.enabled, a.refreshed_at, coalesce(a.name, ''), a.owner_id,
		coalesce(u.is_administrator, true), l.catalog_type, l.catalog_id, coalesce(a.network, '')
		FROM libraries l JOIN addons a ON a.id = l.addon_id LEFT JOIN users u ON u.id = a.owner_id
		WHERE l.catalog_type = 'tv' AND a.kind <> '`+KindEclipse+`'`+filter, args...)
	if err != nil {
		return nil, err
	}
	var result []LiveCatalog
	var c LiveCatalog
	var manifest []byte
	var administrator bool
	if _, err := pgx.ForEachRow(rows, []any{&c.Addon.ID, &c.Addon.Kind, &c.Addon.ManifestURL, &manifest, &c.Addon.Enabled,
		&c.Addon.RefreshedAt, &c.Addon.ChosenName, &c.Scope.Owner, &administrator, &c.Key.CatalogType, &c.Key.CatalogID, &c.Addon.Network}, func() error {
		c.Addon.Manifest, c.Addon.ManifestURL = stremio.Manifest{}, OpenAddress(s.box, c.Addon.ManifestURL)
		if err := json.Unmarshal(manifest, &c.Addon.Manifest); err != nil {
			return err
		}
		catalog, ok := c.Addon.Manifest.Catalog(c.Key.CatalogType, c.Key.CatalogID)
		if !ok {
			return nil
		}
		c.Key.AddonID, c.Catalog = c.Addon.ID, catalog
		c.Member = Member(c.Scope, administrator)
		c.Confined = c.Addon.Confined(c.Member)
		result = append(result, c)
		return nil
	}); err != nil {
		return nil, err
	}
	for i := range result {
		if result[i].Guides, err = s.catalogGuides(ctx, s.db, result[i].Key); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func validName(name string) bool {
	if utf8.RuneCountInString(name) > 64 {
		return false
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}
