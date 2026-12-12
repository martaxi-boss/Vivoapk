package jellyfin

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/hls"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
	"github.com/moodiness/polyfin/internal/plays"
)

// liveTvViewID identifies the Live TV view, the same on every server.
var liveTvViewID, _ = accounts.ParseID(nameID("view", "livetv"))

// guideDays is how far the guide reaches, Jellyfin's default.
const guideDays = 7

// recommendedReach is the fewest programmes airing now Jellyfin reads for
// its recommended ones, of which it counts those it read: 200, or four
// times the limit (see programs).
const recommendedReach = 200

// liveTvRoutes registers Jellyfin's Live TV API: the channels of the
// users' live TV catalogs and the programmes of their addons' guides.
func (h *Handler) liveTvRoutes(rt *router) {
	// Every route but the players' requires Live TV access, as Jellyfin's
	// LiveTvAccess policy does.
	signedIn := func(method, pattern string, handler http.HandlerFunc) {
		rt.handle(method, pattern, h.authenticated(liveTvAccess(handler)))
	}
	signedIn(http.MethodGet, "/LiveTv/Info", h.liveTvInfo)
	signedIn(http.MethodGet, "/LiveTv/GuideInfo", h.guideInfo)
	signedIn(http.MethodGet, "/LiveTv/Channels", h.liveChannels)
	signedIn(http.MethodGet, "/LiveTv/Channels/{channelId}", h.liveChannel)
	signedIn(http.MethodGet, "/LiveTv/Programs", h.programs(false))
	signedIn(http.MethodPost, "/LiveTv/Programs", h.programs(false))
	signedIn(http.MethodGet, "/LiveTv/Programs/Recommended", h.programs(true))
	signedIn(http.MethodGet, "/LiveTv/Programs/{programId}", h.program)
	// The DVR: timers, series timers and recordings.
	h.recordingRoutes(rt, signedIn)
	// Polyfin's programme reminders.
	if !h.ChannelsOnly {
		h.reminderRoutes(rt, signedIn)
	}
	// Players fetch these without credentials: see liveFile and
	// liveSegment. They may carry a token in the query string (see
	// tokensInQuery).
	rt.handle(http.MethodGet, "/Videos/{itemId}/live/{file}", tokensInQuery(h.meteredStream(h.liveFile)))
	rt.handle(http.MethodGet, "/Videos/{itemId}/hls/{playlistId}/{file}", tokensInQuery(h.meteredStream(h.liveSegment)))
}

type LiveTvServiceInfo struct {
	Name               string
	Status             string
	HasUpdateAvailable bool
	IsVisible          bool
	Tuners             []string
}

type LiveTvInfo struct {
	Services     []LiveTvServiceInfo
	IsEnabled    bool
	EnabledUsers []string
}

// liveTvInfo describes the live TV service: the users' addons, enabled for
// the users who have live TV catalogs, as Jellyfin enables users once it
// has a tuner. An administrator reads every such user; anyone else, only
// themselves.
func (h *Handler) liveTvInfo(w http.ResponseWriter, r *http.Request) {
	caller := callerFrom(r.Context()).User
	users := []accounts.User{caller}
	if caller.IsAdministrator {
		var err error
		if users, err = h.Accounts.Users(r.Context()); err != nil {
			h.internalError(w, r, err)
			return
		}
	}
	enabled := []string{}
	for _, user := range users {
		has, err := h.Library.HasChannels(r.Context(), user)
		if err != nil {
			h.internalError(w, r, err)
			return
		}
		if has && !user.Refused(h.now()) {
			enabled = append(enabled, user.ID.String())
		}
	}
	writeJSON(w, http.StatusOK, LiveTvInfo{
		Services:     []LiveTvServiceInfo{{Name: "Polyfin", Status: "Ok", Tuners: []string{}}},
		IsEnabled:    true,
		EnabledUsers: enabled,
	})
}

type GuideInfo struct {
	StartDate Time
	EndDate   Time
}

// guideInfo answers how far the guide reaches, as Jellyfin does whether it
// has programmes or not.
func (h *Handler) guideInfo(w http.ResponseWriter, _ *http.Request) {
	now := time.Now().UTC()
	writeJSON(w, http.StatusOK, GuideInfo{StartDate: Time(now), EndDate: Time(now.AddDate(0, 0, guideDays))})
}

// describeLive adds to a DTO what describes a channel or a programme, a
// replay included: its channel and its times.
func describeLive(dto *BaseItemDto, item library.Item, fields fieldSet, detail bool) {
	switch item.Kind {
	case library.KindChannel:
		dto.LocationType = "Remote"
		dto.Number, dto.ChannelNumber, dto.ChannelType = item.Number, item.Number, "TV"
		if detail || fields.has("ParentId") {
			dto.ParentId = liveTvViewID.String()
		}
	case library.KindProgram, library.KindReplay:
		channel := item.Channel
		dto.ChannelId = new(channel.ID.String())
		dto.StartDate, dto.EndDate = new(Time(*item.StartDate)), new(Time(*item.EndDate))
		if detail || fields.has("ChannelInfo") || fields.has("ChannelImage") {
			dto.ChannelName, dto.ChannelNumber = channel.Name, channel.Number
		}
		if detail || fields.has("ChannelImage") {
			dto.ChannelPrimaryImageTag = library.ImageTag(channel.Images.Primary)
		}
		if detail {
			dto.Tags = new(nonNil(item.Genres))
		}
		// Like Jellyfin's guide programmes, a programme gives the episode it
		// airs, when its guide numbers or names it.
		dto.EpisodeTitle = item.EpisodeTitle
		if item.IndexNumber > 0 {
			dto.IndexNumber = new(item.IndexNumber)
		}
		if item.ParentIndexNumber > 0 {
			dto.ParentIndexNumber = new(item.ParentIndexNumber)
		}
		categories := programCategoriesOf(item)
		if categories.movie {
			dto.IsMovie = new(true)
		}
		if categories.series {
			dto.IsSeries = new(true)
		}
		if categories.news {
			dto.IsNews = new(true)
		}
		if categories.kids {
			dto.IsKids = new(true)
		}
		if categories.sports {
			dto.IsSports = new(true)
		}
		if item.Repeat {
			dto.IsRepeat = new(true)
		}
	}
}

// programFlags classifies a programme by its categories, as Jellyfin
// classifies guide programmes: movie, series, news, kids or sports.
func programFlags(item library.Item) map[string]bool {
	c := programCategoriesOf(item)
	flags := map[string]bool{}
	for flag, set := range map[string]bool{"movie": c.movie, "series": c.series, "news": c.news, "kids": c.kids, "sports": c.sports} {
		if set {
			flags[flag] = true
		}
	}
	return flags
}

// programCategories are the categories Jellyfin classifies guide
// programmes in (see programCategoriesOf).
type programCategories struct {
	movie, series, news, kids, sports bool
}

// programCategoriesOf classifies a programme by its genres, without the
// map programFlags makes: listings classify each programme of a guide.
func programCategoriesOf(item library.Item) programCategories {
	var c programCategories
	for _, genre := range item.Genres {
		switch strings.ToLower(strings.TrimSpace(genre)) {
		case "movie", "movies", "film":
			c.movie = true
		case "series", "show":
			c.series = true
		case "news":
			c.news = true
		case "kids", "children", "family":
			c.kids = true
		case "sports", "sport":
			c.sports = true
		}
	}
	return c
}

// channelPlaceholder stands for a channel's streams in its details.
func channelPlaceholder(item library.Item) MediaSourceInfo {
	return MediaSourceInfo{Protocol: "Http", Id: item.ID.String(), Type: "Placeholder", Name: item.Name, IsRemote: true,
		SupportsTranscoding: true, SupportsDirectStream: true, SupportsDirectPlay: true, IsInfiniteStream: true, SupportsProbing: true,
		MediaStreams: []playback.MediaStream{}, MediaAttachments: []MediaAttachment{}, Formats: []string{},
		RequiredHttpHeaders: map[string]string{}, TranscodingSubProtocol: "http"}
}

