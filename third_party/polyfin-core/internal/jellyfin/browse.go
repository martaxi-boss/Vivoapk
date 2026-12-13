package jellyfin

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/loudness"
)

const defaultPageSize = 100

// slowListing is how long a listing of a folder may take before the log
// tells where its time went.
const slowListing = 5 * time.Second

func (h *Handler) browseRoutes(rt *router) {
	signedIn := func(method, pattern string, handler http.HandlerFunc) {
		rt.handle(method, pattern, h.authenticated(handler))
	}
	signedIn(http.MethodGet, "/UserViews", h.views)
	signedIn(http.MethodGet, "/Users/{userId}/Views", h.views)
	signedIn(http.MethodGet, "/Library/VirtualFolders", h.virtualFolders)
	signedIn(http.MethodGet, "/Items", h.items)
	signedIn(http.MethodGet, "/Users/{userId}/Items", h.items)
	signedIn(http.MethodGet, "/Items/Latest", h.latest)
	signedIn(http.MethodGet, "/Users/{userId}/Items/Latest", h.latest)
	signedIn(http.MethodGet, "/Items/{itemId}", h.item)
	signedIn(http.MethodGet, "/Users/{userId}/Items/{itemId}", h.item)
	signedIn(http.MethodGet, "/Items/{itemId}/Ancestors", h.ancestors)
	signedIn(http.MethodGet, "/Polyfin/Items/{itemId}/Versions", h.versionProgress)
	signedIn(http.MethodGet, "/Polyfin/Items/{itemId}/Badges", h.itemBadges)
	signedIn(http.MethodGet, "/Polyfin/UserViews", h.menuViews)
	signedIn(http.MethodGet, "/Polyfin/HomeRows", h.customRowsAnswer)
	signedIn(http.MethodPost, "/Polyfin/HomeRows/{rowId}/Seen", h.seenCustomRow)
	signedIn(http.MethodPost, "/Polyfin/HomeRows/{rowId}/Hidden", h.hideCustomRow)
	signedIn(http.MethodDelete, "/Polyfin/HomeRows/{rowId}/Hidden", h.hideCustomRow)
	signedIn(http.MethodGet, "/Polyfin/NameOrder", h.nameOrderPage)
	signedIn(http.MethodGet, "/Polyfin/NameOrder/Letters", h.nameOrderLetters)
	signedIn(http.MethodPost, "/Polyfin/Items/{itemId}/Versions/Search", h.searchVersions)
	signedIn(http.MethodGet, "/Polyfin/Items/{itemId}/Ratings", h.titleRatings)
	signedIn(http.MethodGet, "/Polyfin/Items/{itemId}/CollectionTypes", h.collectionTypes)
	signedIn(http.MethodGet, "/Polyfin/Items/Ratings", h.posterRatings)
	signedIn(http.MethodGet, "/Shows/{seriesId}/Seasons", h.seasons)
	signedIn(http.MethodGet, "/Shows/{seriesId}/Episodes", h.episodes)
	signedIn(http.MethodGet, "/Items/Filters", h.filters)
	signedIn(http.MethodGet, "/Items/Filters2", h.filters2)
	signedIn(http.MethodGet, "/Genres", h.genres)
	signedIn(http.MethodGet, "/Genres/{genreName}", h.genrePage)
	signedIn(http.MethodGet, "/Studios/{name}", h.studioPage)
	signedIn(http.MethodGet, "/Years/{year}", h.yearPage)
	// Jellyfin apps load images without credentials, or with a token in
	// the query string (see tokensInQuery).
	rt.handle(http.MethodGet, "/Items/{itemId}/Images/{imageType}", tokensInQuery(http.HandlerFunc(h.image)))
	rt.handle(http.MethodGet, "/Items/{itemId}/Images/{imageType}/{imageIndex}", tokensInQuery(http.HandlerFunc(h.image)))
}

// viewer is the user whose libraries a request browses: the caller, or the
// user an administrator names by userId. It first answers the binding
// errors b collected, so that they are reported together as Jellyfin does;
// unknown answers a user that does not exist.
func (h *Handler) viewer(w http.ResponseWriter, r *http.Request, b bindErrors, unknown func(http.ResponseWriter)) (accounts.User, bool) {
	id, set := b.userID(r)
	if len(b) > 0 {
		validationProblem(w, b)
		return accounts.User{}, false
	}
	return h.targetUser(w, r, id, set, unknown)
}

// unknownListingUser answers a listing for a user that does not exist.
func unknownListingUser(w http.ResponseWriter) {
	processingError(w, http.StatusNotFound)
}

// pathID binds an identifier taken from the route.
func (b bindErrors) pathID(r *http.Request, name string) accounts.ID {
	raw := r.PathValue(name)
	id, ok := parseGUID(raw)
	if !ok {
		b.add(name, notValid(raw))
	}
	return id
}

// userID binds the user a request acts for: the route's {userId}, or the
// userId parameter. The zero identifier counts as unset.
func (b bindErrors) userID(r *http.Request) (accounts.ID, bool) {
	if r.PathValue("userId") == "" {
		return b.guid(r, "userId")
	}
	id := b.pathID(r, "userId")
	return id, id != accounts.ID{}
}

// browseError answers a library failure: a missing item, or an addon that
// could not answer, which the log names with its catalog. A request the app
// abandoned failed for no one.
func (h *Handler) browseError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, library.ErrNotFound):
		notFoundProblem(w)
	case r.Context().Err() != nil:
	default:
		attrs := []any{"method", r.Method, "path", r.URL.Path}
		if failed, ok := errors.AsType[*library.AddonError](err); ok {
			attrs = append(attrs, "addon", failed.Addon)
			if failed.Catalog != "" {
				attrs = append(attrs, "catalog", failed.Catalog)
			}
		}
		h.Logger.Warn("Browsing failed", append(attrs, "error", err)...)
		processingError(w, http.StatusBadGateway)
	}
}

// dtos describes listed items, with what the user did with them. When the
// request asks for MediaSources or MediaStreams, movies and episodes carry
// what is known of their versions.
func (h *Handler) dtos(r *http.Request, user accounts.User, items []library.Item, fields fieldSet, keep func(library.Item) bool) ([]BaseItemDto, error) {
	if keep != nil {
		items = slices.DeleteFunc(slices.Clone(items), func(item library.Item) bool { return !keep(item) })
	}
	state, err := h.userState(r.Context(), user, items)
	if err != nil {
		return nil, err
	}
	return h.listDtos(r, user, items, fields, state), nil
}

// listingAtOnce bounds the items of a listing described at once when
// their versions are read (see versionFields). Each reads what is known
// of its versions in a few statements, one after the other: the home
// page's Next Up, 24 episodes, waited for them one item at a time. The
// bound leaves most of the database pool (10 connections) to the other
// rows of the same page, which run beside it.
const listingAtOnce = 4

