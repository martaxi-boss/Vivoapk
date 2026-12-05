package admin

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/eclipse"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/localfiles"
	"github.com/moodiness/polyfin/internal/serverfile"
	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/tmdb"
)

// addonJSON describes an addon. Name is the name it is shown under:
// ChosenName, the one it was given, null for its manifest's, else
// ManifestName.
type addonJSON struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	ChosenName   *string   `json:"chosenName"`
	ManifestName string    `json:"manifestName"`
	Version      string    `json:"version"`
	Description  string    `json:"description"`
	Logo         *string   `json:"logo"`
	ManifestURL  string    `json:"manifestUrl"`
	Enabled      bool      `json:"enabled"`
	Resources    []string  `json:"resources"`
	Types        []string  `json:"types"`
	CatalogCount int       `json:"catalogCount"`
	RefreshedAt  time.Time `json:"refreshedAt"`
	// Configurable tells a Stremio or Eclipse addon with a configure
	// page. Its address holds the addon's settings and keys, and is in no
	// answer.
	Configurable bool `json:"configurable"`
	// ConfigureLink is the link Configure opens, signed for the caller and
	// valid configureLinkLife (see configureLink); empty but for a
	// configurable addon whose address the caller may replace.
	ConfigureLink string `json:"configureLink,omitempty"`
	// Kind is "stremio" for a Stremio addon, "eclipse" for an Eclipse
	// music addon, which Music then describes, "m3u", "xtream" or
	// "hdhomerun" for an IPTV source, which Source then describes, or
	// "local" for a local folder, which Folder then describes.
	Kind   string      `json:"kind"`
	Source *sourceJSON `json:"source"`
	Music  *musicJSON  `json:"music"`
	Folder *folderJSON `json:"folder"`
	// Language is the language of a server addon's descriptions, empty
	// for none (see addons.Addon.Language).
	Language string `json:"language"`
	// UsedBy is who uses a server addon; a user's own addon is used by
	// everyone, its owner being the only one to see it.
	UsedBy usedByJSON `json:"usedBy"`
	// Network is where the source is, "local" or "public", as Polyfin
	// last read it, empty while that is not told (see addons.Network):
	// only a source on the local network, the server's or an
	// administrator's own, may name addresses there.
	Network string `json:"network"`
	// EnabledLibraries is, in the answer to adding the addon only, how
	// many of its catalogs that made libraries of.
	EnabledLibraries *int `json:"enabledLibraries,omitempty"`
	// LibraryLimit is, in the answer to adding the addon only,
	// addons.DefaultLibraries when some of its catalogs did not become
	// libraries because the scope had that many already that add a home
	// row, though they would have (see addons.Addon.EnabledByDefault and
	// addons.RowLibrary); 0 otherwise. Its live TV catalogs always do.
	LibraryLimit int `json:"libraryLimit,omitempty"`
	// Libraries tells, in the answer to Refresh, Refresh everything or a
	// new address only, which libraries followed their catalog's new
	// identifier and which were removed with their catalog.
	Libraries *catalogChangesJSON `json:"libraries,omitempty"`
}

// catalogChangesJSON is what a manifest downloaded again did to an
// addon's libraries (see addons.CatalogChanges).
type catalogChangesJSON struct {
	Followed []changedLibraryJSON `json:"followed"`
	Removed  []changedLibraryJSON `json:"removed"`
}

// changedLibraryJSON is a library that followed its catalog's new
// identifier, NewID, or was removed with its catalog, NewID empty.
type changedLibraryJSON struct {
	Name        string `json:"name"`
	CatalogType string `json:"catalogType"`
	CatalogID   string `json:"catalogId"`
	NewID       string `json:"newId,omitempty"`
}

func newCatalogChangesJSON(changes addons.CatalogChanges) *catalogChangesJSON {
	list := func(libraries []addons.ChangedLibrary) []changedLibraryJSON {
		result := make([]changedLibraryJSON, 0, len(libraries))
		for _, l := range libraries {
			result = append(result, changedLibraryJSON{Name: l.Name, CatalogType: l.CatalogType, CatalogID: l.CatalogID, NewID: l.NewID})
		}
		return result
	}
	return &catalogChangesJSON{Followed: list(changes.Followed), Removed: list(changes.Removed)}
}

// usedByJSON is who uses a server addon (see addons.UsedBy): Mode
// "everyone", or "listed" for the groups and users listed by identifier,
// which may be none.
type usedByJSON struct {
	Mode   string   `json:"mode"`
	Groups []string `json:"groups"`
	Users  []string `json:"users"`
}

func newUsedByJSON(usedBy addons.UsedBy) usedByJSON {
	result := usedByJSON{Mode: "everyone", Groups: []string{}, Users: []string{}}
	if usedBy.Listed {
		result.Mode = "listed"
	}
	for _, id := range usedBy.Groups {
		result.Groups = append(result.Groups, id.String())
	}
	for _, id := range usedBy.Users {
		result.Users = append(result.Users, id.String())
	}
	return result
}

// usedBy reads a Used by setting, nil for none, answering 400
// invalid_used_by for an unknown mode or identifier, and for a setting
// given to a scope that is not the server's. Lists given with everyone
// are not kept.
func usedBy(w http.ResponseWriter, scope addons.Scope, body *usedByJSON) (addons.UsedBy, bool) {
	if body == nil {
		return addons.UsedBy{}, true
	}
	result := addons.UsedBy{Listed: body.Mode == "listed"}
	if body.Mode != "everyone" && body.Mode != "listed" || scope.Owner != nil {
		writeError(w, http.StatusBadRequest, "invalid_used_by")
		return addons.UsedBy{}, false
	}
	if !result.Listed {
		return result, true
	}
	for _, list := range []struct {
		from []string
		to   *[]accounts.ID
	}{{body.Groups, &result.Groups}, {body.Users, &result.Users}} {
		for _, raw := range list.from {
			id, err := accounts.ParseID(raw)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid_used_by")
				return addons.UsedBy{}, false
			}
			*list.to = append(*list.to, id)
		}
	}
	return result, true
}

// AddonCaches forgets or makes old what an addon gave: its version lists
// for titles, in memory and saved, telling how many it forgot (see
// library.Service.ForgetAddonVersionLists), or its catalog pages,
// descriptions, page sizes and version lists at once (see
// library.Service.MarkAddonStale).
type AddonCaches interface {
	ForgetAddonVersionLists(ctx context.Context, addon accounts.ID) (int, error)
	MarkAddonStale(ctx context.Context, addon accounts.ID) (library.StaleAddon, error)
}