// liveTvViewItem is the Live TV view, with its emblem.
func liveTvViewItem() library.Item {
	return withEmblem(library.Item{ID: liveTvViewID, Kind: library.KindLibrary, Name: "Live TV", CollectionType: "livetv"})
}

// liveTvView describes the Live TV view, a view of Jellyfin's own (see
// viewDto).
func (h *Handler) liveTvView(r *http.Request, user accounts.User, fields fieldSet, detail bool) (BaseItemDto, error) {
	item := liveTvViewItem()
	if h.ChannelsOnly && h.SubscriptionUser != nil && h.SubscriptionUser(user) {
		item.Name = "Mega OTT (Live TV)"
	}
	view, err := h.viewDto(r, user, item, fields, detail)
	view.Type = "UserView"
	view.ChildCount, view.DateLastMediaAdded = new(0), nil
	return view, err
}

// addLiveTvView adds the Live TV view to views when user has live TV
// catalogs, as Jellyfin shows it to users of a server with a tuner.
func (h *Handler) addLiveTvView(r *http.Request, user accounts.User, views []BaseItemDto) ([]BaseItemDto, error) {
	has, err := h.Library.HasChannels(r.Context(), user)
	if err != nil || !has {
		return views, err
	}
	view, err := h.liveTvView(r, user, nil, true)
	if err != nil {
		return nil, err
	}
	return append(views, view), nil
}

// liveTvViewDescription describes the Live TV view, in its details or,
// unless detail is set, as a listing does. It reports whether user has it.
func (h *Handler) liveTvViewDescription(r *http.Request, user accounts.User, fields fieldSet, detail bool) (BaseItemDto, bool, error) {
	if has, err := h.Library.HasChannels(r.Context(), user); err != nil || !has {
		return BaseItemDto{}, false, nil
	}
	view, err := h.liveTvView(r, user, fields, detail)
	return view, err == nil, err
}

// channelListing answers listings of channels: the Live TV view's, which
// Jellyfin leaves empty, and listings of TvChannel items across the
// server, narrowed to what the user did with them when the request asks,
// as the Favorites page asks for the favorite channels. It reports
// whether it answered.
func (h *Handler) channelListing(w http.ResponseWriter, r *http.Request, user accounts.User, parent accounts.ID, hasParent bool, start, limit int) bool {
	if hasParent && parent == liveTvViewID {
		writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, StartIndex: start})
		return true
	}
	include := listQuery(r, "includeItemTypes")
	if hasParent || !slices.ContainsFunc(include, func(t string) bool { return namesType(t, library.KindChannel) }) {
		return false
	}
	channels, err := h.Library.Channels(r.Context(), user)
	if err != nil {
		h.browseError(w, r, err)
		return true
	}
	if filter, ok := stateFilterOf(r); ok {
		state, err := h.userState(r.Context(), user, channels)
		if err != nil {
			h.internalError(w, r, err)
			return true
		}
		channels = slices.DeleteFunc(channels, func(c library.Item) bool { return !filter.keeps(c, state) })
	}
	from, to := bounds(len(channels), start, limit)
	dtos, err := h.dtos(r, user, channels[from:to], requestedFields(r), nil)
	if err == nil {
		h.addCurrentPrograms(r, user, dtos, requestedFields(r))
	}
	if err != nil {
		h.internalError(w, r, err)
		return true
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: dtos, TotalRecordCount: len(channels), StartIndex: start})
	return true
}

// searchLiveTv finds, for a search, the user's channels whose name holds
// term, and the programmes of their guides not ended yet whose name holds
// it, those of the categories asked, when keep keeps channels and when the
// search asks for programmes (see asksPrograms): Live TV comes from no
// addon search. Case and accents do not count. It finds at most limit
// channels, and limit programmes, the first to air.
func (h *Handler) searchLiveTv(r *http.Request, user accounts.User, term string, keep func(library.Item) bool, categories programQuery,
	limit int) ([]library.Item, error) {
	channels := keep(library.Item{Kind: library.KindChannel})
	programs := !h.ChannelsOnly && keep(library.Item{Kind: library.KindProgram}) && asksPrograms(r, categories)
	if !channels && !programs || limit == 0 {
		return nil, nil
	}
	if has, err := h.Library.HasChannels(r.Context(), user); err != nil || !has {
		return nil, err
	}
	folded := iptv.Fold(term)
	holds := func(name string) bool { return strings.Contains(iptv.Fold(name), folded) }
	var found []library.Item
	if channels {
		// Only the channels found are recorded, not every channel tested.
		matched, err := h.Library.SearchChannels(r.Context(), user, holds, limit)
		if err != nil {
			return nil, err
		}
		found = append(found, matched...)
	}
	if programs {
		now := time.Now()
		// The guides are read for the programmes whose title holds the
		// term alone (see library.WithProgrammeNames).
		guide, err := h.Library.Guide(library.WithProgrammeNames(r.Context(), folded), user, library.GuideQuery{From: now,
			To: now.AddDate(0, 0, guideDays), Keep: func(p library.Item) bool { return holds(p.Name) && categories.keeps(p, now) },
			Limit: max(limit, 0)})
		if err != nil {
			return nil, err
		}
		found = append(found, guide...)
	}
	return found, nil
}

// asksPrograms tells whether a search asks for guide programmes: by naming
// their type among the types it includes, or, naming none, by a programme
// category (isMovie, isSeries, isNews, isKids or isSports). Jellyfin lists
// programmes only where a request names their type. A search for every
// video, as jellyfin-web 12.2's general search makes for its "Videos" row
// (mediaTypes=Video, Movie, Episode and TvChannel excluded), would
// otherwise list there each programme its "Programs" row lists.
func asksPrograms(r *http.Request, categories programQuery) bool {
	include := listQuery(r, "includeItemTypes")
	if len(include) == 0 {
		return categories.IsMovie != nil || categories.IsSeries != nil || categories.IsNews != nil || categories.IsKids != nil ||
			categories.IsSports != nil
	}
	return slices.ContainsFunc(include, func(name string) bool { return namesType(name, library.KindProgram) })
}