// versionFields reports whether fields ask for what a movie's or an
// episode's known versions tell (see listDto): then each item reads them.
func versionFields(fields fieldSet) bool {
	for _, field := range []string{"MediaSources", "MediaStreams", "Chapters", "Path", "CanDownload", "Trickplay"} {
		if fields.has(field) {
			return true
		}
	}
	return false
}

// listDtos describes listed items, with what the user did with them in
// state, in their order. Items whose versions are read are described
// listingAtOnce at a time, once what their versions read from the
// database is read for them all (see library.Service.ListingAhead and
// analyzedAhead). A panic while describing one is raised again here, in
// the request, as it was when they were described one by one. Asked for
// DateCreated, the catalog titles tell the date Polyfin first saw them in
// their catalog (see withFirstSeen); asked for their trailers or extras
// counts, the titles tell those of their details (see addListedExtras).
func (h *Handler) listDtos(r *http.Request, user accounts.User, items []library.Item, fields fieldSet, state userState) []BaseItemDto {
	if fields.has("ChildCount") || fields.has("RecursiveItemCount") {
		// A series listed from its catalog counts its seasons and episodes
		// once Polyfin knows its description.
		items = h.Library.KnownContents(r.Context(), user, items)
	}
	if fields.has("DateCreated") {
		items = h.withFirstSeen(r.Context(), user, items)
	}
	result := make([]BaseItemDto, len(items))
	if len(items) < 2 || !versionFields(fields) {
		for i, item := range items {
			result[i] = h.listDto(r, user, item, fields, state)
		}
		h.addListedExtras(r.Context(), user, items, result, fields)
		return result
	}
	r = r.WithContext(h.analyzedAhead(h.Library.ListingAhead(r.Context(), user, items), user, items))
	var (
		group    errgroup.Group
		mu       sync.Mutex
		panicked any
	)
	group.SetLimit(listingAtOnce)
	for i, item := range items {
		group.Go(func() error {
			defer func() {
				if p := recover(); p != nil {
					mu.Lock()
					if panicked == nil {
						panicked = p
					}
					mu.Unlock()
				}
			}()
			result[i] = h.listDto(r, user, item, fields, state)
			return nil
		})
	}
	_ = group.Wait()
	if panicked != nil {
		panic(panicked)
	}
	h.addListedExtras(r.Context(), user, items, result, fields)
	return result
}

// addListedExtras gives the listed titles of dtos, described from items,
// the remote trailers and the counts of local trailers and special
// features their details give (see setExtraCounts), when fields ask for
// them: from the descriptions kept of them and the extras of the user's
// local folders, read for the whole listing at once (see
// library.Service.ExtrasOfListed). A listing asks no addon: the trailers
// of a title no description is kept of are those its listing tells.
func (h *Handler) addListedExtras(ctx context.Context, user accounts.User, items []library.Item, dtos []BaseItemDto, fields fieldSet) {
	counts := fields.has("LocalTrailerCount") || fields.has("SpecialFeatureCount")
	if !counts && !fields.has("RemoteTrailers") {
		return
	}
	extras, err := h.Library.ExtrasOfListed(iptv.CheckOnce(ctx), user, items, counts)
	if err != nil && ctx.Err() == nil {
		h.Logger.Warn("The extras of listed titles could not be counted", "error", err)
	}
	for i, item := range items {
		e, ok := extras[item.ID]
		if !ok {
			continue
		}
		dto := &dtos[i]
		if dto.RemoteTrailers != nil && e.Described {
			dto.RemoteTrailers = new(trailers(e.Trailers))
		}
		if dto.LocalTrailerCount != nil {
			*dto.LocalTrailerCount = e.LocalTrailers
		}
		if dto.SpecialFeatureCount != nil {
			*dto.SpecialFeatureCount = e.SpecialFeatures
		}
	}
}

// withFirstSeen is items, the catalog titles among them, movies, series
// and videos, telling the date Polyfin first saw them in a catalog of the
// user's libraries as their date added (see library.Service.FirstSeen and
// library.AddedOn), so that a title tells one date added in every
// listing and in its details. Those that tell one already, given by a
// listing sorted by date added or their IPTV source or local folder, keep
// it. It reads them in one statement, and changes a copy of items. When
// they cannot be read, items keep their dates.
func (h *Handler) withFirstSeen(ctx context.Context, user accounts.User, items []library.Item) []library.Item {
	if !slices.ContainsFunc(items, func(item library.Item) bool {
		return item.Added == nil && (item.Kind == library.KindMovie || item.Kind == library.KindSeries || item.Kind == library.KindVideo)
	}) {
		return items
	}
	dated := slices.Clone(items)
	if err := h.Library.FirstSeen(ctx, user, dated); err != nil {
		h.Logger.Debug("The dates titles were first seen could not be read", "error", err)
		return items
	}
	return dated
}

// sortListed sorts items as the request asks (see sortItems), a sort by
// DateCreated by the dates added the answer tells (see withFirstSeen), so
// that the dates a listing tells follow its order. It returns the sorted
// items, dated when the sort asked for it.
func (h *Handler) sortListed(r *http.Request, user accounts.User, items []library.Item, state userState) []library.Item {
	if slices.ContainsFunc(listQuery(r, "sortBy"), func(key string) bool { return strings.EqualFold(key, "DateCreated") }) {
		items = h.withFirstSeen(r.Context(), user, items)
	}
	sortItems(r, items, state)
	return items
}

// analyzedAhead reads, under ctx, the analyses of the versions known of
// items at once (see playback.Service.AnalyzedAhead), rather than one by
// one as each item's description asks for them, and returns the context
// to describe them under.
func (h *Handler) analyzedAhead(ctx context.Context, user accounts.User, items []library.Item) context.Context {
	if h.Playback == nil {
		return ctx
	}
	var versions []accounts.ID
	for _, item := range items {
		if !versioned(item.Kind) {
			continue
		}
		known, _ := h.Library.CachedVersions(ctx, user, item.ID)
		for _, version := range known {
			versions = append(versions, version.ID)
		}
	}
	return h.Playback.AnalyzedAhead(ctx, versions)
}

func (h *Handler) listDto(r *http.Request, user accounts.User, item library.Item, fields fieldSet, state userState) BaseItemDto {
	dto := h.commercialItemDto(r.Context(), user, item, fields, false, state)
	sources, streams := fields.has("MediaSources"), fields.has("MediaStreams")
	if sources || streams {
		h.addListedSources(r, user, &dto, item, fields)
	} else if dto.Chapters != nil && versioned(item.Kind) {
		// Only what is known: a listing never asks addons for streams.
		h.setChapters(r.Context(), &dto, h.cachedPlayable(r.Context(), user, item).versions, item.ID)
	}
	if path := fields.has("Path"); (path || fields.has("CanDownload")) &&
		versioned(item.Kind) {
		// Only what is known, as MediaSources in the same listing: a listing
		// never asks addons for streams.
		h.setDownload(r, user, &dto, item, h.cachedPlayable(r.Context(), user, item).versions, item.ID, path)
	} else if fields.has("CanDownload") && audioItem(item.Kind) && !sources && !streams {
		// As addMediaSources tells it when the listing asks for the item's
		// stream: from what is known.
		versions, _ := h.Library.CachedVersions(r.Context(), user, item.ID)
		h.setAudioDownload(r.Context(), user, &dto, versions)
	}
	if fields.has("Trickplay") && versioned(item.Kind) {
		dto.Trickplay = h.trickplayManifest(r.Context(), user, item, h.cachedPlayable(r.Context(), user, item).versions, item.ID)
	}
	return dto
}