// forgetVersionLists forgets the version lists of addon, whose address
// was replaced: reconfigured, it may list other streams, which each title
// asks it for again. A failure is logged, the address staying replaced.
func (h *handler) forgetVersionLists(ctx context.Context, addon addons.Addon) {
	if h.AddonCaches == nil {
		return
	}
	forgotten, err := h.AddonCaches.ForgetAddonVersionLists(ctx, addon.ID)
	if err != nil {
		h.Logger.Warn("Forgetting the version lists of an addon whose address was replaced failed", "addon", addon.LogName(), "error", err)
		return
	}
	h.Logger.Info("Forgot the version lists of an addon whose address was replaced", "addon", addon.LogName(), "lists", forgotten)
}

// usedByChanged writes to the activity log that the caller set who uses
// the server addon addon, by the names of the groups, then the users,
// listed.
func (h *handler) usedByChanged(ctx context.Context, addon addons.Addon) {
	var groups, users []string
	if addon.UsedBy.Listed {
		all, err := h.Accounts.Groups(ctx)
		if err != nil {
			h.Logger.Warn("The groups an addon is limited to could not be named", "error", err)
		}
		for _, group := range all {
			if slices.Contains(addon.UsedBy.Groups, group.ID) {
				groups = append(groups, group.Name)
			}
		}
		for _, id := range addon.UsedBy.Users {
			if user, err := h.Accounts.User(ctx, id); err == nil {
				users = append(users, user.Name)
			}
		}
		slices.Sort(groups)
		slices.Sort(users)
	}
	h.Activity.AddonUsedBy(ctx, sessionFrom(ctx).User, addon.Name(), !addon.UsedBy.Listed, slices.Concat(groups, users))
}

// sourceJSON describes an IPTV source: its address, redacted, as it holds
// credentials; how many entries its list has, how it was last fetched and
// when it is fetched again; its import options and its line-up's counts.
type sourceJSON struct {
	Address string `json:"address"`
	// AddressWhole tells an Address shown as it is stored, which holds no
	// credential: a tuner's address, or the path of a list that is a file
	// of the server. Other addresses show their scheme and host only (see
	// iptv.Redact).
	AddressWhole bool       `json:"addressWhole"`
	Channels     int        `json:"channels"`
	CheckedAt    *time.Time `json:"checkedAt"`
	FetchedAt    *time.Time `json:"fetchedAt"`
	NextAt       *time.Time `json:"nextAt"`
	Error        string     `json:"error"`
	// UserAgent is the one its administrator set for its list and
	// streams, empty for the default.
	UserAgent string      `json:"userAgent"`
	Options   optionsJSON `json:"options"`
	Lineup    lineupJSON  `json:"lineup"`
	VOD       vodJSON     `json:"vod"`
	// Tuner describes an HDHomeRun tuner, null for another source.
	Tuner *tunerJSON `json:"tuner"`
}

// tunerJSON describes a tuner: its device identifier, model and tuner
// count, the last failure of its streams other than its tuners being in
// use, and its channel scan under way, null for none.
type tunerJSON struct {
	Device   string     `json:"device"`
	Model    string     `json:"model"`
	Tuners   int        `json:"tuners"`
	Failure  string     `json:"failure"`
	FailedAt *time.Time `json:"failedAt"`
	Scan     *scanJSON  `json:"scan"`
}

type scanJSON struct {
	Progress int `json:"progress"`
	Found    int `json:"found"`
}

type optionsJSON struct {
	Categories   string   `json:"categories"`
	Channels     string   `json:"channels"`
	Excluded     []string `json:"excluded"`
	NewChannels  bool     `json:"newChannels"`
	Numbering    string   `json:"numbering"`
	LiveTv       bool     `json:"liveTv"`
	Movies       bool     `json:"movies"`
	Series       bool     `json:"series"`
	VODExcluded  []string `json:"vodExcluded"`
	VODLibraries string   `json:"vodLibraries"`
	Enrichment   bool     `json:"enrichment"`
	// MetadataNames names the titles after the metadata addons that
	// describe them, while Enrichment is on.
	MetadataNames bool `json:"metadataNames"`
	// DescribeAfterDownload describes, after each successful download, the
	// titles that need it with the metadata addons, in the background,
	// while Enrichment is on.
	DescribeAfterDownload bool `json:"describeAfterDownload"`
	// TitleVersions makes an Xtream account's titles of the same TMDB id
	// versions of one title.
	TitleVersions bool `json:"titleVersions"`
	// FavoritesOnly keeps only the channels a tuner marks favorite.
	FavoritesOnly bool `json:"favoritesOnly"`
}

// vodJSON counts an IPTV source's movies and series (see iptv.VODCounts).
type vodJSON struct {
	Movies           int `json:"movies"`
	Series           int `json:"series"`
	Episodes         int `json:"episodes"`
	ShownMovies      int `json:"shownMovies"`
	ShownSeries      int `json:"shownSeries"`
	MovieCategories  int `json:"movieCategories"`
	SeriesCategories int `json:"seriesCategories"`
}

type lineupJSON struct {
	Categories        int `json:"categories"`
	EnabledCategories int `json:"enabledCategories"`
	Channels          int `json:"channels"`
	EnabledChannels   int `json:"enabledChannels"`
	ShownChannels     int `json:"shownChannels"`
	Mapped            int `json:"mapped"`
	Unmapped          int `json:"unmapped"`
	// Archived counts the channels apps show that have an archive.
	Archived int `json:"archived"`
}

func newAddonJSON(addon addons.Addon) addonJSON {
	var logo *string
	if addon.Manifest.Logo != "" {
		logo = &addon.Manifest.Logo
	}
	var chosen *string
	if addon.ChosenName != "" {
		chosen = &addon.ChosenName
	}
	types, resources := addon.Manifest.Types, addon.Manifest.ResourceNames()
	if addon.Eclipse() {
		types, resources = addon.Music.Types, addon.Music.Resources
	}
	if types == nil {
		types = []string{}
	}
	manifestURL := stremio.RedactManifestURL(addon.ManifestURL)
	switch {
	case addon.Local(), addon.Tuner():
		// A folder's path and a tuner's address hold no credential.
		manifestURL = addon.ManifestURL
	case !addon.Stremio() && !addon.Eclipse():
		manifestURL = iptv.Redact(addon.ManifestURL)
	}
	return addonJSON{
		ID:           addon.ID.String(),
		Name:         addon.Name(),
		ChosenName:   chosen,
		ManifestName: addon.Manifest.Name,
		Version:      addon.Manifest.Version,
		Description:  addon.Manifest.Description,
		Logo:         logo,
		ManifestURL:  manifestURL,
		Enabled:      addon.Enabled,
		Resources:    resources,
		Types:        types,
		CatalogCount: len(addon.Manifest.Catalogs),
		RefreshedAt:  addon.RefreshedAt,
		Configurable: addon.Configurable(),
		Kind:         addon.Kind,
		Music:        newMusicJSON(addon),
		Language:     addon.Language,
		UsedBy:       newUsedByJSON(addon.UsedBy),
		Network:      string(addon.Network),
	}
}