// liveChannels lists the user's channels, with the programme each airs
// now when the guide has it.
func (h *Handler) liveChannels(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	start, limit := b.paging(r, -1)
	favorite, favoriteSet := b.bool(r, "isFavorite")
	current, currentSet := b.bool(r, "addCurrentProgram")
	if h.ChannelsOnly {
		// Use the original channel page without any EPG enrichment, even
		// when an older Jellyfin client explicitly requests CurrentProgram.
		current, currentSet = false, true
	}
	user, ok := h.viewer(w, r, b, unknownListingUser)
	if !ok {
		return
	}
	// Only the channels of the page asked are recorded, and their state
	// read, but when only favorites are listed.
	commercial := h.SubscriptionUser != nil && h.SubscriptionUser(user)
	if h.ChannelsOnly && commercial && limit < 0 && channelsOnlyPagedListing(r) {
		// Use the same native listing default as Items (movies/series).
		// A grid request is recognized by its query, not by app identity.
		limit = defaultPageSize
	}
	var channels []library.Item
	var record func(context.Context, []library.Item) error
	var guide func(context.Context, library.GuideQuery) ([]library.Item, error)
	var err error
	if commercial && (current || !currentSet) {
		channels, record, guide, err = h.Library.ChannelPageWithGuide(r.Context(), user)
	} else {
		channels, record, err = h.Library.ChannelPage(r.Context(), user)
	}
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	var state userState
	if favoriteSet {
		if state, err = h.userState(r.Context(), user, channels); err != nil {
			h.internalError(w, r, err)
			return
		}
		channels = slices.DeleteFunc(channels, func(c library.Item) bool { return state.of(c).IsFavorite != favorite })
	}
	if commercial && h.ChannelsOnly {
		if groups, _ := boolQuery(r,"vivoapkGroups"); groups {
			writeJSON(w,http.StatusOK,struct {
				QueryResult
				Groups []commercialChannelGroup
			}{QueryResult:QueryResult{Items:[]BaseItemDto{},TotalRecordCount:len(channels)},Groups:commercialChannelGroups(channels)})
			return
		}
		if group:=query(r,"vivoapkGroup");group!="" {
			channels=slices.DeleteFunc(channels,func(c library.Item) bool{return c.LiveGroupKey!=group})
		}
	}
	from, to := bounds(len(channels), start, limit)
	if err := record(r.Context(), channels[from:to]); err != nil {
		h.browseError(w, r, err)
		return
	}
	if !favoriteSet {
		if state, err = h.userState(r.Context(), user, channels[from:to]); err != nil {
			h.internalError(w, r, err)
			return
		}
	}
	fields := requestedFields(r)
	var airing map[accounts.ID]library.Item
	if (current || !currentSet) && to > from {
		page := make([]accounts.ID, 0, to-from)
		for _, channel := range channels[from:to] {
			page = append(page, channel.ID)
		}
		if commercial {
			// CurrentProgram is optional enrichment of an already authorized
			// channel list. A slow commercial EPG must not hold that list
			// indefinitely. Only our own elapsed deadline can degrade it;
			// authorization failures, cancellations and other errors do not.
			guideCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			airing, err = airingWithGuide(guideCtx, page, guide)
			timedOut := errors.Is(guideCtx.Err(), context.DeadlineExceeded) && errors.Is(err, context.DeadlineExceeded)
			cancel()
			if timedOut && r.Context().Err() == nil {
				fresh, ok, authErr := h.signedInCaller(r.Clone(r.Context()))
				if authErr != nil {
					h.internalError(w, r, authErr)
					return
				}
				if !ok || fresh.User.ID != user.ID || fresh.User.SubscriptionEpoch != user.SubscriptionEpoch ||
					fresh.Device.ID != callerFrom(r.Context()).Device.ID || !fresh.User.LiveTv ||
					h.outsideHours(fresh.User) || remoteRefused(r, fresh.User) {
					processingError(w, http.StatusForbidden)
					return
				}
				h.Logger.Warn("Current programmes exceeded the channel listing deadline; serving authorized channels without enrichment")
				airing, err = nil, nil
			}
		} else {
			airing, err = h.airing(r, user, page)
		}
		if err != nil {
			h.browseError(w, r, err)
			return
		}
	}
	dtos := make([]BaseItemDto, 0, to-from)
	for _, channel := range channels[from:to] {
		dto := h.newItemDto(channel, fields, false, state)
		if fields.has("MediaSources") || fields.has("MediaStreams") {
			h.addListedSources(r, user, &dto, channel, fields)
		}
		if program, ok := airing[channel.ID]; ok {
			dto.CurrentProgram = new(h.newItemDto(program, fields, false, userState{reader: user.ID, artworkDevice: callerFrom(r.Context()).Device.ID}))
		}
		dtos = append(dtos, dto)
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: dtos, TotalRecordCount: len(channels), StartIndex: start})
}

// addCurrentPrograms adds to the DTOs of channels the programme each airs
// now, as Jellyfin describes every channel.
func (h *Handler) addCurrentPrograms(r *http.Request, user accounts.User, dtos []BaseItemDto, fields fieldSet) {
	if h.ChannelsOnly {
		return
	}
	if !slices.ContainsFunc(dtos, func(dto BaseItemDto) bool { return dto.Type == "TvChannel" }) {
		return
	}
	var ids []accounts.ID
	for _, dto := range dtos {
		if id, ok := parseGUID(dto.Id); ok && dto.Type == "TvChannel" {
			ids = append(ids, id)
		}
	}
	airing, err := h.airing(r, user, ids)
	if err != nil && r.Context().Err() == nil {
		h.Logger.Warn("The programmes airing now could not be listed", "error", err)
	}
	for i := range dtos {
		if id, ok := parseGUID(dtos[i].Id); ok && dtos[i].Type == "TvChannel" {
			if program, ok := airing[id]; ok {
				dtos[i].CurrentProgram = new(h.newItemDto(program, fields, false, userState{reader: user.ID, artworkDevice: callerFrom(r.Context()).Device.ID}))
			}
		}
	}
}

// airing maps each of channels to the programme it airs now; nil asks
// for every channel.
func (h *Handler) airing(r *http.Request, user accounts.User, channels []accounts.ID) (map[accounts.ID]library.Item, error) {
	if h.ChannelsOnly {
		return nil, nil
	}
	return airingWithGuide(r.Context(), channels, func(ctx context.Context, q library.GuideQuery) ([]library.Item, error) {
		return h.Library.Guide(ctx, user, q)
	})
}

func airingWithGuide(ctx context.Context, channels []accounts.ID, guide func(context.Context, library.GuideQuery) ([]library.Item, error)) (map[accounts.ID]library.Item, error) {
	now := time.Now()
	programs, err := guide(ctx, library.GuideQuery{From: now, To: now.Add(time.Second), Channels: channels})
	airing := map[accounts.ID]library.Item{}
	for _, program := range programs {
		if !program.StartDate.After(now) {
			airing[program.Channel.ID] = program
		}
	}
	return airing, err
}

// liveChannel describes one of the user's channels.
func (h *Handler) liveChannel(w http.ResponseWriter, r *http.Request) {
	b := bindErrors{}
	id := b.pathID(r, "channelId")
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	item, err := h.Library.Item(r.Context(), user, id)
	if err == nil && item.Kind != library.KindChannel {
		err = library.ErrNotFound
	}
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	state, err := h.userState(r.Context(), user, []library.Item{item})
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	dto := h.newItemDto(item, requestedFields(r), true, state)
	h.addMediaSources(r, user, &dto, item, id, true)
	if airing, err := h.airing(r, user, []accounts.ID{item.ID}); err == nil {
		if program, ok := airing[item.ID]; ok {
			dto.CurrentProgram = new(h.newItemDto(program, nil, true, userState{reader: user.ID, artworkDevice: callerFrom(r.Context()).Device.ID}))
		}
	}
	writeJSON(w, http.StatusOK, dto)
}

// programQuery is what a programme listing asks: Jellyfin's query
// parameters, or the GetProgramsDto posted.
type programQuery struct {
	UserId                                             string
	ChannelIds, SortBy, SortOrder, Fields              commaList
	Genres                                             pipeList
	MinStartDate, MaxStartDate, MinEndDate, MaxEndDate *Time
	HasAired, IsAiring                                 *bool
	IsMovie, IsSeries, IsNews, IsKids, IsSports        *bool
	EnableUserData, EnableTotalRecordCount             *bool
	// EnableImages false leaves the programmes' image tags out, as
	// Jellyfin's DtoOptions does (see programs).
	EnableImages      *bool
	StartIndex, Limit *int
	// channels are the ChannelIds that are identifiers, read once.
	channels map[accounts.ID]bool
}

// commaList is a list of a posted body that, like Jellyfin's
// JsonCommaDelimitedCollectionConverter, takes an array or a string of
// comma-separated values: jellyfin-web's guide posts its channels so.
type commaList []string

func (l *commaList) UnmarshalJSON(data []byte) error {
	return unmarshalDelimited(data, ",", (*[]string)(l))
}

// pipeList is a commaList separated by "|", as Jellyfin's
// JsonPipeDelimitedCollectionConverter reads genres, whose names hold
// commas.
type pipeList []string

func (l *pipeList) UnmarshalJSON(data []byte) error {
	return unmarshalDelimited(data, "|", (*[]string)(l))
}

// unmarshalDelimited reads a JSON array of strings, or a string of values
// separated by delimiter, leaving out empty values; null leaves the list
// unchanged.
func unmarshalDelimited(data []byte, delimiter string, into *[]string) error {
	if string(data) == "null" {
		return nil
	}
	var joined string
	if json.Unmarshal(data, &joined) != nil {
		return json.Unmarshal(data, into)
	}
	values := []string{}
	for value := range strings.SplitSeq(joined, delimiter) {
		if value = strings.TrimSpace(value); value != "" {
			values = append(values, value)
		}
	}
	*into = values
	return nil
}