// addListedSources gives a listed item the MediaSources and MediaStreams a
// listing asks for, from what is known (see addMediaSources).
func (h *Handler) addListedSources(r *http.Request, user accounts.User, dto *BaseItemDto, item library.Item, fields fieldSet) {
	h.addMediaSources(r, user, dto, item, item.ID, false)
	if !fields.has("MediaSources") {
		dto.MediaSources = nil
	}
	if !fields.has("MediaStreams") {
		dto.MediaStreams = nil
	}
}

// folderDtos describes libraries and ancestors, which Jellyfin always
// describes in full.
func (h *Handler) folderDtos(r *http.Request, user accounts.User, items []library.Item) ([]BaseItemDto, error) {
	state, err := h.userState(r.Context(), user, items)
	if err != nil {
		return nil, err
	}
	result := make([]BaseItemDto, 0, len(items))
	for _, item := range items {
		result = append(result, h.commercialItemDto(r.Context(), user, item, nil, true, state))
	}
	return result, nil
}

// viewDto describes one of Polyfin's own views: in full, as libraries are
// in their details and among the views, or, unless detail is set, as a
// listing by identifier describes it, as Jellyfin lists its views.
func (h *Handler) viewDto(r *http.Request, user accounts.User, item library.Item, fields fieldSet, detail bool) (BaseItemDto, error) {
	state, err := h.userState(r.Context(), user, []library.Item{item})
	if err != nil {
		return BaseItemDto{}, err
	}
	return h.commercialItemDto(r.Context(), user, item, fields, detail, state), nil
}

// paging binds startIndex and limit; a missing or negative limit is
// fallback. Jellyfin echoes startIndex as sent, even when negative.
func (b bindErrors) paging(r *http.Request, fallback int) (start, limit int) {
	start, _ = b.int32(r, "startIndex")
	limit, set := b.int32(r, "limit")
	if !set || limit < 0 {
		limit = fallback
	}
	return start, limit
}

// wholeListing reports whether a listing asks for no limit, as
// jellyfin-web's collection pages do: Jellyfin then lists every item.
// Polyfin lists up to library.WholeListing (see library.Service.Whole).
func wholeListing(r *http.Request) bool {
	return strings.TrimSpace(query(r, "limit")) == ""
}

// titlesThrough reports whether a listing asks for the titles under its
// folder, through the folders within it: Recursive, and types that are
// titles, not collections or folders. Streamyfin lists a collection so,
// for its movies, series and seasons, sorted as it asks; some apps list a
// library so, for its movies and series, a collection library included.
func titlesThrough(r *http.Request) bool {
	recursive, _ := boolQuery(r, "recursive")
	include := listQuery(r, "includeItemTypes")
	return recursive && len(include) > 0 && !slices.ContainsFunc(include, func(t string) bool {
		return strings.EqualFold(t, "BoxSet") || strings.EqualFold(t, "Folder") || strings.EqualFold(t, "CollectionFolder")
	})
}

// listingContext marks the context of a listing of a folder's children as
// the request narrows it. A recursive listing of titles lists a collection
// library's titles, those of its collections, as Jellyfin's are those
// within a library's folders. The item types it keeps narrow the catalogs
// a library or a collection reads, so that its pages and its total count
// only what the listing keeps: a listing of collections within an addon's
// collection, which lists titles, lists none, out of none (see
// library.WithKinds). The app opens the folder it lists (see
// library.WithOpening).
func listingContext(r *http.Request, keep func(library.Item) bool) context.Context {
	ctx := library.WithKinds(library.WithOpening(r.Context()), func(kind library.Kind) bool { return keep(library.Item{Kind: kind}) })
	if titlesThrough(r) {
		ctx = library.WithTitlesThrough(ctx)
	}
	return ctx
}

func (h *Handler) views(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	includeHidden, _ := b.bool(r, "includeHidden")
	user, ok := h.viewer(w, r, b, unknownListingUser)
	if !ok {
		return
	}
	items, err := h.userViews(r, user, includeHidden)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: items, TotalRecordCount: len(items)})
}

// userViews describes the views user sees, in the order apps list them:
// their libraries and Polyfin's Live TV, Replay, Playlists and Collections
// views, those they hide included when includeHidden is set.
func (h *Handler) userViews(r *http.Request, user accounts.User, includeHidden bool) ([]BaseItemDto, error) {
	items, err := h.serverOrderedViews(r, user)
	if err != nil {
		return nil, err
	}
	configuration, err := h.userConfiguration(r.Context(), user.ID)
	if err != nil {
		return nil, err
	}
	return arrangeViews(items, configuration, includeHidden), nil
}

// serverOrderedViews describes every view user sees, hidden ones included,
// in the server's order, before their own (see arrangeViews): their
// libraries in the order of Content › Libraries, then Polyfin's views.
func (h *Handler) serverOrderedViews(r *http.Request, user accounts.User) ([]BaseItemDto, error) {
	items, err := h.libraryViews(r, user)
	if err == nil {
		items, err = h.addLiveTvView(r, user, items)
	}
	if err == nil && !h.ChannelsOnly {
		items, err = h.addReplayView(r, user, items)
	}
	if err == nil && !h.ChannelsOnly {
		items, err = h.addPlaylistsView(r, user, items)
	}
	if err == nil {
		items, err = h.addCollectionsView(r, user, items)
	}
	if err == nil {
		items, err = h.addCustomRowViews(r, user, items)
	}
	if err == nil && h.ChannelsOnly && h.SubscriptionUser != nil && h.SubscriptionUser(user) {
		// Use the original view ordering mechanism for the commercial default.
		// Explicit user configuration is still applied by userViews afterwards.
		var ordered []string
		for _, kind := range []string{"livetv", "movies", "tvshows"} {
			for _, view := range items {
				if view.CollectionType == kind {
					ordered = append(ordered, view.Id)
				}
			}
		}
		items = arrangeViews(items, UserConfiguration{OrderedViews: ordered}, true)
	}
	return items, err
}

// MenuView is one of the views /UserViews lists, by its Id there, with
// whether the web player's menus leave it out: its top bar, the bar's More
// menu and its side menu (see addons.Library.HideInMenus). Polyfin's
// jellyfin-web script hides the links to the views so marked; the views
// keep their home screen rows, and other apps list them all. Catalog marks
// a library that lists an addon's catalog whose titles Polyfin does not
// store (see library.Service.CatalogLibraries): its home row holds the
// catalog's first titles rather than recent additions, so the script opens
// it from the row's title on the user's chosen screen, not on Suggestions.
type MenuView struct {
	Id          string
	HideInMenus bool
	Catalog     bool
}

