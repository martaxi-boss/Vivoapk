package jellyfin

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/mosaic"
)

type commercialEmblemContext struct{}

func (h *Handler) commercialViewEmblem(ctx context.Context,user accounts.User,id accounts.ID) string {
	if !h.ChannelsOnly || h.SubscriptionUser==nil || !h.SubscriptionUser(user) { return "" }
	if id==liveTvViewID {
		if has,err:=h.Library.HasChannels(ctx,user);err==nil && has { return mosaic.EmblemVivoLive }
		return ""
	}
	switch h.Library.SubscriptionLibraryType(ctx,user,id) {
	case "movies": return mosaic.EmblemVivoMovies
	case "tvshows": return mosaic.EmblemVivoSeries
	default: return ""
	}
}

// Keep provider identity and library IDs untouched. Only the native
// customer-facing library DTO's name and image change; menus and home
// sections therefore use the same name without rewriting their text.
func (h *Handler) commercialViewItem(ctx context.Context, user accounts.User, item library.Item) (library.Item, bool) {
	if item.Kind != library.KindLibrary {
		return item, false
	}
	emblem := h.commercialViewEmblem(ctx, user, item.ID)
	switch emblem {
	case mosaic.EmblemVivoLive:
		item.Name = "TV ao vivo"
	case mosaic.EmblemVivoMovies:
		item.Name = "Filmes"
	case mosaic.EmblemVivoSeries:
		item.Name = "Séries"
	default:
		return item, false
	}
	item.Images.Primary, item.WidePrimary = library.EmblemImage(emblem).URL(), true
	return item, true
}

// All browse routes use the same presentation projection, including the
// direct item details route (which can return a library from Library.Item,
// rather than through viewDto). Native item identity and state are intact.
func (h *Handler) commercialItemDto(ctx context.Context, user accounts.User, item library.Item, fields fieldSet, detail bool, state userState) BaseItemDto {
	item, commercial := h.commercialViewItem(ctx, user, item)
	dto := h.newItemDto(item, fields, detail, state)
	if commercial {
		dto.Name = item.Name
	}
	h.commercialEpisodeArtwork(user, item, &dto)
	return dto
}

// Jellyfin Web 12.4's landscape cards intentionally skip an episode's
// SeriesPrimaryImageTag/ParentPrimaryImageTag when it has no thumbnail.
// Its original getCardImageUrl also accepts a PrimaryImageItemId/Tag pair
// (used for search hints). Advertise that existing signed reference,
// not an invented episode image, after protectItemArtwork signed it for
// the series or season. Preserve real episode thumbnails and backdrops.
func (h *Handler) commercialEpisodeArtwork(user accounts.User, item library.Item, dto *BaseItemDto) {
	if !h.ChannelsOnly || h.SubscriptionUser == nil || !h.SubscriptionUser(user) ||
		item.Kind != library.KindEpisode || dto.ImageTags["Primary"] != "" {
		return
	}
	if dto.SeriesId != "" && dto.SeriesPrimaryImageTag != "" &&
		h.withoutDead(library.Images{Primary: item.SeriesPoster}).Primary != "" {
		dto.PrimaryImageItemId, dto.PrimaryImageTag = dto.SeriesId, dto.SeriesPrimaryImageTag
	} else if dto.ParentPrimaryImageItemId != "" && dto.ParentPrimaryImageTag != "" &&
		item.SeasonPoster != "" && h.withoutDead(library.Images{Primary: item.SeasonPoster}).Primary != "" {
		dto.PrimaryImageItemId, dto.PrimaryImageTag = dto.ParentPrimaryImageItemId, dto.ParentPrimaryImageTag
	}
	if dto.PrimaryImageTag != "" {
		dto.PrimaryImageAspectRatio = new(2.0 / 3.0)
	}
}