// readProgramQuery reads a programme query from the URL, or from the body
// of a POST. ok is false once w was answered.
func readProgramQuery(w http.ResponseWriter, r *http.Request) (programQuery, bool) {
	var q programQuery
	if r.Method == http.MethodPost {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil || unmarshalBody(body, &q) != nil {
			validationProblem(w, map[string][]string{"$": {"The JSON value could not be converted."}})
			return programQuery{}, false
		}
		q.readChannels()
		return q, true
	}
	b := bindErrors{}
	q.UserId = query(r, "userId")
	q.ChannelIds, q.SortBy, q.SortOrder, q.Genres = listQuery(r, "channelIds"), listQuery(r, "sortBy"), listQuery(r, "sortOrder"), listQuery(r, "genres")
	for name, field := range map[string]**Time{"minStartDate": &q.MinStartDate, "maxStartDate": &q.MaxStartDate,
		"minEndDate": &q.MinEndDate, "maxEndDate": &q.MaxEndDate} {
		if raw := query(r, name); raw != "" {
			parsed, ok := parseTime(raw)
			if !ok {
				b.add(name, notValid(raw))
				continue
			}
			*field = new(Time(parsed))
		}
	}
	readCategories(b, r, &q)
	for name, field := range map[string]**bool{"hasAired": &q.HasAired, "isAiring": &q.IsAiring, "enableUserData": &q.EnableUserData,
		"enableTotalRecordCount": &q.EnableTotalRecordCount, "enableImages": &q.EnableImages} {
		if value, ok := b.bool(r, name); ok {
			*field = new(value)
		}
	}
	if value, ok := b.int32(r, "startIndex"); ok {
		q.StartIndex = new(value)
	}
	if value, ok := b.int32(r, "limit"); ok {
		q.Limit = new(value)
	}
	if len(b) > 0 {
		validationProblem(w, b)
		return programQuery{}, false
	}
	q.readChannels()
	return q, true
}

// readCategories reads the programme categories a listing keeps, isMovie,
// isSeries, isNews, isKids and isSports, into q, each when set.
func readCategories(b bindErrors, r *http.Request, q *programQuery) {
	for name, field := range map[string]**bool{"isMovie": &q.IsMovie, "isSeries": &q.IsSeries, "isNews": &q.IsNews, "isKids": &q.IsKids,
		"isSports": &q.IsSports} {
		if value, ok := b.bool(r, name); ok {
			*field = new(value)
		}
	}
}

// readChannels parses the channels asked once, rather than for each
// programme: the guide asks a page of channels at a time, hundreds.
func (q *programQuery) readChannels() {
	q.channels = make(map[accounts.ID]bool, len(q.ChannelIds))
	for _, raw := range q.ChannelIds {
		if id, ok := parseGUID(raw); ok {
			q.channels[id] = true
		}
	}
}

// programs lists programmes of the user's guides that match the query,
// by start time; recommended lists, like Jellyfin, those airing or about
// to, by channel. Without a guide, the lists are empty, as Jellyfin's.
// Those airing now (On Now) never wait for an addon (see
// library.GuideQuery.Kept).
func (h *Handler) programs(recommended bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q, ok := readProgramQuery(w, r)
		if !ok {
			return
		}
		b := bindErrors{}
		id, set := accounts.ID{}, false
		if q.UserId != "" {
			if id, set = parseGUID(q.UserId); !set {
				b.add("userId", notValid(q.UserId))
			}
		}
		if len(b) > 0 {
			validationProblem(w, b)
			return
		}
		user, ok := h.targetUser(w, r, id, set, unknownListingUser)
		if !ok {
			return
		}
		if h.ChannelsOnly {
			start := 0
			if q.StartIndex != nil {
				start = max(0, *q.StartIndex)
			}
			writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, StartIndex: start})
			return
		}
		now := time.Now()
		from, to := now, now.AddDate(0, 0, guideDays)
		switch {
		case q.MinEndDate != nil:
			from = time.Time(*q.MinEndDate)
		case q.MinStartDate != nil:
			from = time.Time(*q.MinStartDate)
		case q.HasAired != nil && *q.HasAired:
			from = now.AddDate(0, 0, -1)
		}
		if q.MaxStartDate != nil {
			to = time.Time(*q.MaxStartDate).Add(time.Nanosecond)
		}
		// What airs now, or has aired, needs no guide of the days ahead.
		switch {
		case q.IsAiring != nil && *q.IsAiring:
			from, to = now, now.Add(time.Second)
		case q.HasAired != nil && *q.HasAired && to.After(now):
			to = now
		}
		start, limit := 0, -1
		if q.StartIndex != nil {
			start = *q.StartIndex
		}
		if q.Limit != nil && *q.Limit >= 0 {
			limit = *q.Limit
		}
		// The guide is read for the channels asked only, and, when the
		// programmes are listed by start time with no total asked, no
		// further than the page.
		airing := q.IsAiring != nil && *q.IsAiring
		byName := slices.ContainsFunc(q.SortBy, func(s string) bool { return strings.EqualFold(s, "SortName") })
		descending := slices.ContainsFunc(q.SortOrder, func(s string) bool { return strings.EqualFold(s, "Descending") })
		guide := library.GuideQuery{From: from, To: to, Keep: func(p library.Item) bool { return q.keeps(p, now) }}
		// A positive category request cannot match an XMLTV programme with no
		// categories. Keep the native predicate authoritative for every match.
		guide.RequireCategories = len(q.Genres) > 0
		for _, flag := range []*bool{q.IsMovie, q.IsSeries, q.IsNews, q.IsKids, q.IsSports} {
			guide.RequireCategories = guide.RequireCategories || flag != nil && *flag
		}
		// What airs now, as recommended (On Now), is read from the pages
		// Polyfin keeps, those missing fetched for the next time:
		// jellyfin-web's home waits for this request before it fills any
		// of its rows. It is listed by channel.
		guide.Kept = recommended && airing
		guide.ByChannel = recommended && airing
		// Apps show recommended programmes as cards without a channel
		// name and play their channel: a programme channels share with
		// their guide channel is listed once, on one that plays.
		guide.OneTwin = recommended
		if len(q.ChannelIds) > 0 {
			guide.Channels = slices.Collect(maps.Keys(q.channels))
		}
		counted := q.EnableTotalRecordCount == nil || *q.EnableTotalRecordCount
		switch {
		case recommended && airing && limit > 0 && !descending:
			// Like Jellyfin, which reads at most max(4 * limit, 200)
			// programmes airing now and counts those it read
			// (src/Jellyfin.LiveTv/LiveTvManager.cs,
			// GetRecommendedProgramsInternal), On Now reads the first
			// channels' only, and records the page it shows.
			guide.Limit = max(max(start, 0)+limit, 4*limit, recommendedReach)
			guide.Shown = func(programs []library.Item) []library.Item {
				from, to := bounds(len(programs), start, limit)
				return programs[from:to]
			}
		case limit >= 0 && !counted && !byName && !descending:
			guide.Limit = max(start, 0) + limit
		}
		// What airs now, listed by channel, lists the user's favorite
		// channels first (see onNow).
		listing := h.Library.Guide
		if guide.ByChannel {
			listing = h.onNow
		}
		programs, err := listing(r.Context(), user, guide)
		if err != nil {
			h.browseError(w, r, err)
			return
		}
		// Recommended programmes airing now are listed by channel (see
		// library.GuideQuery.ByChannel), those to come by start time.
		if byName && !guide.ByChannel {
			slices.SortStableFunc(programs, func(a, b library.Item) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
		}
		if descending {
			slices.Reverse(programs)
		}
		fields := requestedFields(r)
		for _, field := range q.Fields {
			fields[strings.ToLower(field)] = true
		}
		// Like Jellyfin's LiveTvController, whose DtoOptions take
		// EnableImages and EnableUserData (Jellyfin.Api/Extensions/
		// DtoExtensions.cs, AddAdditionalDtoOptions: images unless false,
		// user data unless false), the user data is neither read nor
		// given without EnableUserData, and the image tags are left out
		// without EnableImages (Emby.Server.Implementations/Dto/
		// DtoService.cs: ImageTags only with EnableImages, BackdropImageTags
		// only within DtoOptions.GetImageLimit, which is 0 without them).
		// jellyfin-web's guide asks for neither, for hundreds of channels.
		userData := q.EnableUserData == nil || *q.EnableUserData
		images := q.EnableImages == nil || *q.EnableImages
		from2, to2 := bounds(len(programs), start, limit)
		// jellyfin-web's guide gets the programmes as Jellyfin describes
		// them for its request, streamed (see writeLeanPrograms); other
		// listings keep the full description.
		if !recommended && !userData && !images {
			h.writeLeanPrograms(w, r, programs[from2:to2], len(programs), start, fields)
			return
		}
		dtos := make([]BaseItemDto, 0, to2-from2)
		var state userState
		if userData {
			if state, err = h.userState(r.Context(), user, programs[from2:to2]); err != nil {
				h.internalError(w, r, err)
				return
			}
		}
		// The official 12.4 Programs screen requests ChannelInfo,
		// not ChannelImage, then renders the channel's Primary logo
		// using ChannelPrimaryImageTag. EPG data need not contain
		// its own picture. For commercial lists with images, provide
		// that native channel field; don't invent a programme image.
		if h.SubscriptionUser != nil && h.SubscriptionUser(user) && images {
			if fields.has("ChannelInfo") {
				fields["channelimage"] = true
			}
			// Image grants belong to the device even if the caller
			// doesn't request the optional user-data object.
			state.artworkDevice = callerFrom(r.Context()).Device.ID
		}
		for _, program := range programs[from2:to2] {
			dto := h.newItemDto(program, fields, false, state)
			if !userData {
				dto.UserData = UserItemData{}
			}
			dtos = append(dtos, dto)
		}
		h.addTimers(r.Context(), dtos)
		if !images {
			writeJSON(w, http.StatusOK, programsWithoutImages(dtos, len(programs), start))
			return
		}
		writeJSON(w, http.StatusOK, QueryResult{Items: dtos, TotalRecordCount: len(programs), StartIndex: start})
	}
}