// menuViews answers /Polyfin/UserViews: the views /UserViews lists the
// caller, in the same order, each with whether the web player's menus
// leave it out and whether it lists an addon's catalog. Polyfin's own Live
// TV, Replay, Playlists and Collections views never are either.
func (h *Handler) menuViews(w http.ResponseWriter, r *http.Request) {
	user := callerFrom(r.Context()).User
	views, err := h.userViews(r, user, false)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	hidden, err := h.Library.HiddenInMenus(r.Context(), user)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	catalogs, err := h.Library.CatalogLibraries(r.Context(), user)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	items := make([]MenuView, 0, len(views))
	for _, view := range views {
		is := func(id accounts.ID) bool { return id.String() == view.Id }
		items = append(items, MenuView{Id: view.Id, HideInMenus: slices.ContainsFunc(hidden, is), Catalog: slices.ContainsFunc(catalogs, is)})
	}
	writeJSON(w, http.StatusOK, struct{ Items []MenuView }{items})
}

// libraryViews describes the libraries user sees, in the order apps list
// them.
func (h *Handler) libraryViews(r *http.Request, user accounts.User) ([]BaseItemDto, error) {
	libraries, err := h.Library.Libraries(r.Context(), user)
	if err != nil {
		return nil, err
	}
	return h.folderDtos(r, user, libraries)
}

