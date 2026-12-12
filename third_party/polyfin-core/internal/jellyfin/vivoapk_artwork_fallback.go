package jellyfin

import (
	"bytes"
	"net/http"
	"strings"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
)

// A successful native image is streamed unchanged. Only a failed status
// is held back long enough to attempt an existing authorized image.
// No image bytes are buffered, no new route or provider URL is exposed.
type commercialArtworkAttempt struct {
	http.ResponseWriter
	status int
	body bytes.Buffer
}
func (a *commercialArtworkAttempt) WriteHeader(status int) {
	if a.status!=0{return}
	a.status=status
	if status<400{a.ResponseWriter.WriteHeader(status)}
}
func (a *commercialArtworkAttempt) Write(p []byte)(int,error) {
	if a.status==0{a.WriteHeader(http.StatusOK)}
	if a.status>=400{return a.body.Write(p)}
	return a.ResponseWriter.Write(p)
}
func restoreArtworkHeaders(dst,src http.Header) {
	for k:=range dst{delete(dst,k)}
	for k,v:=range src{dst[k]=append([]string(nil),v...)}
}
func commercialFallbackType(kind string) bool {
	return strings.EqualFold(kind,"Primary")||strings.EqualFold(kind,"Backdrop")||strings.EqualFold(kind,"Thumb")
}
func retryCommercialArtwork(status int)bool{
	// Never work around auth, throttling or provider Retry-After.
	return status==http.StatusNotFound||status==http.StatusGone||status==http.StatusBadGateway
}

type commercialFallbackImage struct{
	id accounts.ID
	kind, tag string
}

func (h *Handler) commercialArtworkWithFallback(w http.ResponseWriter,r *http.Request,user accounts.User,id accounts.ID,tag string){
	base:=w.Header().Clone()
	first:=&commercialArtworkAttempt{ResponseWriter:w}
	h.taggedArtwork(first,r,tag,false,true)
	if first.status<400{return}
	failed:=w.Header().Clone()
	if retryCommercialArtwork(first.status)&&r.Context().Err()==nil {
		// The original request has already passed the subscription device
		// grant and ownership gate. Derive fallback identities from its
		// native user-scoped item, never from an arbitrary supplied ID.
		items,err:=h.Library.ItemsOf(r.Context(),user,[]accounts.ID{id},[]library.Kind{library.KindMovie,library.KindSeries,library.KindEpisode})
		if err==nil&&len(items)==1&&items[0].ID==id{
			item:=items[0]
			images:=h.withoutDead(item.Images)
			var candidates []commercialFallbackImage
			add:=func(target accounts.ID,kind,source string){
				if target==(accounts.ID{})||source==""{return}
				if target==id&&strings.EqualFold(kind,r.PathValue("imageType")){return}
				fallbackTag:=library.ImageTag(source)
				if fallbackTag==tag{return}
				for _,c:=range candidates{if c.tag==fallbackTag{return}}
				candidates=append(candidates,commercialFallbackImage{target,kind,fallbackTag})
			}
			add(id,"Primary",images.Primary)
			if item.Kind==library.KindEpisode{
				add(item.SeriesID,"Primary",h.withoutDead(library.Images{Primary:item.SeriesPoster}).Primary)
				add(item.SeasonID,"Primary",h.withoutDead(library.Images{Primary:item.SeasonPoster}).Primary)
				add(item.SeriesID,"Backdrop",images.Backdrop)
			}else{
				add(id,"Backdrop",images.Backdrop)
				add(id,"Thumb",images.Thumb)
			}
			for n,candidate:=range candidates{
				if n>=2||r.Context().Err()!=nil{break}
				holder,own,err:=h.Library.OwnArtwork(r.Context(),candidate.id)
				if err!=nil{continue}
				if own{
					allowed,err:=h.Library.ReachesArtwork(r.Context(),user,holder)
					if err!=nil||!allowed{continue}
				}
				restoreArtworkHeaders(w.Header(),base)
				next:=r.Clone(r.Context())
				next.SetPathValue("itemId",candidate.id.String())
				next.SetPathValue("imageType",candidate.kind)
				next.SetPathValue("imageIndex","")
				// Conditional headers refer to the failed image, not its
				// alternative. The commercial writer keeps no-store.
				next.Header.Del("If-None-Match")
				next.Header.Del("If-Modified-Since")
				attempt:=&commercialArtworkAttempt{ResponseWriter:w}
				h.taggedArtwork(attempt,next,candidate.tag,false,true)
				if attempt.status>0&&attempt.status<400{return}
				if !retryCommercialArtwork(attempt.status){break}
			}
		}
	}
	restoreArtworkHeaders(w.Header(),failed)
	w.WriteHeader(first.status)
	if first.body.Len()>0{_,_=w.Write(first.body.Bytes())}
}