// addonJSON describes an addon, an IPTV source's list, and a local
// folder's scans.
func (h *handler) addonJSON(r *http.Request, scope addons.Scope, addon addons.Addon) (addonJSON, error) {
	result := newAddonJSON(addon)
	if addon.Stremio() || addon.Eclipse() {
		result.ConfigureLink = h.configureLink(r, scope, addon)
		return result, nil
	}
	if addon.Local() {
		folder, err := h.Folders.Folder(r.Context(), addon.ID)
		if err != nil {
			return addonJSON{}, err
		}
		result.Folder = newFolderJSON(folder)
		return result, nil
	}
	source, err := h.IPTV.Source(r.Context(), scope, addon.ID)
	if err != nil {
		return addonJSON{}, err
	}
	o, n, vod := source.Options, source.Lineup, source.VOD
	_, file := serverfile.Path(addon.ManifestURL)
	result.Source = &sourceJSON{Address: result.ManifestURL, AddressWhole: addon.Tuner() || file, Channels: source.Channels, CheckedAt: source.CheckedAt, FetchedAt: source.FetchedAt,
		NextAt: source.NextAt, Error: source.Error, UserAgent: source.UserAgent,
		Options: optionsJSON{Categories: o.Categories, Channels: o.Channels, Excluded: o.Excluded, NewChannels: o.NewChannels, Numbering: o.Numbering,
			LiveTv: o.LiveTv, Movies: o.Movies, Series: o.Series, VODExcluded: o.VODExcluded, VODLibraries: o.VODLibraries, Enrichment: o.Enrichment,
			MetadataNames: o.MetadataNames, DescribeAfterDownload: o.DescribeAfterDownload, TitleVersions: o.TitleVersions, FavoritesOnly: o.FavoritesOnly},
		Lineup: lineupJSON{Categories: n.Categories, EnabledCategories: n.EnabledCategories, Channels: n.Channels, EnabledChannels: n.EnabledChannels,
			ShownChannels: n.ShownChannels, Mapped: n.Mapped, Unmapped: n.Unmapped, Archived: n.Archived},
		VOD: vodJSON(vod)}
	if t := source.Tuner; t != nil {
		result.Source.Tuner = &tunerJSON{Device: t.Device, Model: t.Model, Failure: t.Failure, FailedAt: t.FailedAt}
		if source.MaxConnections != nil {
			result.Source.Tuner.Tuners = *source.MaxConnections
		}
		if t.Scan != nil {
			result.Source.Tuner.Scan = &scanJSON{Progress: t.Scan.Progress, Found: t.Scan.Found}
		}
	}
	return result, nil
}

type libraryJSON struct {
	AddonID     string  `json:"addonId"`
	AddonName   string  `json:"addonName"`
	CatalogType string  `json:"catalogType"`
	CatalogID   string  `json:"catalogId"`
	CatalogName string  `json:"catalogName"`
	Name        *string `json:"name"`
	// AppName is the name Jellyfin apps show, which tells apart libraries
	// with the same name; nil when apps do not show the library.
	AppName   *string `json:"appName"`
	Enabled   bool    `json:"enabled"`
	Browsable bool    `json:"browsable"`
	// Genre is the genre an enabled library is narrowed to, null for the
	// whole catalog; Genres those it may be narrowed to (see
	// addons.GenreChoices). MaxItems is the most titles it lists, in place
	// of the server's catalog limit, null for that limit.
	// Filterable tells whether it takes a genre and a maximum: false for
	// live TV and music catalogs.
	Genre      *string  `json:"genre"`
	Genres     []string `json:"genres"`
	MaxItems   *int     `json:"maxItems"`
	Filterable bool     `json:"filterable"`
	// HideInMenus leaves an enabled library out of the web player's menus
	// (see addons.Library.HideInMenus); false for any other catalog.
	HideInMenus bool `json:"hideInMenus"`
	// SkipLocal leaves out of an enabled library the titles local folders
	// hold (see addons.Library.SkipLocal); Skippable tells whether the
	// catalog takes it.
	SkipLocal bool `json:"skipLocal"`
	Skippable bool `json:"skippable"`
	// ShowAs is how an enabled library shows its catalog's titles, one of
	// ShowAsChoices (see addons.Library.ShowAs), null while none is chosen:
	// a catalog of other videos then shows as home videos until Polyfin
	// decides from its first page, an anime catalog as movies and shows,
	// the others as listed. ShowAsChoices is empty for a catalog that
	// takes none.
	ShowAs        *string  `json:"showAs"`
	ShowAsChoices []string `json:"showAsChoices"`
	// ItemID is the library's item in Jellyfin apps, null for a catalog
	// that is not an enabled library. Image is how it finds the image apps
	// show on its tile: "none", "automatic", "generated", or "custom" when
	// one was uploaded for it; ImageTag tags that image, served as the
	// item's Primary image, null when it shows none.
	ItemID   *string `json:"itemId"`
	Image    string  `json:"image"`
	ImageTag *string `json:"imageTag"`
	// Guide is the first XMLTV guide of an enabled live TV catalog (an
	// empty address when it has none), with the catalog's channels and
	// those mapped; Guides are all of them. Both are null for any other
	// library.
	Guide  *libraryGuideJSON `json:"guide"`
	Guides []guideJSON       `json:"guides"`
	// Refreshable tells whether an enabled library of the server's has its
	// descriptions read again on request, and Refresh how its last
	// refresh since the server started stands, null for none.
	Refreshable bool                `json:"refreshable"`
	Refresh     *descriptionRunJSON `json:"refresh"`
	// New tells a live TV catalog that is not a library, which its addon
	// added after it was installed (see addons.Library.New).
	New bool `json:"new"`
}

// libraryGuideJSON describes a live TV catalog's first XMLTV guide, as
// v0.8 did: its address, redacted as it may embed credentials (empty when
// it has none), its last download, and the catalog's channels and those
// mapped to a guide channel.
type libraryGuideJSON struct {
	URL       string     `json:"url"`
	CheckedAt *time.Time `json:"checkedAt"`
	FetchedAt *time.Time `json:"fetchedAt"`
	Channels  int        `json:"channels"`
	Matched   int        `json:"matched"`
	Error     string     `json:"error"`
	// NextAt is when the guide is fetched again: the settings'
	// LiveTvRefreshHours after its last attempt, sooner after a failure,
	// within the 5 minutes the guides due are looked for.
	NextAt *time.Time `json:"nextAt"`
}