// virtualFolders describes the caller's libraries as Jellyfin's library
// settings do. Jellyfin keeps them to administrators and refuses anyone
// else with an empty 403, as it does for every endpoint it restricts by
// policy. Libraries are addon catalogs: they have no paths, and nothing
// scans them, so they are always idle. A music library tells whether its
// songs' loudness is measured (see loudness.Measures); a local folder's
// library, whether its files get scrubbing thumbnails (Settings.Trickplay),
// as the task Make thumbnails makes them.
func (h *Handler) virtualFolders(w http.ResponseWriter, r *http.Request) {
	user := callerFrom(r.Context()).User
	if !user.IsAdministrator {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	libraries, err := h.Library.Libraries(r.Context(), user)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	views, err := h.folderDtos(r, user, libraries)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	settings := h.Accounts.Settings()
	folders := make([]VirtualFolderInfo, 0, len(views))
	for i, view := range views {
		folder := VirtualFolderInfo{
			Name:           view.Name,
			Locations:      []string{},
			CollectionType: view.CollectionType,
			LibraryOptions: newLibraryOptions(),
			ItemId:         view.Id,
			RefreshStatus:  "Idle",
		}
		if view.CollectionType == "music" {
			folder.LibraryOptions.EnableLUFSScan = loudness.Measures(settings, !libraries[i].LocalFolder)
		}
		if libraries[i].LocalFolder && view.CollectionType != "music" && view.CollectionType != "books" {
			folder.LibraryOptions.EnableTrickplayImageExtraction = settings.Trickplay
		}
		// Jellyfin names the library itself as the holder of its image,
		// and nothing when it has none.
		if view.ImageTags["Primary"] != "" {
			folder.PrimaryImageItemId = view.Id
		}
		folders = append(folders, folder)
	}
	writeJSON(w, http.StatusOK, folders)
}

// items lists a folder's children, the titles of a genre, studio or year,
// the results of a search, or items by identifier, theirs or another
// service's.
func (h *Handler) items(w http.ResponseWriter, r *http.Request) {
	begun := time.Now()
	b := bindErrors{}
	start, limit := b.paging(r, defaultPageSize)
	parent, hasParent := b.guid(r, "parentId")
	var categories programQuery
	readCategories(b, r, &categories)
	rating := ratingFilterOf(b, r)
	r = r.WithContext(library.WithRatingFilter(r.Context(), rating))
	user, ok := h.viewer(w, r, b, unknownListingUser)
	if !ok {
		return
	}
	if hasParent && h.hiddenLibrary(w, r, user, parent) {
		return
	}
	names, valid := nameFilterOf(r)
	if !valid {
		processingError(w, http.StatusBadRequest)
		return
	}
	fields := requestedFields(r)
	keep := itemTypeFilter(r)

	// Titles by the identifiers other services give them (see
	// providerids.go), across the user's reach.
	if values, asked := providerValues(r, b); asked {
		if len(b) > 0 {
			validationProblem(w, b)
			return
		}
		h.providerListing(w, r, user, values, fields, keep, start, limit)
		return
	}

	if ids := listQuery(r, "ids"); len(ids) > 0 {
		var wanted []accounts.ID
		for _, raw := range ids {
			if id, ok := parseGUID(raw); ok {
				wanted = append(wanted, id)
			}
		}
		found, err := h.Library.Items(r.Context(), user, wanted)
		known := make(map[accounts.ID]bool, len(found))
		for _, item := range found {
			known[item.ID] = true
		}
		if err == nil {
			found, err = h.Library.RatingFiltered(r.Context(), user, found)
		}
		var items, others []BaseItemDto
		if err == nil {
			items, err = h.dtos(r, user, found, fields, keep)
		}
		if err == nil {
			others, err = h.unknownByIdentifier(r, user, slices.DeleteFunc(wanted, func(id accounts.ID) bool { return known[id] }), fields)
		}
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		items = append(items, slices.DeleteFunc(others, func(dto BaseItemDto) bool { return !dtoTypeFilter(r)(dto) })...)
		writeJSON(w, http.StatusOK, QueryResult{Items: items, TotalRecordCount: len(items)})
		return
	}
	if term := strings.TrimSpace(query(r, "searchTerm")); term != "" {
		// What the user's music addons find comes after the titles, then
		// the channels and programmes of their Live TV; all are asked at
		// once.
		var music, live []library.Item
		var musicErr, liveErr error
		var searches sync.WaitGroup
		if kinds := musicSearchKinds(keep); len(kinds) > 0 {
			searches.Go(func() {
				defer recoverInto(h.Logger, &musicErr, "A music search ended on a panic")
				music, musicErr = h.Library.SearchMusic(r.Context(), user, term, kinds, max(start, 0)+limit)
			})
		}
		searches.Go(func() {
			defer recoverInto(h.Logger, &liveErr, "A Live TV search ended on a panic")
			live, liveErr = h.searchLiveTv(r, user, term, keep, categories, max(start, 0)+limit)
		})
		found, err := h.Library.Search(r.Context(), user, term, searchKinds(keep), max(start, 0)+limit)
		searches.Wait()
		if err == nil {
			found, err = append(found, music...), musicErr
		}
		if err == nil {
			found, err = append(found, live...), liveErr
		}
		// A search in plain words comes first as the collection it stands
		// for, across the user's libraries.
		if err == nil && !hasParent && keep(library.Item{Kind: library.KindCollection}) {
			var plain library.Item
			var understood bool
			if plain, understood, err = h.Library.PlainSearch(r.Context(), user, term); understood {
				found = append([]library.Item{plain}, found...)
			}
		}
		if err == nil {
			found, err = h.Library.RatingFiltered(r.Context(), user, found)
		}
		if err != nil {
			h.browseError(w, r, err)
			return
		}
		items, err := h.dtos(r, user, found, fields, keep)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		h.addCurrentPrograms(r, user, items, fields)
		h.addTimers(r.Context(), items)
		lists, err := h.searchPlaylists(r, user, term, parent, hasParent)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		items = append(items, lists...)
		writeJSON(w, http.StatusOK, pageOf(items, start, limit, len(items)))
		return
	}
	if people := listQuery(r, "personIds"); len(people) > 0 {
		var ids []accounts.ID
		for _, raw := range people {
			if id, ok := parseGUID(raw); ok {
				ids = append(ids, id)
			}
		}
		h.personListing(w, r, user, ids, start, limit)
		return
	}
	if hasParent && parent == rootFolderID {
		h.rootChildren(w, r, user, start, limit)
		return
	}
	if h.playlistListing(w, r, user, parent, hasParent, start, limit) {
		return
	}
	if h.musicListing(w, r, user, parent, hasParent, start, limit) {
		return
	}
	if h.collectionListing(w, r, user, parent, hasParent, start, limit) {
		return
	}
	if h.channelListing(w, r, user, parent, hasParent, start, limit) {
		return
	}
	if h.recordingListing(w, r, user, parent, hasParent, start, limit) {
		return
	}
	if filter, ok := stateFilterOf(r); ok {
		if !hasParent || !h.commercialStateListing(w, r, user, filter, parent, start, limit) {
			h.stateListing(w, r, user, filter, parent, hasParent, start, limit)
		}
		return
	}
	if !hasParent {
		if names.requested() {
			h.narrowedListing(w, r, user, names, start, limit)
			return
		}
		// Other listings without a folder are whole-server listings,
		// which remote catalogs cannot answer: some are answered from the
		// user's libraries (see parentlessListing), the others with none.
		if !h.parentlessListing(w, r, user, stateFilter{}, start, limit) {
			writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, StartIndex: start})
		}
		return
	}
	genre, ok := h.genreFilter(r, user, parent)
	if !ok {
		// Genres or tags its catalog does not offer narrow a library's
		// first titles by their own genres or tags (see titleGenreListing
		// and titleTagListing).
		if names.genresOnly() && h.titleGenreListing(w, r, user, parent, names, fields, keep, start, limit) {
			return
		}
		if names.tagsOnly() && h.titleTagListing(w, r, user, parent, names, fields, keep, start, limit) {
			return
		}
		// The library cannot be narrowed to the requested genre, studio,
		// tag or year.
		writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, StartIndex: start})
		return
	}
	// The episodes under a series or a library, through their seasons and
	// series.
	if h.episodeListing(w, r, user, parent, genre, fields, keep, start, limit) {
		return
	}
	// A library's series by their episodes, and its titles at random, are
	// sorted among more than a page.
	if key, ok := episodeOrder(r); ok && h.episodeOrderListing(w, r, user, parent, key, genre, fields, keep, start, limit) {
		return
	}
	if randomOrder(r) && h.randomLibraryListing(w, r, user, parent, genre, fields, keep, start, limit) {
		return
	}
	// A library whose titles Polyfin stores is sorted whole, by the keys
	// of jellyfin-web's Sort menu (see storedListing); an addon's, over
	// the titles read of its catalog (see catalogListing).
	if sort, ok := storedSortOf(r); ok && (h.storedListing(w, r, user, parent, genre, rating, sort, fields, keep, start, limit) ||
		h.catalogListing(w, r, user, parent, genre, rating, sort, fields, keep, start, limit)) {
		return
	}
	if commercialStateSorted(r) {
		whole := limit
		if wholeListing(r) {
			whole = library.WholeListing
		}
		if h.commercialStateListing(w, r, user, stateFilter{}, parent, start, whole) {
			return
		}
	}
	asked := time.Now()
	ctx := listingContext(r, keep)
	var page library.Page
	var err error
	if wholeListing(r) {
		page, err = h.Library.Whole(ctx, user, parent, max(start, 0), limit, genre)
	} else {
		page, err = h.Library.Children(ctx, user, parent, max(start, 0), limit, genre)
	}
	read := time.Since(asked)
	// A collection the user may see none of the titles of is missing to
	// them (see library.ErrHidden), as one made by users is.
	if errors.Is(err, library.ErrHidden) {
		notFoundProblem(w)
		return
	}
	if errors.Is(err, library.ErrNotFound) && h.customRowListing(w, r, user, parent, start, limit) {
		return
	}
	if errors.Is(err, library.ErrNotFound) {
		// Jellyfin refuses to list a folder it does not know.
		processingError(w, http.StatusBadRequest)
		return
	}
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	// Titles listed whole are sorted as asked, as Jellyfin sorts them: a
	// saga's movies by premiere date. A listing in pages of an addon's
	// catalogs keeps their order, which pages sorted one by one would mix
	// up, and a smart list the sort it was given, whatever the app asks.
	if titlesThrough(r) && start <= 0 && !page.More && len(page.Items) == page.Total &&
		len(listQuery(r, "sortBy")) > 0 && !h.smartList(r, user, parent) {
		state, err := h.userState(r.Context(), user, page.Items)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		page.Items = h.sortListed(r, user, page.Items, state)
	}
	items, err := h.dtos(r, user, page.Items, fields, keep)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	if took := time.Since(begun); took > slowListing {
		h.Logger.Info("A listing was slow", "folder", parent, "whole", wholeListing(r), "items", len(items),
			"checked", asked.Sub(begun).Round(time.Millisecond), "read", read.Round(time.Millisecond),
			"described", (took - read - asked.Sub(begun)).Round(time.Millisecond))
	}
	if page.Partial {
		// For Silo's apps, which show a library's count only when it is
		// exact (see package silo): Jellyfin apps ignore the header.
		w.Header().Set(partialTotalHeader, "true")
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: items, TotalRecordCount: page.Total, StartIndex: start})
}

// partialTotalHeader marks a listing whose TotalRecordCount counts only
// the titles read so far of a catalog that may list more (see
// library.Page.Partial).
const partialTotalHeader = "X-Polyfin-Partial-Total"