// onNow lists what airs now as On Now and the Live TV pages ask for it,
// which send the same request: the programmes of the user's favorite
// channels first, then the others', each group by channel number. With
// the user's Favorite channels only (accounts.User.OnNowFavoritesOnly),
// the favorites' programmes alone, or every channel's when the favorites
// air nothing: jellyfin-web draws its home's Live TV section only when
// the first programme it asks for comes, so the section never goes for a
// favorite that airs nothing. The listing is one reading of the guide, so
// pages and the count follow it as without favorites.
func (h *Handler) onNow(ctx context.Context, user accounts.User, guide library.GuideQuery) ([]library.Item, error) {
	entries, err := h.UserData.Favorites(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return h.Library.Guide(ctx, user, guide)
	}
	favorites := make(map[accounts.ID]bool, len(entries))
	for _, entry := range entries {
		favorites[entry.Item] = true
	}
	if user.OnNowFavoritesOnly {
		only := guide
		only.Channels = nil
		for id := range favorites {
			if guide.Channels == nil || slices.Contains(guide.Channels, id) {
				only.Channels = append(only.Channels, id)
			}
		}
		if len(only.Channels) > 0 {
			programs, err := h.Library.Guide(ctx, user, only)
			if err != nil || len(programs) > 0 {
				return programs, err
			}
		}
	}
	guide.First = favorites
	return h.Library.Guide(ctx, user, guide)
}

// imagelessProgram is a programme's DTO without images: its image tags
// are left out, as Jellyfin leaves out what it does not set.
type imagelessProgram struct {
	*BaseItemDto
	ImageTags         map[string]string `json:",omitzero"`
	BackdropImageTags []string          `json:",omitzero"`
}

// programsWithoutImages is the listing of programmes asked for without
// images (EnableImages false): a QueryResult whose items have no image
// tags.
func programsWithoutImages(dtos []BaseItemDto, total, start int) any {
	items := make([]imagelessProgram, len(dtos))
	for i := range dtos {
		items[i].BaseItemDto = &dtos[i]
	}
	return struct {
		Items            []imagelessProgram
		TotalRecordCount int
		StartIndex       int
	}{items, total, start}
}

// keeps reports whether a programme matches the query's filters.
func (q programQuery) keeps(p library.Item, now time.Time) bool {
	start, end := *p.StartDate, *p.EndDate
	if q.MinStartDate != nil && start.Before(time.Time(*q.MinStartDate)) || q.MaxStartDate != nil && start.After(time.Time(*q.MaxStartDate)) ||
		q.MinEndDate != nil && end.Before(time.Time(*q.MinEndDate)) || q.MaxEndDate != nil && end.After(time.Time(*q.MaxEndDate)) {
		return false
	}
	if q.HasAired != nil && *q.HasAired != !end.After(now) {
		return false
	}
	if q.IsAiring != nil && *q.IsAiring != (!start.After(now) && end.After(now)) {
		return false
	}
	if len(q.ChannelIds) > 0 && !q.channels[p.Channel.ID] {
		return false
	}
	if len(q.Genres) > 0 && !slices.ContainsFunc(p.Genres, func(g string) bool {
		return slices.ContainsFunc(q.Genres, func(want string) bool { return strings.EqualFold(g, want) })
	}) {
		return false
	}
	if q.IsMovie == nil && q.IsSeries == nil && q.IsNews == nil && q.IsKids == nil && q.IsSports == nil {
		return true
	}
	c := programCategoriesOf(p)
	for _, filter := range []struct {
		want *bool
		is   bool
	}{{q.IsMovie, c.movie}, {q.IsSeries, c.series}, {q.IsNews, c.news}, {q.IsKids, c.kids}, {q.IsSports, c.sports}} {
		if filter.want != nil && *filter.want != filter.is {
			return false
		}
	}
	return true
}

// program describes a programme of the user's guides.
func (h *Handler) program(w http.ResponseWriter, r *http.Request) {
	if h.ChannelsOnly {
		notFoundProblem(w)
		return
	}
	b := bindErrors{}
	id := b.pathID(r, "programId")
	user, ok := h.viewer(w, r, b, notFoundProblem)
	if !ok {
		return
	}
	item, err := h.Library.Item(r.Context(), user, id)
	if err == nil && item.Kind != library.KindProgram {
		err = library.ErrNotFound
	}
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	state, err := h.userState(r.Context(), user, []library.Item{item})
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	dtos := []BaseItemDto{h.newItemDto(item, requestedFields(r), true, state)}
	h.addTimers(r.Context(), dtos)
	writeJSON(w, http.StatusOK, dtos[0])
}

// webApp reports whether the app is jellyfin-web (see webClient), which
// plays HLS in the browser: a browser reads another site's playlist only
// with that site's consent, which live sources rarely give, so their
// playlists are relayed to it.
func webApp(r *http.Request) bool {
	return webClient(callerFrom(r.Context()).Device.Client)
}

// webClient reports whether client, the app a device signed in with, is
// jellyfin-web.
func webClient(client string) bool {
	return strings.EqualFold(client, "Jellyfin Web")
}

// windowApp reports whether the app's player keeps to the window of an
// HLS live playlist, as hls.js in jellyfin-web and ExoPlayer in the
// Android apps do: it starts near the playlist's newest segment, may go
// back within it, and plays on from where it paused while the playlist
// still lists it. Such an app gets channels over HLS when they keep a
// buffer for pause and rewind (see liveSource).
func windowApp(r *http.Request) bool {
	client := callerFrom(r.Context()).Device.Client
	return webClient(client) || strings.EqualFold(client, "Android TV") || strings.EqualFold(client, "Jellyfin Android")
}