// Selects only a native library tile after existing subscriptionArtwork
// authorization and ownership checks. No new public artwork route.
func (h *Handler) commercialArtworkRequest(r *http.Request,user accounts.User,id accounts.ID,tag string) *http.Request {
	if !strings.EqualFold(r.PathValue("imageType"),"Primary") { return r }
	if tag!="" && tag!=library.ImageTag(library.EmblemImage(mosaic.EmblemVivoLive).URL()) &&
		tag!=library.ImageTag(library.EmblemImage(mosaic.EmblemVivoMovies).URL()) &&
		tag!=library.ImageTag(library.EmblemImage(mosaic.EmblemVivoSeries).URL()) { return r }
	if emblem:=h.commercialViewEmblem(r.Context(),user,id);emblem!="" &&
		(tag=="" || tag==library.ImageTag(library.EmblemImage(emblem).URL())) {
		return r.WithContext(context.WithValue(r.Context(),commercialEmblemContext{},emblem))
	}
	return r
}

type commercialChannelGroup struct {
	Id string
	Name string
	Count int
}

// Use the existing authorized native lineup and its order. Counts exclude
// hidden channels, and no separate catalog, provider call or EPG is used.
func commercialChannelGroups(channels []library.Item) []commercialChannelGroup {
	result:=make([]commercialChannelGroup,0)
	index:=make(map[string]int)
	for _,channel:=range channels {
		if channel.LiveGroupKey=="" {continue}
		if at,ok:=index[channel.LiveGroupKey];ok {
			result[at].Count++
		} else {
			index[channel.LiveGroupKey]=len(result)
			result=append(result,commercialChannelGroup{Id:channel.LiveGroupKey,Name:channel.LiveGroupName,Count:1})
		}
	}
	return result
}

// commercialCatalogueRefresh is a thin customer-facing adapter of the
// native IPTV Refresh used by Polyfin's administration. The source is
// the authenticated device's bound subscription, never a request parameter.
// The importer retains its original singleflight, backoff, transaction,
// authorization checks and catalogue invalidation. No new import job,
// player or provider credentials are exposed to the Web client.
func (h *Handler) commercialCatalogueRefresh(w http.ResponseWriter, r *http.Request) {
	c := callerFrom(r.Context())
	if !h.ChannelsOnly || h.SubscriptionUser == nil || h.IPTV == nil ||
		c.APIKey != nil || !h.SubscriptionUser(c.User) || c.User.Refused(h.now()) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	source, ok := accounts.SubscriptionSource(r.Context(), c.User.ID)
	if !ok {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	scope := addons.Personal(c.User.ID)
	_, retry, err := h.IPTV.SubscriptionCatalogueReady(r.Context(), c.User, source)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	before, err := h.IPTV.Source(r.Context(), scope, source)
	if err != nil || !before.Addon.Enabled {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	now := h.now()
	// Respect the native provider retry deadline and bound manual requests.
	// The importer itself deduplicates concurrent refreshes of this source.
	until := now
	if !retry {
		until = now.Add(time.Minute)
		if before.NextAt != nil && before.NextAt.After(now) {
			until = *before.NextAt
		}
	}
	if before.CheckedAt != nil && before.CheckedAt.Add(time.Minute).After(until) {
		until = before.CheckedAt.Add(time.Minute)
	}
	if until.After(now) {
		w.Header().Set("Retry-After", strconv.FormatInt(int64((until.Sub(now)+time.Second-1)/time.Second), 10))
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}
	// The original administration refresh also survives the initiating
	// HTTP connection. Bound the work; do not make a second scheduler.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 10*time.Minute)
	defer cancel()
	if err := h.IPTV.Refresh(ctx, scope, source, true); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	// Refresh records upstream failures instead of returning them.
	// Confirm a fresh complete publication, not just a successful request.
	ready, _, err := h.IPTV.SubscriptionCatalogueReady(ctx, c.User, source)
	if err != nil || !ready {
		w.WriteHeader(http.StatusConflict)
		return
	}
	after, err := h.IPTV.Source(ctx, scope, source)
	if err != nil || after.Error != "" || after.FetchedAt == nil ||
		(before.FetchedAt != nil && !after.FetchedAt.After(*before.FetchedAt)) {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, struct{ Updated bool }{true})
}