// hiddenLibrary answers a listing of one of the server's libraries the
// user does not see as Jellyfin answers one of a folder the user may not
// access: 401, naming them both. It reports whether it answered.
func (h *Handler) hiddenLibrary(w http.ResponseWriter, r *http.Request, user accounts.User, parent accounts.ID) bool {
	if !slices.Contains(user.HiddenLibraries, parent) {
		return false
	}
	libraries, err := h.Library.ServerLibraries(r.Context())
	if err != nil {
		h.internalError(w, r, err)
		return true
	}
	i := slices.IndexFunc(libraries, func(l library.ServerLibrary) bool { return l.ID == parent })
	if i < 0 {
		return false
	}
	writeJSON(w, http.StatusUnauthorized, user.Name+" is not permitted to access Library "+libraries[i].Name+".")
	return true
}

// smartList reports whether parent is a smart list the user sees, which
// keeps the order it was given. A failure to tell counts as none.
func (h *Handler) smartList(r *http.Request, user accounts.User, parent accounts.ID) bool {
	smart, err := h.Library.IsSmartList(r.Context(), user, parent)
	return err == nil && smart
}

// genreFilter returns the genre option of a library's catalog a listing is
// narrowed to, given by genre, studio or year (see nameFilter). ok is false
// when the listing asks for one the catalog does not offer.
func (h *Handler) genreFilter(r *http.Request, user accounts.User, parent accounts.ID) (string, bool) {
	names, valid := nameFilterOf(r)
	if !valid {
		return "", false
	}
	if !names.requested() {
		return "", true
	}
	options, err := h.Library.Genres(r.Context(), user, parent)
	if err != nil {
		return "", false
	}
	i := slices.IndexFunc(options, names.matches)
	if i < 0 {
		return "", false
	}
	return options[i], true
}

func pageOf(items []BaseItemDto, start, limit, total int) QueryResult {
	from := max(start, 0)
	if from >= len(items) {
		return QueryResult{Items: []BaseItemDto{}, TotalRecordCount: total, StartIndex: start}
	}
	return QueryResult{Items: items[from:min(from+limit, len(items))], TotalRecordCount: total, StartIndex: start}
}

// searchKinds lists the title kinds a search can return given the request's
// type filters.
func searchKinds(keep func(library.Item) bool) []library.Kind {
	var kinds []library.Kind
	for _, kind := range []library.Kind{library.KindMovie, library.KindSeries, library.KindVideo, library.KindFolder} {
		if keep(library.Item{Kind: kind}) {
			kinds = append(kinds, kind)
		}
	}
	return kinds
}

func (h *Handler) latest(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	limit, limited := b.int32(r, "limit")
	if !limited || limit < 0 {
		limit = 20
	}
	parent, hasParent := b.guid(r, "parentId")
	user, ok := h.viewer(w, r, b, unknownListingUser)
	if !ok {
		return
	}
	if limit == 0 {
		writeJSON(w, http.StatusOK, []BaseItemDto{})
		return
	}
	configuration, err := h.userConfiguration(r.Context(), user.ID)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	var items []library.Item
	// lists are the libraries' latest, for a listing without a library.
	var lists [][]library.Item
	if !hasParent {
		// Without a library, the latest of each in turn (see
		// latestAcross); without types, titles only, as Jellyfin leaves
		// folders out then.
		keep := itemTypeFilter(r)
		if len(listQuery(r, "includeItemTypes")) == 0 {
			keep = func(item library.Item) bool { return titleKind(item.Kind) }
		}
		if lists, err = h.latestAcross(r.Context(), user, configuration.LatestItemsExcludes, keep, limit); err != nil {
			h.browseError(w, r, err)
			return
		}
		items = slices.Concat(lists...)
	} else if folder, err := h.Library.MusicFolder(r.Context(), user, parent); err != nil {
		h.internalError(w, r, err)
		return
	} else if folder {
		// Jellyfin groups the latest songs by album, whatever the types
		// asked for: a music library's latest are its albums, in its row's
		// order, else its row's items.
		items, err = h.Library.Music(r.Context(), user, library.MusicQuery{Parent: parent, Kinds: []library.Kind{library.KindAlbum}, Recursive: true, Shallow: true})
		if err == nil && len(items) == 0 {
			items, err = h.Library.Music(r.Context(), user, library.MusicQuery{Parent: parent})
		}
		if err != nil {
			h.browseError(w, r, err)
			return
		}
		items = items[:min(len(items), limit)]
	} else {
		page, err := h.Library.Latest(r.Context(), user, parent, limit)
		if errors.Is(err, library.ErrNotFound) && h.customRowLatest(w, r, user, parent, limit) {
			return
		}
		if errors.Is(err, library.ErrNotFound) {
			writeJSON(w, http.StatusOK, []BaseItemDto{})
			return
		}
		if err != nil {
			h.browseError(w, r, err)
			return
		}
		keep := itemTypeFilter(r)
		items = slices.DeleteFunc(slices.Clone(page.Items), func(item library.Item) bool { return !keep(item) })
	}
	state, err := h.userState(r.Context(), user, items)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	// Like Jellyfin, a user who hides played titles among the latest (a new
	// user does) only sees the unplayed ones, unless isPlayed asks.
	played, explicit := boolQuery(r, "isPlayed")
	if !explicit && configuration.HidePlayedInLatest {
		played, explicit = false, true
	}
	if explicit {
		items = slices.DeleteFunc(items, func(item library.Item) bool { return state.of(item).Played != played })
		for i := range lists {
			lists[i] = slices.DeleteFunc(lists[i], func(item library.Item) bool { return state.of(item).Played != played })
		}
	}
	if !hasParent {
		items = distinct(interleaved(lists))
	}
	items = items[:min(len(items), limit)]
	writeJSON(w, http.StatusOK, h.listDtos(r, user, items, requestedFields(r), state))
	h.listRowAhead(r.Context(), user, items)
}