// livePlaybackInfo answers PlaybackInfo for a channel: its stream as a
// live media source, played as it is when the app takes it, else
// converted into HLS by FFmpeg as it comes. Unlike Jellyfin's tuners, a
// channel's source needs no opening (RequiresOpening is false): Polyfin
// keeps nothing open for it until a player asks for its stream. A source
// slow to send its first bytes keeps the app waiting (see patientWriter).
// Its streams are tried from the tallest down (see
// playback.Service.TallestFirst).
func (h *Handler) livePlaybackInfo(w http.ResponseWriter, r *http.Request, user accounts.User, channel library.Item, opened accounts.ID, request playbackInfoRequest) {
	versions, err := h.Library.Versions(r.Context(), user, channel.ID)
	if err != nil {
		h.browseError(w, r, err)
		return
	}
	// A stream that failed lately is left out until its failure is
	// forgotten (see playback.Service.Failed): the log says so, as an app
	// left with none tells only that nothing plays. The others are tried
	// from the tallest down, among those of the user's quality group.
	// passing tells a stream left out, or tried, that failed for the moment
	// only (see passingFailure), or that the server may not convert now.
	passing := false
	kept := h.Playback.TallestFirst(r.Context(), slices.DeleteFunc(versions, func(v library.Version) bool {
		failure := h.Playback.Failure(v.ID)
		if failure != nil {
			h.Logger.Info("A channel's stream is left out: it failed lately", "addon", v.AddonLog, "error", failure)
			passing = passing || passingFailure(failure)
		}
		return failure != nil
	}))
	versions = h.inGroup(r.Context(), user, kept)
	// Every answer from here on is a 200.
	patient := newPatientWriter(w, playbackInfoPatience)
	defer patient.stop()
	w = patient
	requested, asked := parseGUID(request.MediaSourceId)
	allowed := h.Accounts.Conversions(user)
	attempts, tries := 0, h.Accounts.Settings().VersionAttempts
	at := openedIndex(opened, versions)
	// refused tells a stream the user may not play as it is, or one their
	// quality group left out: the channel plays nothing for them alone.
	refused := len(versions) < len(kept)
	for i, version := range versions {
		id := sourceID(opened, version, i == at)
		if asked && id != requested || attempts >= tries {
			continue
		}
		attempts++
		// A stream that answers no live stream fails within seconds: the
		// next one is tried at once.
		analysis, err := h.Playback.AnalyzeLive(playback.ForUser(r.Context(), user.ID), version)
		if err != nil {
			if passingFailure(err) {
				passing = true
			}
			h.Logger.Info("A channel's stream could not be analyzed", "addon", version.AddonLog, "channel", channel.Name, "failure", playback.LiveFailure(err), "error", err)
			continue
		}
		manifest := playback.Manifest(analysis)
		relay := mustRelay(r, version) || manifest && (webApp(r) || !h.Playback.Redirectable(r.Context(), version))
		session := h.grant(playback.Grant{Version: version.ID, User: user.ID, Device: callerFrom(r.Context()).Device.ID, Key: apiKeyOf(r),
			Relay: keyedRelay(r, relay)})
		permits := h.convertible(allowed, user, version)
		source, ok := h.liveSource(r, channel, version, id, analysis, request, session, relay, permits)
		if !ok {
			if permits != allowed {
				passing = true
				h.Logger.Info("A channel's stream would need its video converted while the server converts as many as it may", "addon", version.AddonLog)
			} else {
				refused = true
				h.Logger.Info("A channel's stream would need a conversion the user may not have, or is above their bitrate limit or quality group", "addon", version.AddonLog)
			}
			continue
		}
		// jellyfin-web playing the stream as it is reports the channel as
		// its source and no play session: the device's choice tells which
		// stream it plays (see playedVersion).
		h.choseVersion(callerFrom(r.Context()).Device.ID, channel.ID, version.ID)
		h.Library.ChannelPlayed(user.ID, channel.ID)
		writeJSON(w, http.StatusOK, playbackInfoResponse{MediaSources: []MediaSourceInfo{source}, PlaySessionId: session})
		return
	}
	// A channel that plays nothing leaves the programmes of its guide
	// channel to a twin that plays (see library.ChannelUnplayable); one of
	// its streams the app asked for tells nothing of the others, nor does
	// a failure of the moment. A user who does not use one of the
	// server's addons that list its streams notes it for themselves.
	if !asked && !passing {
		everyone := !refused
		if everyone {
			withheld, err := h.Library.StreamsWithheld(r.Context(), user, channel.ID)
			everyone = err == nil && !withheld
		}
		h.Library.ChannelUnplayable(user.ID, channel.ID, everyone)
	}
	h.refusePlay(w, r, user, channel, "NoCompatibleStream", plays.FailedNoStream)
}

// passingFailure reports whether a channel's stream failed for the moment
// only: the source refused it (a 429, its connections in use), sent
// nothing in time, or another start took it over. Stream health holds
// none of these against a stream, and neither does a play's note (see
// library.ChannelUnplayable), whether the stream failed now or is left
// out as it failed lately.
func passingFailure(err error) bool {
	failure := playback.LiveFailure(err)
	return failure == playback.LiveRefused || failure == playback.LiveTimeout || errors.Is(err, context.Canceled)
}

// playbackInfoPatience is how long PlaybackInfo of a channel waits before
// it sends its answer's status and headers, then a space each time again,
// while the channel's source has not sent its first bytes: JSON allows
// spaces before a value, and Swiftfin gives up on an answer after 20
// seconds without a byte (URLSessionConfiguration.swift, line 16), while a
// source may take as long to start (see playback's liveTimes).
const playbackInfoPatience = 5 * time.Second

// patientWriter sends an answer's status, 200, and its headers once wait
// passed with nothing written, then a space after each wait, until the
// handler writes its answer, whose status must then be 200 too. One
// goroutine sends the spaces. Every write to the response goes through
// the writer's lock, and the handler's headers are its own (see Header):
// its answer, whichever it is, is written only once that goroutine
// stopped and returned (see stop).
type patientWriter struct {
	w http.ResponseWriter
	// header is the handler's headers, which only the answer sends.
	header http.Header
	// ticks tells when a space is due, and halt stops them; quit ends the
	// goroutine sending the spaces, which closes ended as it returns.
	ticks       <-chan time.Time
	halt        func()
	quit, ended chan struct{}
	once        sync.Once

	mu      sync.Mutex
	sent    bool
	stopped bool
}

func newPatientWriter(w http.ResponseWriter, wait time.Duration) *patientWriter {
	ticker := time.NewTicker(wait)
	return newPatientWriterTicking(w, ticker.C, ticker.Stop)
}

// newPatientWriterTicking is newPatientWriter sending a space at each of
// ticks, which halt stops: tests drive it with ticks of their own.
func newPatientWriterTicking(w http.ResponseWriter, ticks <-chan time.Time, halt func()) *patientWriter {
	p := &patientWriter{w: w, header: w.Header().Clone(), ticks: ticks, halt: halt, quit: make(chan struct{}), ended: make(chan struct{})}
	go p.keepAlive()
	return p
}

func (p *patientWriter) keepAlive() {
	defer close(p.ended)
	for {
		select {
		case <-p.quit:
			return
		case <-p.ticks:
			p.keep()
		}
	}
}

// keep sends the status and headers, the first time, and a space.
func (p *patientWriter) keep() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stopped {
		return
	}
	if !p.sent {
		p.w.Header().Set("Content-Type", "application/json; charset=utf-8")
		p.w.WriteHeader(http.StatusOK)
		p.sent = true
	}
	if _, err := io.WriteString(p.w, " "); err != nil {
		return
	}
	_ = http.NewResponseController(p.w).Flush()
}

// stop sends no more spaces, and returns once the goroutine sending them
// returned; it reports whether the status was sent.
func (p *patientWriter) stop() bool {
	p.once.Do(func() {
		p.mu.Lock()
		p.stopped = true
		p.mu.Unlock()
		close(p.quit)
		p.halt()
		<-p.ended
	})
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.sent
}

// Header returns the handler's headers, which the answer sends unless
// the spaces sent the status already: the goroutine sending the spaces
// never reads them.
func (p *patientWriter) Header() http.Header { return p.header }

