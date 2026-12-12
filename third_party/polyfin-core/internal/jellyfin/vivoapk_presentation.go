package jellyfin

import (
	"context"
	"net/http"
	"strings"

	"github.com/moodiness/polyfin/internal/accounts"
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

func (h *Handler) commercialViewItem(ctx context.Context,user accounts.User,item library.Item) library.Item {
	if item.Kind==library.KindLibrary {
		if emblem:=h.commercialViewEmblem(ctx,user,item.ID);emblem!="" {
			item.Images.Primary,item.WidePrimary=library.EmblemImage(emblem).URL(),true
		}
	}
	return item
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