// guideJSON describes an XMLTV guide of a live TV catalog: its address,
// redacted, its last download and what it held.
type guideJSON struct {
	ID         string     `json:"id"`
	Position   int        `json:"position"`
	URL        string     `json:"url"`
	CheckedAt  *time.Time `json:"checkedAt"`
	FetchedAt  *time.Time `json:"fetchedAt"`
	NextAt     *time.Time `json:"nextAt"`
	Channels   int        `json:"channels"`
	Programmes int        `json:"programmes"`
	Error      string     `json:"error"`
}

func (h *handler) nextGuideFetch(guide addons.Guide, refreshHours int) *time.Time {
	// A failed download is tried again sooner (see iptv.Backoff).
	if h.Guides != nil {
		if at, ok := h.Guides.GuideRetry(guide.ID); ok {
			return &at
		}
	}
	if guide.CheckedAt == nil {
		return nil
	}
	return new(guide.CheckedAt.Add(time.Duration(refreshHours) * time.Hour))
}

func (h *handler) newGuideJSON(guide addons.Guide, refreshHours int) guideJSON {
	return guideJSON{ID: guide.ID.String(), Position: guide.Position, URL: redactGuideURL(guide.URL), CheckedAt: guide.CheckedAt,
		FetchedAt: guide.FetchedAt, NextAt: h.nextGuideFetch(guide, refreshHours), Channels: guide.Channels, Programmes: guide.Programmes,
		Error: guide.Error}
}

func (h *handler) newGuidesJSON(guides []addons.Guide, refreshHours int) []guideJSON {
	if guides == nil {
		return nil
	}
	result := make([]guideJSON, 0, len(guides))
	for _, g := range guides {
		result = append(result, h.newGuideJSON(g, refreshHours))
	}
	return result
}

// newLibraryGuideJSON describes a library's first guide, nil for a library
// that is not an enabled live TV catalog.
func (h *handler) newLibraryGuideJSON(l addons.Library, refreshHours int) *libraryGuideJSON {
	if l.Guides == nil {
		return nil
	}
	result := &libraryGuideJSON{Channels: l.GuideChannels, Matched: l.GuideMapped}
	if len(l.Guides) > 0 {
		first := l.Guides[0]
		result.URL, result.CheckedAt, result.FetchedAt, result.Error = redactGuideURL(first.URL), first.CheckedAt, first.FetchedAt, first.Error
		result.NextAt = h.nextGuideFetch(first, refreshHours)
	}
	return result
}

// redactGuideURL keeps a guide address's scheme and host: its path, query
// and credentials may hold the user's. A file of the server is shown
// whole: its path holds no credential.
func redactGuideURL(guideURL string) string {
	if guideURL == "" {
		return ""
	}
	if path, ok := serverfile.Path(guideURL); ok {
		return path
	}
	parsed, err := url.Parse(guideURL)
	if err != nil {
		return "…"
	}
	if (parsed.Path == "" || parsed.Path == "/") && parsed.RawQuery == "" && parsed.User == nil {
		return parsed.Scheme + "://" + parsed.Host + "/"
	}
	return parsed.Scheme + "://" + parsed.Host + "/…"
}

// writeLibraries answers a scope's libraries with the names apps show
// them under. A user's own libraries follow the server's when they use
// them, as in their apps, those of the server's addons they use (see
// addons.UsedBy); the server's are named as for a user without
// libraries of their own. Live TV catalogs list channels, not a library:
// they have no such name.
func (h *handler) writeLibraries(w http.ResponseWriter, r *http.Request, scope addons.Scope, libraries []addons.Library) {
	var shown []addons.Library
	// A scope with an owner is the caller's own (see scope).
	if user := sessionFrom(r.Context()).User; scope.Owner != nil && user.UseSharedAddons {
		list, err := h.Addons.Libraries(r.Context(), addons.Shared())
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		shown = slices.DeleteFunc(list, func(l addons.Library) bool {
			addon, err := h.Addons.Find(r.Context(), l.AddonID)
			return !l.Enabled || !l.AddonActive || library.LiveCatalog(l.Catalog.Type) || err != nil || !addon.UsedBy.Uses(user)
		})
	}
	first := len(shown)
	var positions []int // libraries index of each shown library of the scope
	for i, l := range libraries {
		if l.Enabled && l.AddonActive && !library.LiveCatalog(l.Catalog.Type) {
			shown = append(shown, l)
			positions = append(positions, i)
		}
	}
	appNames := make([]*string, len(libraries))
	for i, name := range library.LibraryNames(shown, h.Accounts.Settings().Language)[first:] {
		appNames[positions[i]] = &name
	}
	var images []library.LibraryImage
	if h.LibraryImages != nil {
		var err error
		if images, err = h.LibraryImages.LibraryImages(r.Context(), scope, confined(r), libraries); err != nil {
			h.internalError(w, r, err)
			return
		}
	}
	var refreshes map[accounts.ID]library.DescriptionRun
	kinds := map[accounts.ID]addons.Addon{}
	if scope.Owner == nil && h.LibraryRefreshes != nil {
		refreshes = h.LibraryRefreshes.LibraryRefreshes()
		list, err := h.Addons.Addons(r.Context(), scope)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		for _, addon := range list {
			kinds[addon.ID] = addon
		}
	}
	result := make([]libraryJSON, 0, len(libraries))
	for i, l := range libraries {
		entry := libraryJSON{
			AddonID:     l.AddonID.String(),
			AddonName:   l.AddonName,
			CatalogType: l.Catalog.Type,
			CatalogID:   l.Catalog.ID,
			CatalogName: l.Catalog.Name,
			Name:        l.Name,
			AppName:     appNames[i],
			Enabled:     l.Enabled,
			Browsable:   l.Catalog.Browsable(),
			New:         l.New,
			Genres:      []string{},
			Filterable:  l.Filterable,
			HideInMenus: l.HideInMenus,
			SkipLocal:   l.SkipLocal,
			Skippable:   l.Skippable,
			Image:       l.Image,
			Guide:       h.newLibraryGuideJSON(l, h.Accounts.Settings().LiveTvRefreshHours),
			Guides:      h.newGuidesJSON(l.Guides, h.Accounts.Settings().LiveTvRefreshHours),
		}
		if l.Filterable {
			entry.Genres = append(entry.Genres, addons.GenreChoices(l.Catalog)...)
		}
		if l.Genre != "" {
			entry.Genre = new(l.Genre)
		}
		if l.ShowAs != "" {
			entry.ShowAs = new(l.ShowAs)
		}
		entry.ShowAsChoices = l.ShowAsChoices
		if entry.ShowAsChoices == nil {
			entry.ShowAsChoices = []string{}
		}
		if l.MaxItems > 0 {
			entry.MaxItems = new(l.MaxItems)
		}
		if addon, ok := kinds[l.AddonID]; ok && l.Enabled {
			entry.Refreshable = library.Refreshable(addon, l.Catalog)
			if state, ok := refreshes[library.LibraryID(l)]; ok && entry.Refreshable {
				entry.Refresh = newDescriptionRunJSON(state)
			}
		}
		if images != nil && images[i].ID != (accounts.ID{}) {
			entry.ItemID = new(images[i].ID.String())
			if images[i].Uploaded {
				entry.Image = "custom"
			}
			if images[i].URL != "" {
				entry.ImageTag = new(library.ImageTag(images[i].URL))
			}
		}
		result = append(result, entry)
	}
	writeJSON(w, http.StatusOK, result)
}