func (p *patientWriter) WriteHeader(status int) {
	if p.stop() {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	sent := p.w.Header()
	clear(sent)
	maps.Copy(sent, p.header)
	p.w.WriteHeader(status)
	p.sent = true
}

func (p *patientWriter) Write(data []byte) (int, error) {
	if !p.stop() {
		p.WriteHeader(http.StatusOK)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.w.Write(data)
}

// Flush sends what the answer wrote so far, once the spaces stopped.
func (p *patientWriter) Flush() {
	p.stop()
	p.mu.Lock()
	defer p.mu.Unlock()
	_ = http.NewResponseController(p.w).Flush()
}

// liveSource describes a channel's stream with the decision for the app's
// device profile. Subtitles in live streams are not offered. Only the
// conversions allowed are planned: it reports false when the stream would
// need another to play on the app. A DASH stream plays only converted
// into HLS, as Jellyfin plays a manifest (M3UTunerHost.cs, lines
// 161-167): an app that sends no profile is offered none.
func (h *Handler) liveSource(r *http.Request, channel library.Item, version library.Version, id accounts.ID, analysis media.Analysis,
	request playbackInfoRequest, session string, relay bool, allowed accounts.Conversions) (MediaSourceInfo, bool) {
	streams := slices.DeleteFunc(playback.MediaStreams(analysis, nil, h.Accounts.Settings().Language),
		func(s playback.MediaStream) bool { return s.Type == "Subtitle" })
	// Jellyfin 12.2 reports no codec tag of a live stream: MPEG-TS tags
	// are zero bytes, and HLS ones it does not read.
	for i := range streams {
		streams[i].CodecTag = ""
	}
	container := playback.Container(analysis)
	source := MediaSourceInfo{
		Protocol: "Http", Id: id.String(), Type: "Default", Container: container, Name: version.Name, IsRemote: true,
		ETag: version.ID.String(), IsInfiniteStream: true, SupportsProbing: true, VideoType: "VideoFile",
		MediaStreams: streams, MediaAttachments: []MediaAttachment{}, Formats: []string{},
		RequiredHttpHeaders: map[string]string{}, TranscodingSubProtocol: "http",
	}
	if analysis.Bitrate > 0 {
		source.Bitrate = new(analysis.Bitrate)
	}
	source.Path = h.streamURL(r, channel.ID, id, version, container, relay)
	options := playback.Options{
		MaxStreamingBitrate: request.MaxStreamingBitrate.value,
		UserBitrate:         request.userLimit,
		SubtitleStreamIndex: new(-1),
		EnableDirectPlay:    (request.EnableDirectPlay == nil || *request.EnableDirectPlay) && !playback.DASH(analysis),
		DirectPlayOff:       request.directPlayOff && !playback.DASH(analysis),
		EnableDirectStream:  request.EnableDirectStream == nil || *request.EnableDirectStream,
		ConvertAudio:        request.AllowAudioStreamCopy != nil && !*request.AllowAudioStreamCopy,
		ConvertVideo:        request.AllowVideoStreamCopy != nil && !*request.AllowVideoStreamCopy,
		MaxHeight:           request.group,
		ConversionHeight:    request.conversionHeight,
		Can:                 h.Playback.Capabilities(),
	}
	// The audio track the app names plays, as for videos (see
	// decideTracks). An app that cannot switch tracks in its player asks
	// PlaybackInfo again with the track, and plays the new answer: the
	// channel's copy, kept by track (see playback.Remux), starts again at
	// the live edge with it, and so does the rewind window (see
	// hls.live.window). PlaybackInfo tries the source the app names, or
	// each in turn when it names none: the track counts for a source that
	// has it. Otherwise the user's preferences choose it, as for videos,
	// without the choices remembered on titles; the track that plays is
	// passed for the decision to check it, unless it is the one flagged
	// default (see flaggedAudio).
	audio := h.trackPreferences(r.Context(), request.viewer).audio(streams)
	preferred := false
	if asked := int(request.AudioStreamIndex.value); request.AudioStreamIndex.set &&
		slices.ContainsFunc(streams, func(s playback.MediaStream) bool { return s.Type == "Audio" && s.Index == asked }) {
		options.AudioStreamIndex = new(asked)
	} else if audio != nil && (*audio != *defaultAudio(streams) || !flaggedAudio(streams)) {
		options.AudioStreamIndex, preferred = audio, *audio != *defaultAudio(streams)
	}
	described := playback.MediaSource{Container: container, Bitrate: analysis.Bitrate, Streams: streams}
	decision := playback.Decision{DirectPlay: true, Container: container, AudioStreamIndex: -1, SubtitleStreamIndex: -1}
	if request.DeviceProfile != nil {
		decision = playback.Decide(request.DeviceProfile, described, options)
		// A track the preferences chose, which would need a conversion
		// the user or the server may not make, gives way to the stream's
		// own: the channel plays, as it did before preferences chose.
		if preferred && decision.HLS && !permitted(allowed, decision) {
			options.AudioStreamIndex = nil
			if !flaggedAudio(streams) {
				options.AudioStreamIndex = defaultAudio(streams)
			}
			decision = playback.Decide(request.DeviceProfile, described, options)
		}
		// A user who has their sound converted gets it for channels too,
		// as for videos (see soundConverted); a live stream is never cut
		// on a grid.
		if request.convertSound {
			converting := options
			convertSound(&converting)
			if converted := playback.Decide(request.DeviceProfile, described, converting); soundConverted(converted, decision, false, allowed) {
				decision, options = converted, converting
			}
		}
		// Commercial MPEG-TS uses a native, profile-supported HLS
		// compatibility path when it can keep the video and deliver AAC.
		// Never invent support for an app or bypass conversion permissions.
		if h.ChannelsOnly && addons.SubscriptionSourceID(version.Origin.Addon) && analysis.Format=="mpegts" {
			if compatible,ok:=commercialLiveAudioDecision(request.DeviceProfile,described,options,decision,allowed);ok {
				decision=compatible
			}
		}
		// With pause and rewind on, an app whose player keeps to an HLS
		// live window gets a channel it would play as it is over HLS
		// instead, its video copied, so that the channel's buffer serves
		// it (see hls.Manager.LivePlaylist). It plays as it is when its
		// profile takes no HLS with the video as it is.
		if _, hasVideo := playback.LiveVideo(analysis); decision.DirectPlay && hasVideo && h.Accounts.Settings().LiveTvBufferMinutes > 0 && windowApp(r) {
			buffered := options
			buffered.EnableDirectPlay, buffered.EnableDirectStream = false, false
			if repackaged := playback.Decide(request.DeviceProfile, described, buffered); repackaged.HLS && repackaged.Video == nil && permitted(allowed, repackaged) {
				decision, options = repackaged, buffered
			}
		}
	}
	if playback.DASH(analysis) && !decision.HLS {
		return MediaSourceInfo{}, false
	}
	if decision.HLS && !permitted(allowed, decision) {
		return MediaSourceInfo{}, false
	}
	// Above the user's bitrate limit, or taller than their quality group, a
	// stream plays only converted down to it.
	if beyondUserLimit(request, analysis.Bitrate, decision) || aboveGroup(request, analysis, decision) {
		return MediaSourceInfo{}, false
	}
	source.Container = cmp.Or(decision.Container, container)
	source.SupportsDirectPlay, source.SupportsDirectStream = decision.DirectPlay, decision.DirectPlay
	_, video := playback.LiveVideo(analysis)
	// Played as it is, a stream offers a lower quality when one would play
	// it converted, which a stream with video is over HLS (see lowerable).
	if decision.DirectPlay && video {
		lower, overHLS := lowerable(request.DeviceProfile, described, options, allowed)
		source.SupportsTranscoding = lower && overHLS
	}
	if decision.HLS && video {
		limit := request.MaxStreamingBitrate.value
		if limit <= 0 && request.DeviceProfile.MaxStreamingBitrate != nil {
			limit = *request.DeviceProfile.MaxStreamingBitrate
		}
		source.SupportsTranscoding = true
		source.TranscodingUrl = transcodingURL(r, channel.ID, id, version, analysis, streams, decision, limit, session, nil)
		source.TranscodingSubProtocol = "hls"
		source.TranscodingContainer = decision.Transcoding.Container
		describeConverted(request, analysis, source.MediaStreams, decision.Video)
	}
	if decision.AudioStreamIndex >= 0 {
		source.DefaultAudioStreamIndex = new(decision.AudioStreamIndex)
	}
	return source, true
}

// serveChannel serves a channel's stream to a player that plays it as it
// is: an HLS playlist is relayed, its files named through Polyfin, unless
// the player may be sent to the source; an MPEG-TS stream is relayed from
// its shared feed, or redirected to when that costs no connection (see
// playback.Service.ServeChannel). A DASH stream plays only converted.
// accepted is the grant streamAccess accepted the request with.
func (h *Handler) serveChannel(w http.ResponseWriter, r *http.Request, user accounts.User, channel library.Item, version library.Version, relay bool, accepted playback.Grant) {
	r = r.WithContext(playback.ForUser(r.Context(), user.ID))
	analysis, err := h.Playback.AnalyzeLive(r.Context(), version)
	if err != nil {
		http.Error(w, "source unavailable", http.StatusBadGateway)
		return
	}
	if playback.DASH(analysis) {
		w.WriteHeader(http.StatusUnsupportedMediaType)
		return
	}
	// PlaybackInfo never offers a stream taller than the user's quality
	// group as it is: this guards URLs kept, or made up.
	if !user.FitsGroup(videoHeight(analysis)) {
		h.Logger.Info("A channel's stream taller than the user's quality group was refused", "addon", version.AddonLog)
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if !playback.Manifest(analysis) {
		err = h.Playback.ServeChannel(w, r, version, relay)
	} else if relay {
		// The files the playlist names are the same play's.
		err = h.Playback.ServeLive(w, r, version, "", h.liveLink(r, channel.ID, h.filesGrantForRequest(r, accepted, user, version)))
	} else {
		err = h.Playback.Serve(w, r, version, playback.Delivery{})
	}
	if err != nil && r.Context().Err() == nil {
		h.Logger.Warn("A channel's stream could not be served", "addon", version.AddonLog, "error", err)
	}
}

// liveLink names the files a relayed playlist refers to: Polyfin's
// addresses, signed for the grant, so that they relay nothing else, with
// the file name the playlist gives (see playback.ServeLive).
func (h *Handler) liveLink(r *http.Request, channel accounts.ID, grant string) func(target, name string) string {
	base := baseURL(r) + "/Videos/" + channel.String() + "/live/"
	return func(target, name string) string {
		if h.SubscriptionUser!=nil{
			// A signed base64 URL is not confidential. Keep the native
			// playlist/file relay and conceal both target and filename.
			sealed := h.Playback.Signer().StableLink(grant, target)
			if sealed == "" { return "" }
			ext:=strings.ToLower(path.Ext(name))
			switch ext{case ".m3u8",".ts",".m4s",".mp4",".aac",".vtt",".key",".mp3",".webvtt":default:ext=""}
			q:=url.Values{grantParameter:{grant},"sealed":{sealed}}
			return base+"media"+ext+"?"+q.Encode()
		}
		q := url.Values{grantParameter: {grant}, "target": {base64.RawURLEncoding.EncodeToString([]byte(target))},
			"sign": {h.Playback.Signer().Link(grant, target)}}
		return base + url.PathEscape(name) + "?" + q.Encode()
	}
}

// liveFile relays a file a relayed playlist names, for the grant it was
// signed for: of a channel's stream, a video playing live, or a version
// analyzed as an HLS playlist (see playback.Service.Serve).
func (h *Handler) liveFile(w http.ResponseWriter, r *http.Request) {
	token := query(r, grantParameter)
	user, grant, stands := h.granted(r, token)
	var target []byte
	validLink:=false
	if stands{
		if h.SubscriptionUser!=nil{
			decoded,err:=h.Playback.Signer().OpenLink(token,query(r,"sealed"))
			target,validLink=[]byte(decoded),err==nil
		}else{
			decoded,err:=base64.RawURLEncoding.DecodeString(query(r,"target"))
			target,validLink=decoded,err==nil&&h.Playback.Signer().VerifyLink(token,string(decoded),query(r,"sign"))
		}
	}
	opened, ok := parseGUID(r.PathValue("itemId"))
	if !stands || !ok || !validLink {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	item, err := h.played(r.Context(), user, opened)
	if err != nil {
		processingError(w, http.StatusNotFound)
		return
	}
	version, err := h.Library.Version(r.Context(), user, item.ID, grant.Version)
	if err != nil || !h.playsLive(r.Context(), item, version) && !h.relaysPlaylist(r.Context(), version) {
		processingError(w, http.StatusNotFound)
		return
	}
	// The files of a playlist are its playback's: they keep its device's
	// place, or ask for one when the address was kept from an earlier one.
	if !h.admitPlay(w, r, user, grant.Device) {
		return
	}
	if err := h.Playback.ServeLive(w, r, version, string(target), h.liveLink(r, item.ID, token)); err != nil && r.Context().Err() == nil {
		h.Logger.Debug("A file of a relayed playlist could not be relayed", "addon", version.AddonLog, "error", err)
	}
}

// relaysPlaylist reports whether a version is relayed as an HLS
// playlist whose files are relayed too: analyzed as one (see
// playback.Service.Serve).
func (h *Handler) relaysPlaylist(ctx context.Context, version library.Version) bool {
	analysis, ok := h.Playback.Analyzed(ctx, version.ID)
	return ok && playback.HLS(analysis)
}

// livePlaylist serves the playlists of a channel converted by FFmpeg: the
// master playlist names live.m3u8, as Jellyfin's does for live TV, which
// lists the segments under hls/live.
func (h *Handler) livePlaylist(w http.ResponseWriter, r *http.Request, remux playback.Remux, name string) {
	var data []byte
	var err error
	if strings.EqualFold(name, "master") {
		var variant hls.Variant
		if variant, err = h.Playback.LiveVariant(r.Context(), remux); err == nil {
			var b strings.Builder
			variant.URI = "live.m3u8?" + r.URL.RawQuery
			err = hls.WriteMaster(&b, []hls.Variant{variant}, nil)
			data = []byte(b.String())
		}
	} else {
		data, err = h.Playback.LivePlaylist(r.Context(), remux, func(file string) string {
			return "hls/live/" + file + "?" + r.URL.RawQuery
		})
	}
	if err != nil {
		h.remuxError(w, r, remux, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}

// liveSegment serves a segment of a channel converted by FFmpeg.
func (h *Handler) liveSegment(w http.ResponseWriter, r *http.Request) {
	req, ok := h.remuxOf(w, r)
	if !ok {
		return
	}
	if !req.live || !strings.EqualFold(r.PathValue("playlistId"), "live") {
		processingError(w, http.StatusNotFound)
		return
	}
	file, err := h.Playback.LiveSegment(req.remux, r.PathValue("file"))
	if errors.Is(err, hls.ErrNotFound) || errors.Is(err, hls.ErrStopped) {
		processingError(w, http.StatusNotFound)
		return
	}
	if err != nil {
		if h.remuxError(w, r, req.remux, err) {
			h.streamFailed(r, req.user, req.item, req.remux.Device)
		}
		return
	}
	defer file.Close()
	contentType := "video/mp2t"
	if strings.HasSuffix(file.Name(), ".mp4") {
		contentType = "video/mp4"
	}
	w.Header().Set("Content-Type", contentType)
	http.ServeContent(w, r, "", time.Time{}, file)
}

// channelStream is the stream a channel's own identifier stands for at
// the stream route, as PlaybackInfo lists it: the one the device's last
// PlaybackInfo chose for the channel (see choseVersion), else the first a
// start tries (see livePlaybackInfo). It is the channel's identifier,
// which names the addon's first stream, when the streams cannot be listed.
func (h *Handler) channelStream(ctx context.Context, user accounts.User, device accounts.ID, channel library.Item) accounts.ID {
	if chosen, ok := h.chosenFor(device, channel.ID); ok {
		return chosen
	}
	versions, err := h.Library.Versions(ctx, user, channel.ID)
	if err != nil {
		return channel.ID
	}
	versions = slices.DeleteFunc(versions, func(v library.Version) bool { return h.Playback.Failed(v.ID) })
	if versions = h.inGroup(ctx, user, h.Playback.TallestFirst(ctx, versions)); len(versions) > 0 {
		return versions[0].ID
	}
	return channel.ID
}