func (h *Handler) item(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	id := b.pathID(r, "itemId")
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	// An app opening an item asks an IPTV title's details (see
	// iptv.Opening): listings never do.
	item, err := h.Library.Item(iptv.Opening(r.Context()), user, id)
	if errors.Is(err, library.ErrNotFound) {
		// A plain video matched since, as by Identify, is reopened by its
		// identifier: it answers the title it became, as Jellyfin keeps an
		// item identified again (see library.MatchedPlain).
		if matched, matchErr := h.Library.MatchedPlain(r.Context(), user, id); matchErr == nil {
			item, err, id = matched, nil, matched.ID
		} else if !errors.Is(matchErr, library.ErrNotFound) {
			err = matchErr
		}
	}
	if err == nil && (item.Kind == library.KindMovie || item.Kind == library.KindSeries || item.Kind == library.KindSeason ||
		item.Kind == library.KindEpisode) || errors.Is(err, library.ErrNotFound) {
		// So is a title a local folder's files were matched to before
		// Identify relinked them, while the folder holds it no more, and
		// an IPTV title that became a version of another, which its source
		// describes no more (see library.RelinkedTitle).
		if relinked, relinkErr := h.Library.RelinkedTitle(iptv.Opening(r.Context()), user, id); relinkErr == nil {
			item, err, id = relinked, nil, relinked.ID
		} else if !errors.Is(relinkErr, library.ErrNotFound) {
			err = relinkErr
		}
	}
	if errors.Is(err, library.ErrNotFound) {
		// Apps open a version as an item by its media source id.
		item, err = h.title(r.Context(), user, id)
	}
	if errors.Is(err, library.ErrNotFound) {
		// What Polyfin makes itself: playlists, collections, its views,
		// recordings and rows' folders.
		dto, found, ownErr := h.ownItem(r, user, id, requestedFields(r), true)
		if ownErr != nil {
			h.internalError(w, r, ownErr)
			return
		}
		if found {
			writeJSON(w, http.StatusOK, dto)
			return
		}
	}
	// A genre or studio a title links to (see names.go).
	if errors.Is(err, library.ErrNotFound) && h.describeNamed(w, r, user, id) {
		return
	}
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	if item.Kind == library.KindPerson {
		h.writePerson(w, r, user, item)
		return
	}
	if item.Kind == library.KindRecording {
		dto, found, err := h.recordingDescription(r, user, item.ID, requestedFields(r), true)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		if found {
			writeJSON(w, http.StatusOK, dto)
			return
		}
	}
	if track, ok := lyricsTrack(item); ok && !item.Lyrics {
		// A song's details tell whether it has lyrics, which apps show
		// a button for: a song never looked up is, for a moment at most.
		_, _ = h.Lyrics.Lyrics(r.Context(), track, detailsWait)
	}
	// A movie's or series' page waits a moment for its credits from TMDB,
	// which then make its people and a movie's length when its addon
	// gives none.
	if h.Library.AwaitTitleCredits(r.Context(), item) {
		if again, err := h.Library.Item(r.Context(), user, item.ID); err == nil {
			item = again
		}
	}
	// A series' or season's page waits a moment for the lengths TMDB
	// gives its episodes whose addon gives none, which the episodes listed
	// next show.
	h.Library.AwaitEpisodeLengths(r.Context(), user, item)
	state, err := h.userState(r.Context(), user, []library.Item{item})
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	// The cast shows the photos Polyfin keeps of the people the title
	// gives none of, and has those without one looked up on TMDB.
	item.People = h.Library.CastPhotos(r.Context(), user, item.People)
	// A catalog title tells the date added its listings tell.
	item = h.withFirstSeen(r.Context(), user, []library.Item{item})[0]
	dto := h.commercialItemDto(r.Context(), user, item, requestedFields(r), true, state)
	h.addTasteTagline(r.Context(), user, &dto, item)
	h.addMediaSources(r, user, &dto, item, id, true)
	h.setExtraCounts(r, user, &dto, item)
	if item.Kind == library.KindChannel {
		dtos := []BaseItemDto{dto}
		h.addCurrentPrograms(r, user, dtos, nil)
		dto = dtos[0]
	}
	if item.Kind == library.KindProgram {
		dtos := []BaseItemDto{dto}
		h.addTimers(r.Context(), dtos)
		dto = dtos[0]
	}
	writeJSON(w, http.StatusOK, dto)
}

// ownItem describes what Polyfin makes itself, which the library does not
// hold: a playlist or the Playlists view, a collection or the Collections
// view, the Live TV view, the root folder, a recording or the recordings
// folder, a row's folder. It describes it in its details or, unless
// detail is set, as a listing does, and reports whether id named one the
// user sees.
func (h *Handler) ownItem(r *http.Request, user accounts.User, id accounts.ID, fields fieldSet, detail bool) (BaseItemDto, bool, error) {
	for _, describe := range []func() (BaseItemDto, bool, error){
		func() (BaseItemDto, bool, error) { return h.playlistDescription(r, user, id, fields, detail) },
		func() (BaseItemDto, bool, error) { return h.collectionDescription(r, user, id, fields, detail) },
		func() (BaseItemDto, bool, error) {
			if id != liveTvViewID {
				return BaseItemDto{}, false, nil
			}
			return h.liveTvViewDescription(r, user, fields, detail)
		},
		func() (BaseItemDto, bool, error) {
			if id != rootFolderID {
				return BaseItemDto{}, false, nil
			}
			dto, err := h.rootFolderDto(r, user, fields, detail)
			return dto, err == nil, err
		},
		func() (BaseItemDto, bool, error) { return h.recordingDescription(r, user, id, fields, detail) },
		func() (BaseItemDto, bool, error) { return h.customRowDescription(r, user, id) },
	} {
		if dto, found, err := describe(); err != nil || found {
			return dto, found, err
		}
	}
	return BaseItemDto{}, false, nil
}

// unknownByIdentifier describes, as a listing by identifier does, the
// identifiers among ids that the library holds no item of, as item
// resolves them: a plain video matched since, a version (as its title,
// under the version's identifier, as details describe it), what Polyfin
// makes itself (see ownItem), a genre or a studio. Those that name none
// the user sees are left out.
func (h *Handler) unknownByIdentifier(r *http.Request, user accounts.User, ids []accounts.ID, fields fieldSet) ([]BaseItemDto, error) {
	var result []BaseItemDto
	for _, id := range ids {
		item, err := h.Library.MatchedPlain(r.Context(), user, id)
		if errors.Is(err, library.ErrNotFound) {
			item, err = h.title(r.Context(), user, id)
		}
		if err == nil && item.Kind != library.KindRecording {
			dtos, err := h.dtos(r, user, []library.Item{item}, fields, nil)
			if err != nil {
				return nil, err
			}
			dtos[0].Id = id.String()
			result = append(result, dtos[0])
			continue
		}
		if err != nil && !errors.Is(err, library.ErrNotFound) {
			return nil, err
		}
		dto, found, err := h.ownItem(r, user, id, fields, false)
		if err != nil {
			return nil, err
		}
		if found {
			result = append(result, dto)
			continue
		}
		named, found, err := h.namedByID(r.Context(), user, id.String())
		if err != nil {
			return nil, err
		}
		if found {
			result = append(result, h.namedListDto(NameGuidPair{Name: named.name, Id: id.String()}, named.kind))
		}
	}
	return result, nil
}

func (h *Handler) ancestors(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	id := b.pathID(r, "itemId")
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	if owner, isVersion := h.Library.VersionOwner(id); isVersion {
		// A version opened as an item sits where its title does.
		id = owner
	}
	folders, err := h.Library.Ancestors(r.Context(), user, id)
	if errors.Is(err, library.ErrNotFound) && (h.collectionAncestors(w, r, user, id) || h.playlistAncestors(w, r, user, id) ||
		h.customRowAncestors(w, r, user, id)) {
		return
	}
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	items, err := h.folderDtos(r, user, folders)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) seasons(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	id := b.pathID(r, "seriesId")
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	seasons, err := h.Library.Seasons(r.Context(), user, id)
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	items, err := h.dtos(r, user, seasons, requestedFields(r), nil)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: items, TotalRecordCount: len(items)})
}