// scope resolves the {scope} path value: the server's addons for
// administrators, or the caller's own.
func (h *handler) scope(w http.ResponseWriter, r *http.Request) (addons.Scope, bool) {
	user := sessionFrom(r.Context()).User
	switch r.PathValue("scope") {
	case "shared":
		if !user.IsAdministrator {
			writeError(w, http.StatusForbidden, "forbidden")
			return addons.Scope{}, false
		}
		return addons.Shared(), true
	case "me":
		return addons.Personal(user.ID), true
	default:
		writeError(w, http.StatusNotFound, "not_found")
		return addons.Scope{}, false
	}
}

// confined reports whether the caller's addon requests must stay on public
// addresses: only administrators may make the server reach local networks.
func confined(r *http.Request) bool {
	return !sessionFrom(r.Context()).User.IsAdministrator
}

// serverFileRefused answers 403 local_file_refused and reports true when
// one of addresses is a file of the server and the caller is no
// administrator: only administrators may have the server read its files.
func serverFileRefused(w http.ResponseWriter, r *http.Request, addresses ...string) bool {
	if !confined(r) || !slices.ContainsFunc(addresses, func(a string) bool { _, file := serverfile.Path(a); return file }) {
		return false
	}
	writeError(w, http.StatusForbidden, "local_file_refused")
	return true
}

// personalAddonsRefused answers 403 and reports true when scope is the
// caller's own addons and their apps do not use them (see
// library.viewSources): personal_addons_disabled while the server or the
// caller's own permission turned them off, parental_control_own_sources
// while the caller's parental control or blocked genres keep them to the
// server's addons. Such addons and smart lists are kept, and may be turned
// off or removed, but not added, replaced, refreshed, turned on or
// changed.
func (h *handler) personalAddonsRefused(w http.ResponseWriter, r *http.Request, scope addons.Scope) bool {
	if scope.Owner == nil {
		return false
	}
	user := sessionFrom(r.Context()).User
	switch {
	case !h.Accounts.Settings().PersonalAddonsAllowed(user):
		writeError(w, http.StatusForbidden, "personal_addons_disabled")
	case user.Restricted():
		writeError(w, http.StatusForbidden, "parental_control_own_sources")
	default:
		return false
	}
	return true
}

// addonError answers the client-facing addon errors and reports whether err
// was one of them.
func addonError(w http.ResponseWriter, err error) bool {
	for _, known := range []struct {
		err    error
		status int
		code   string
	}{
		{stremio.ErrInvalidManifestURL, http.StatusBadRequest, "invalid_manifest_url"},
		{stremio.ErrPrivateNetwork, http.StatusForbidden, "private_network"},
		{stremio.ErrInvalidManifest, http.StatusUnprocessableEntity, "invalid_manifest"},
		{stremio.ErrUnreachable, http.StatusBadGateway, "addon_unreachable"},
		{addons.ErrExists, http.StatusConflict, "addon_exists"},
		{addons.ErrNotFound, http.StatusNotFound, "not_found"},
		{addons.ErrInvalidOrder, http.StatusBadRequest, "invalid_order"},
		{addons.ErrInvalidLibrary, http.StatusBadRequest, "invalid_library"},
		{addons.ErrInvalidLibraryName, http.StatusBadRequest, "invalid_library_name"},
		{addons.ErrInvalidLibraryGenre, http.StatusBadRequest, "invalid_library_genre"},
		{addons.ErrInvalidLibraryMaxItems, http.StatusBadRequest, "invalid_library_max_items"},
		{addons.ErrInvalidGuideURL, http.StatusBadRequest, "invalid_guide_url"},
		{addons.ErrNotStremio, http.StatusBadRequest, "invalid_request"},
		{addons.ErrInvalidLanguage, http.StatusBadRequest, "invalid_language"},
		{addons.ErrInvalidUsedBy, http.StatusBadRequest, "invalid_used_by"},
		{addons.ErrNotEclipse, http.StatusBadRequest, "invalid_request"},
		{addons.ErrUsedByEveryone, http.StatusConflict, "used_by_everyone"},
		{addons.ErrInvalidName, http.StatusBadRequest, "invalid_addon_name"},
		{addons.ErrNotRenamable, http.StatusBadRequest, "addon_not_renamable"},
		{addons.ErrKindChanged, http.StatusUnprocessableEntity, "addon_kind_changed"},
		{eclipse.ErrInvalidSettings, http.StatusBadRequest, "invalid_addon_settings"},
		{iptv.ErrInvalidName, http.StatusBadRequest, "invalid_source_name"},
		{iptv.ErrInvalidAddress, http.StatusBadRequest, "invalid_source_address"},
		{iptv.ErrInvalidUserAgent, http.StatusBadRequest, "invalid_user_agent"},
		{iptv.ErrLocalFile, http.StatusForbidden, "local_file_refused"},
		{serverfile.ErrMissing, http.StatusBadRequest, "file_missing"},
		{serverfile.ErrUnreadable, http.StatusBadRequest, "file_unreadable"},
		{localfiles.ErrInvalidName, http.StatusBadRequest, "invalid_folder_name"},
		{localfiles.ErrInvalidPath, http.StatusBadRequest, "invalid_folder_path"},
		{localfiles.ErrInvalidAddress, http.StatusBadRequest, "invalid_share_address"},
		{localfiles.ErrInvalidUser, http.StatusBadRequest, "invalid_share_user"},
		{localfiles.ErrInvalidEndpoint, http.StatusBadRequest, "invalid_share_endpoint"},
		{localfiles.ErrInvalidKey, http.StatusBadRequest, "invalid_share_key"},
		{localfiles.ErrInvalidRemote, http.StatusBadRequest, "invalid_rclone_remote"},
		{localfiles.ErrInvalidPollMinutes, http.StatusBadRequest, "invalid_poll_minutes"},
		{localfiles.ErrInvalidKind, http.StatusBadRequest, "invalid_folder_kind"},
		{localfiles.ErrInvalidIMDb, http.StatusBadRequest, "invalid_imdb_id"},
		{localfiles.ErrInvalidEpisode, http.StatusBadRequest, "invalid_episode"},
		{localfiles.ErrSearchFailed, http.StatusBadGateway, "title_search_failed"},
		{localfiles.ErrInvalidNumbering, http.StatusBadRequest, "invalid_numbering"},
		{localfiles.ErrNoGroups, http.StatusBadGateway, "episode_groups_unreachable"},
		{library.ErrUnknownGroup, http.StatusBadRequest, "unknown_episode_group"},
		{tmdb.ErrNoKey, http.StatusConflict, "no_tmdb_key"},
		{iptv.ErrInvalidList, http.StatusUnprocessableEntity, "invalid_channel_list"},
		{iptv.ErrTooLarge, http.StatusUnprocessableEntity, "channel_list_too_large"},
		{iptv.ErrLoginRefused, http.StatusUnprocessableEntity, "iptv_login_refused"},
		{iptv.ErrInvalidOptions, http.StatusBadRequest, "invalid_options"},
		{iptv.ErrInvalidCategoryName, http.StatusBadRequest, "invalid_category_name"},
		{iptv.ErrCategoryNotCustom, http.StatusBadRequest, "category_not_custom"},
		{iptv.ErrInvalidOrder, http.StatusBadRequest, "invalid_order"},
		{iptv.ErrInvalidChannelName, http.StatusBadRequest, "invalid_channel_name"},
		{iptv.ErrInvalidLogo, http.StatusBadRequest, "invalid_logo"},
		{iptv.ErrInvalidDescription, http.StatusBadRequest, "invalid_description"},
		{iptv.ErrInvalidCategory, http.StatusBadRequest, "invalid_category"},
		{iptv.ErrInvalidNumber, http.StatusBadRequest, "invalid_number"},
		{iptv.ErrInvalidMove, http.StatusBadRequest, "invalid_move"},
		{iptv.ErrInvalidBulk, http.StatusBadRequest, "invalid_bulk"},
		{iptv.ErrInvalidStreams, http.StatusBadRequest, "invalid_streams"},
		{iptv.ErrInvalidStreamURL, http.StatusBadRequest, "invalid_stream_url"},
		// The admin app bounds labels: only a hand-made request is refused.
		{iptv.ErrInvalidStreamLabel, http.StatusBadRequest, "invalid_request"},
		{iptv.ErrStreamNotCustom, http.StatusBadRequest, "stream_not_custom"},
		{iptv.ErrTunerAdded, http.StatusConflict, "tuner_added"},
		{iptv.ErrNotTuner, http.StatusBadRequest, "invalid_request"},
		{addons.ErrTooManyGuides, http.StatusBadRequest, "too_many_guides"},
		{addons.ErrInvalidGuide, http.StatusBadRequest, "invalid_guide"},
		{library.ErrInvalidMode, http.StatusBadRequest, "invalid_mode"},
		{library.ErrInvalidMapping, http.StatusBadRequest, "invalid_mapping"},
		{library.ErrNotFound, http.StatusNotFound, "not_found"},
	} {
		if errors.Is(err, known.err) {
			writeError(w, known.status, known.code)
			return true
		}
	}
	return false
}