func (h *Handler) episodes(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	id := b.pathID(r, "seriesId")
	seasonID, hasSeasonID := b.guid(r, "seasonId")
	number, hasNumber := b.int32(r, "season")
	startItem, hasStartItem := b.guid(r, "startItemId")
	start, limit := b.paging(r, -1)
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	var season *accounts.ID
	if hasSeasonID {
		season = &seasonID
	}
	episodes, err := h.Library.Episodes(r.Context(), user, id, season)
	switch {
	case errors.Is(err, library.ErrNotFound):
		writeJSON(w, http.StatusNotFound, "Series not found")
		return
	case errors.Is(err, library.ErrSeasonNotFound):
		writeJSON(w, http.StatusNotFound, "No season exists with Id "+hyphenated(seasonID))
		return
	case err != nil:
		h.browseError(w, r, err)
		return
	}
	if hasNumber && !hasSeasonID {
		episodes = slices.DeleteFunc(episodes, func(item library.Item) bool { return item.ShownPlace().Season != number })
	}
	// jellyfin-web plays an episode with the episodes from it on, which it
	// asks starting at the episode, or at the version the user picked: a
	// version stands for its episode, as in Jellyfin. The list is empty
	// when the start item is not in it.
	if hasStartItem {
		if owner, ok := h.Library.VersionOwner(startItem); ok {
			startItem = owner
		}
		at := slices.IndexFunc(episodes, func(item library.Item) bool { return item.ID == startItem })
		if at < 0 {
			at = len(episodes)
		}
		episodes = episodes[at:]
	}
	items, err := h.dtos(r, user, episodes, requestedFields(r), nil)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	if limit < 0 {
		limit = len(items)
	}
	writeJSON(w, http.StatusOK, pageOf(items, start, limit, len(items)))
}

// libraryGenres returns the genres a library's catalog offers, with the
// user and the folder asked, zero for none; a library whose catalog
// offers none has those of its first titles (see titleGenres). Other
// folders have none, Polyfin's own among them; a folder that does not
// exist is refused, as Jellyfin does.
func (h *Handler) libraryGenres(w http.ResponseWriter, r *http.Request) ([]string, accounts.User, accounts.ID, bool) {
	b := bindErrors{}
	id, hasParent := b.guid(r, "parentId")
	user, ok := h.viewer(w, r, b, unknownListingUser)
	if !ok || !hasParent {
		return nil, user, accounts.ID{}, ok
	}
	genres, err := h.Library.Genres(r.Context(), user, id)
	if errors.Is(err, library.ErrNotFound) {
		if _, err := h.Library.Item(r.Context(), user, id); err == nil {
			return nil, user, id, true
		}
		exists, err := h.ownItemExists(r.Context(), user, id)
		if err != nil {
			h.internalError(w, r, err)
			return nil, user, id, false
		}
		if exists {
			return nil, user, id, true
		}
		processingError(w, http.StatusBadRequest)
		return nil, user, id, false
	}
	if err == nil && len(genres) == 0 {
		if genres, err = h.titleGenres(r, user, id); err != nil {
			h.browseError(w, r, err)
			return nil, user, id, false
		}
	}
	if err != nil {
		h.internalError(w, r, err)
		return nil, user, id, false
	}
	return genres, user, id, true
}

// CatalogGenres returns the genres a library's catalog offers, as
// /Items/Filters lists them, and none for another folder: what Silo's
// filter sheet offers, without reading the library's titles.
func (h *Handler) CatalogGenres(ctx context.Context, user accounts.User, libraryID accounts.ID) ([]string, error) {
	genres, err := h.Library.Genres(ctx, user, libraryID)
	if errors.Is(err, library.ErrNotFound) {
		return nil, nil
	}
	return genres, err
}

// filters lists the genres a library's catalog offers, the tags of its
// first titles (see titleTags), and the official ratings of the titles the
// user sees in the folder, among the first ones listed (scanLimit), as
// the rating filter judges them (see library.Service.OfficialRatings).
func (h *Handler) filters(w http.ResponseWriter, r *http.Request) {
	genres, user, parent, ok := h.libraryGenres(w, r)
	if !ok {
		return
	}
	ratings, err := h.officialRatings(r, user, parent)
	var tags []string
	if err == nil {
		tags, err = h.titleTags(r, user, parent)
	}
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]any{
		"Genres":          toAny(nonNil(genres)),
		"Tags":            toAny(tags),
		"OfficialRatings": toAny(ratings),
		"Years":           {},
	})
}

// officialRatings lists the official ratings of the children of parent
// the request's item types keep, among the first scanLimit, as the user
// sees them. A folder that is not one of the library's has none.
func (h *Handler) officialRatings(r *http.Request, user accounts.User, parent accounts.ID) ([]string, error) {
	if parent == (accounts.ID{}) {
		return []string{}, nil
	}
	keep := itemTypeFilter(r)
	ctx := listingContext(r, keep)
	var titles []library.Item
	for offset := 0; offset < scanLimit; {
		page, err := h.Library.Children(ctx, user, parent, offset, defaultPageSize, "")
		if errors.Is(err, library.ErrNotFound) {
			return []string{}, nil
		}
		if err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			if keep(item) {
				titles = append(titles, item)
			}
		}
		offset += len(page.Items)
		if !page.More || len(page.Items) == 0 {
			break
		}
	}
	return h.Library.OfficialRatings(r.Context(), user, titles)
}

func toAny(values []string) []any {
	result := make([]any, len(values))
	for i, value := range values {
		result[i] = value
	}
	return result
}

func (h *Handler) filters2(w http.ResponseWriter, r *http.Request) {
	genres, user, parent, ok := h.libraryGenres(w, r)
	if !ok {
		return
	}
	tags, err := h.titleTags(r, user, parent)
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"Genres":            h.namedPairs(user.ID, genreNamed, genres),
		"Tags":              tags,
		"AudioLanguages":    []NameValuePair{},
		"SubtitleLanguages": []NameValuePair{},
	})
}

func (h *Handler) genres(w http.ResponseWriter, r *http.Request) {
	genres, user, _, ok := h.libraryGenres(w, r)
	if !ok {
		return
	}
	items := make([]BaseItemDto, 0, len(genres))
	for _, genre := range h.namedPairs(user.ID, genreNamed, genres) {
		items = append(items, h.namedListDto(genre, genreNamed))
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: items, TotalRecordCount: len(items), StartIndex: 0})
}

// namedListDto describes a genre or a studio as listings do.
func (h *Handler) namedListDto(named NameGuidPair, kind namedKind) BaseItemDto {
	return BaseItemDto{
		Name:              named.Name,
		ServerId:          h.ServerID,
		Id:                named.Id,
		Type:              kind.itemType,
		IsFolder:          false,
		ImageTags:         map[string]string{},
		BackdropImageTags: []string{},
		ImageBlurHashes:   map[string]map[string]string{},
		LocationType:      "FileSystem",
		MediaType:         "Unknown",
		UserData:          UserItemData{Key: named.Name, ItemId: named.Id},
	}
}