func (h *handler) answerAddon(w http.ResponseWriter, r *http.Request, scope addons.Scope, status int, addon addons.Addon, err error) {
	h.answerAddonChanges(w, r, scope, status, addon, nil, err)
}

// answerAddonChanges answers with the addon and, unless nil, what its
// manifest downloaded again did to its libraries.
func (h *handler) answerAddonChanges(w http.ResponseWriter, r *http.Request, scope addons.Scope, status int, addon addons.Addon,
	changes *addons.CatalogChanges, err error) {
	if addonError(w, err) {
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	result, err := h.addonJSON(r, scope, addon)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	if changes != nil {
		result.Libraries = newCatalogChangesJSON(*changes)
	}
	writeJSON(w, status, result)
}

func (h *handler) listAddons(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok {
		return
	}
	installed, err := h.Addons.Addons(r.Context(), scope)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	result := make([]addonJSON, 0, len(installed))
	for _, addon := range installed {
		described, err := h.addonJSON(r, scope, addon)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		result = append(result, described)
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *handler) installAddon(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok || h.personalAddonsRefused(w, r, scope) {
		return
	}
	var body struct {
		ManifestURL string      `json:"manifestUrl"`
		UsedBy      *usedByJSON `json:"usedBy"`
	}
	if !decode(w, r, &body) {
		return
	}
	limited, ok := usedBy(w, scope, body.UsedBy)
	if !ok {
		return
	}
	addon, err := h.Addons.InstallFor(r.Context(), scope, body.ManifestURL, confined(r), limited)
	if addonError(w, err) {
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.Activity.AddonInstalled(r.Context(), sessionFrom(r.Context()).User, addon.Name(), addon.Manifest.Version, scope.Owner == nil)
	if addon.UsedBy.Listed {
		h.usedByChanged(r.Context(), addon)
	}
	result, err := h.addonJSON(r, scope, addon)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	// How many of its catalogs it made libraries of: none tells the admin
	// app to say where its catalogs are, and why when the scope's
	// libraries reached the limit of those made automatically.
	libraries, err := h.Addons.Libraries(r.Context(), scope)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	enabled, rows, held := 0, 0, false
	for _, l := range libraries {
		switch {
		case l.AddonID == addon.ID && !l.Enabled:
			held = held || addons.RowLibrary(l.Catalog.Type) && addon.EnabledByDefault(l.Catalog)
		case !l.Enabled:
		case l.AddonID == addon.ID:
			enabled++
			fallthrough
		default:
			if addons.RowLibrary(l.Catalog.Type) {
				rows++
			}
		}
	}
	result.EnabledLibraries = &enabled
	if held && rows >= addons.DefaultLibraries {
		result.LibraryLimit = addons.DefaultLibraries
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *handler) updateAddon(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Enabled     *bool       `json:"enabled"`
		ManifestURL *string     `json:"manifestUrl"`
		Language    *string     `json:"language"`
		UsedBy      *usedByJSON `json:"usedBy"`
		Name        *string     `json:"name"`
	}
	if !decode(w, r, &body) {
		return
	}
	if body.ManifestURL == nil && body.Enabled == nil && body.Language == nil && body.UsedBy == nil && body.Name == nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	limited, ok := usedBy(w, scope, body.UsedBy)
	if !ok {
		return
	}
	if (body.ManifestURL != nil || (body.Enabled != nil && *body.Enabled)) && h.personalAddonsRefused(w, r, scope) {
		return
	}
	// A language is checked before anything changes, so that a refused one
	// changes nothing else.
	if body.Language != nil && *body.Language != "" && (scope.Owner != nil || !accounts.MetadataLanguageCode(*body.Language)) {
		writeError(w, http.StatusBadRequest, "invalid_language")
		return
	}
	var addon addons.Addon
	var changes *addons.CatalogChanges
	var err error
	// A name comes first, so that a refused one changes nothing else. A
	// user names their own addons even while they may not use them.
	if body.Name != nil {
		var before addons.Addon
		if before, err = h.Addons.Find(r.Context(), id); err == nil {
			addon, err = h.Addons.SetName(r.Context(), scope, id, *body.Name)
		}
		if err == nil && before.Name() != addon.Name() {
			h.Activity.AddonRenamed(r.Context(), sessionFrom(r.Context()).User, before.Name(), addon.Name(), scope.Owner == nil)
		}
	}
	if err == nil && body.ManifestURL != nil {
		var replaced addons.CatalogChanges
		if addon, replaced, err = h.Addons.Replace(r.Context(), scope, id, *body.ManifestURL, confined(r)); err == nil {
			changes = &replaced
			h.forgetVersionLists(r.Context(), addon)
		}
	}
	if err == nil && body.Enabled != nil {
		addon, err = h.Addons.SetEnabled(r.Context(), scope, id, *body.Enabled)
	}
	if err == nil && body.Language != nil {
		addon, err = h.Addons.SetLanguage(r.Context(), scope, id, *body.Language)
	}
	if err == nil && body.UsedBy != nil {
		var before addons.Addon
		if before, err = h.Addons.Find(r.Context(), id); err == nil {
			addon, err = h.Addons.SetUsedBy(r.Context(), id, limited)
		}
		if err == nil && !sameUsedBy(before.UsedBy, addon.UsedBy) {
			h.usedByChanged(r.Context(), addon)
		}
	}
	h.answerAddonChanges(w, r, scope, http.StatusOK, addon, changes, err)
}

// sameUsedBy reports whether two Used by settings, as stored, are the
// same.
func sameUsedBy(a, b addons.UsedBy) bool {
	return a.Listed == b.Listed && slices.Equal(a.Groups, b.Groups) && slices.Equal(a.Users, b.Users)
}

// groupSource answers PUT (uses) or DELETE on a group's server source:
// the group is listed in, or taken off, the source's Used by, the rest of
// the setting as it is, and the answer is the source. A source used by
// everyone is left unchanged: 409 used_by_everyone, as its Used by lists
// no group to change.
func (h *handler) groupSource(uses bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		group, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		id, ok := pathID(w, r, "source")
		if !ok {
			return
		}
		_, err := h.Accounts.Group(r.Context(), group)
		if accountError(w, err) {
			return
		}
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		addon, changed, err := h.Addons.SetGroupUse(r.Context(), id, group, uses)
		if err == nil && changed {
			h.usedByChanged(r.Context(), addon)
		}
		h.answerAddon(w, r, addons.Shared(), http.StatusOK, addon, err)
	}
}

func (h *handler) refreshAddon(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok || h.personalAddonsRefused(w, r, scope) {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	// A local folder is scanned again, in the background: the answer
	// tells the scan under way.
	if h.Folders != nil && scope.Owner == nil {
		if _, err := h.Folders.Folder(r.Context(), id); err == nil {
			h.scanFolder(w, r, scope, id)
			return
		}
	}
	// An IPTV source fetches its channel list again; how it went is in the
	// answer.
	if _, err := h.IPTV.Source(r.Context(), scope, id); err == nil {
		err := h.IPTV.Refresh(context.WithoutCancel(r.Context()), scope, id, confined(r))
		addon, findErr := h.Addons.Find(r.Context(), id)
		h.answerAddon(w, r, scope, http.StatusOK, addon, errors.Join(err, findErr))
		return
	}
	addon, changes, err := h.Addons.Refresh(r.Context(), scope, id, confined(r))
	h.answerAddonChanges(w, r, scope, http.StatusOK, addon, &changes, err)
}

// refreshAddonAll answers Refresh everything on an addon's page: its
// manifest is downloaded again, as Refresh does, then what Polyfin keeps
// of its answers is made old or forgotten (see AddonCaches), to be asked
// for again as it is next needed, not at once. An IPTV source or a local
// folder is refused, as for Replace the address (ErrNotStremio).
func (h *handler) refreshAddonAll(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok || h.personalAddonsRefused(w, r, scope) {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	addon, changes, err := h.Addons.Refresh(r.Context(), scope, id, confined(r))
	if err == nil && h.AddonCaches != nil {
		var stale library.StaleAddon
		if stale, err = h.AddonCaches.MarkAddonStale(context.WithoutCancel(r.Context()), addon.ID); err == nil {
			h.Logger.Info("Made what an addon gave old, to be asked for again", "addon", addon.LogName(), "pages", stale.Pages,
				"descriptions", stale.Descriptions, "lists", stale.VersionLists)
		}
	}
	h.answerAddonChanges(w, r, scope, http.StatusOK, addon, &changes, err)
}

func (h *handler) removeAddon(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	addon, err := h.Addons.Remove(r.Context(), scope, id)
	if addonError(w, err) {
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.Activity.AddonRemoved(r.Context(), sessionFrom(r.Context()).User, addon.Name(), scope.Owner == nil)
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) reorderAddons(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok {
		return
	}
	var body struct {
		IDs []string `json:"ids"`
	}
	if !decode(w, r, &body) {
		return
	}
	ids := make([]accounts.ID, 0, len(body.IDs))
	for _, raw := range body.IDs {
		id, err := accounts.ParseID(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_order")
			return
		}
		ids = append(ids, id)
	}
	err := h.Addons.Reorder(r.Context(), scope, ids)
	if addonError(w, err) {
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) listLibraries(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok {
		return
	}
	libraries, err := h.Addons.Libraries(r.Context(), scope)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeLibraries(w, r, scope, libraries)
}

func (h *handler) saveLibraries(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok {
		return
	}
	var body struct {
		Libraries []struct {
			AddonID     string  `json:"addonId"`
			CatalogType string  `json:"catalogType"`
			CatalogID   string  `json:"catalogId"`
			Name        *string `json:"name"`
			Genre       *string `json:"genre"`
			// MaxItems is read as any number, so that one that is not a
			// whole number is refused as a maximum, not as a request.
			MaxItems    *float64 `json:"maxItems"`
			HideInMenus bool     `json:"hideInMenus"`
			SkipLocal   bool     `json:"skipLocal"`
			// ShowAs is one of the catalog's showAsChoices, null to keep
			// the one the library has, which may not be chosen yet.
			ShowAs *string `json:"showAs"`
		} `json:"libraries"`
		// ShownNew are the catalogs the saving page showed as new: they
		// are no longer, and one a refresh marked since stays new.
		ShownNew []struct {
			AddonID     string `json:"addonId"`
			CatalogType string `json:"catalogType"`
			CatalogID   string `json:"catalogId"`
		} `json:"shownNew"`
	}
	if !decodeUpTo(w, r, &body, maxLibrariesBody) {
		return
	}
	choices := make([]addons.LibraryChoice, 0, len(body.Libraries))
	for _, library := range body.Libraries {
		id, err := accounts.ParseID(library.AddonID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_library")
			return
		}
		choice := addons.LibraryChoice{AddonID: id, CatalogType: library.CatalogType, CatalogID: library.CatalogID,
			Name: library.Name, Genre: library.Genre, HideInMenus: library.HideInMenus, SkipLocal: library.SkipLocal}
		if library.ShowAs != nil {
			choice.ShowAs = *library.ShowAs
		}
		if max := library.MaxItems; max != nil {
			if *max != math.Trunc(*max) || *max < 1 || *max > addons.MaxLibraryItems {
				writeError(w, http.StatusBadRequest, "invalid_library_max_items")
				return
			}
			choice.MaxItems = new(int(*max))
		}
		choices = append(choices, choice)
	}
	shown := make([]addons.LibraryKey, 0, len(body.ShownNew))
	for _, key := range body.ShownNew {
		id, err := accounts.ParseID(key.AddonID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_library")
			return
		}
		shown = append(shown, addons.LibraryKey{AddonID: id, CatalogType: key.CatalogType, CatalogID: key.CatalogID})
	}
	// The libraries that switch between home videos and movies and shows
	// give their users' data to the items their titles become.
	before, err := h.Addons.Libraries(r.Context(), scope)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	libraries, err := h.Addons.SetLibraries(r.Context(), scope, choices, shown...)
	if addonError(w, err) {
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	if h.ShownTitles != nil {
		if err := h.ShownTitles.FollowTitles(r.Context(), before, libraries); err != nil {
			h.Logger.Error("Users' data could not follow the titles of libraries shown otherwise", "error", err)
		}
		// A library of other videos made now is shown as its first page
		// tells, unless one chose how.
		if err := h.ShownTitles.DecideShowAs(r.Context(), scope); err != nil {
			h.Logger.Error("How libraries show their titles could not be decided", "error", err)
		}
		if libraries, err = h.Addons.Libraries(r.Context(), scope); err != nil {
			h.internalError(w, r, err)
			return
		}
	}
	h.writeLibraries(w, r, scope, libraries)
}

type guideRequest struct {
	AddonID     string `json:"addonId"`
	CatalogType string `json:"catalogType"`
	CatalogID   string `json:"catalogId"`
	URL         string `json:"url"`
}

// guideTarget reads the catalog a guide request is for.
func guideTarget(w http.ResponseWriter, body guideRequest) (addons.LibraryKey, bool) {
	id, err := accounts.ParseID(body.AddonID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_library")
		return addons.LibraryKey{}, false
	}
	return addons.LibraryKey{AddonID: id, CatalogType: body.CatalogType, CatalogID: body.CatalogID}, true
}

// saveGuide sets the XMLTV guide address of one of the scope's enabled live
// TV catalogs, an empty one removing it, and fetches the guide at once. It
// answers the scope's libraries, which tell how the fetch went.
func (h *handler) saveGuide(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok {
		return
	}
	var body guideRequest
	if !decode(w, r, &body) {
		return
	}
	key, ok := guideTarget(w, body)
	if !ok || (body.URL != "" && h.personalAddonsRefused(w, r, scope)) || serverFileRefused(w, r, body.URL) {
		return
	}
	_, err := h.Addons.SetGuide(r.Context(), scope, key, body.URL)
	if err == nil && body.URL != "" {
		// A turned-off addon's guide is kept, and fetched once it is on.
		if err = h.fetchGuide(r, scope, key); errors.Is(err, addons.ErrInvalidLibrary) {
			err = nil
		}
	}
	h.answerGuide(w, r, scope, err)
}

// refreshGuide fetches the XMLTV guide of one of the scope's live TV
// catalogs now, answering the scope's libraries.
func (h *handler) refreshGuide(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.scope(w, r)
	if !ok || h.personalAddonsRefused(w, r, scope) {
		return
	}
	var body guideRequest
	if !decode(w, r, &body) {
		return
	}
	key, ok := guideTarget(w, body)
	if !ok {
		return
	}
	h.answerGuide(w, r, scope, h.fetchGuide(r, scope, key))
}

// fetchGuide fetches a guide for a request, to its end even when the admin
// app leaves: the download is worth keeping.
func (h *handler) fetchGuide(r *http.Request, scope addons.Scope, key addons.LibraryKey) error {
	if h.Guides == nil {
		return errors.New("no guide refresher")
	}
	return h.Guides.RefreshGuide(context.WithoutCancel(r.Context()), scope, key)
}

// answerGuide answers a guide request with the scope's libraries.
func (h *handler) answerGuide(w http.ResponseWriter, r *http.Request, scope addons.Scope, err error) {
	if addonError(w, err) {
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	libraries, err := h.Addons.Libraries(r.Context(), scope)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeLibraries(w, r, scope, libraries)
}

// addonPreferencesJSON is whether a user sees the server's addons.
// ParentalControl is set while the user's parental control or blocked
// genres hide titles: they then see the server's addons, and only them, in
// their apps.
// PersonalAddons is unset while the server or the user's own permission
// turned their own addons off: they then see the server's addons, and only
// them, too.
type addonPreferencesJSON struct {
	UseSharedAddons bool `json:"useSharedAddons"`
	ParentalControl bool `json:"parentalControl"`
	PersonalAddons  bool `json:"personalAddons"`
}

func (h *handler) addonPreferences(w http.ResponseWriter, r *http.Request) {
	user := sessionFrom(r.Context()).User
	restricted := user.Restricted()
	personal := h.Accounts.Settings().PersonalAddonsAllowed(user)
	writeJSON(w, http.StatusOK, addonPreferencesJSON{UseSharedAddons: user.UseSharedAddons || restricted || !personal, ParentalControl: restricted,
		PersonalAddons: personal})
}

func (h *handler) saveAddonPreferences(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UseSharedAddons bool `json:"useSharedAddons"`
	}
	if !decode(w, r, &body) {
		return
	}
	user := sessionFrom(r.Context()).User
	// The server's addons give the ratings and genres that parental control
	// and blocked genres hide titles by.
	if user.Restricted() && !body.UseSharedAddons {
		writeError(w, http.StatusConflict, "parental_control")
		return
	}
	if _, err := h.Accounts.UpdateUser(r.Context(), user.ID, accounts.UserChanges{UseSharedAddons: &body.UseSharedAddons}, nil); err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, addonPreferencesJSON{UseSharedAddons: body.UseSharedAddons, ParentalControl: user.Restricted(),
		PersonalAddons: h.Accounts.Settings().PersonalAddonsAllowed(user)})
}
