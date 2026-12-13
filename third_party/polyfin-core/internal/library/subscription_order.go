package library

import (
	"context"
	"fmt"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/stremio"
)

// CommercialTitleOrder is a compact, request-independent projection of
// the native listing's sort fields. It contains no media addresses,
// artwork, credentials, descriptions or full item records.
type CommercialTitleOrder struct {
	Face, Folded, SortName, Name string
	ID accounts.ID
	Kind Kind
	Added, PremiereDate *time.Time
	Year int
	Rating float64
	CriticRating *float64
	Runtime time.Duration
	Rank int32
}

func (k CommercialTitleOrder) SortItem() Item {
	return Item{ID:k.ID, Kind:k.Kind, SortName:k.SortName, Added:k.Added,
		PremiereDate:k.PremiereDate, ProductionYear:k.Year, CommunityRating:k.Rating, Runtime:k.Runtime}
}

type catalogueVisitor interface {
	VisitCatalogue(context.Context, accounts.ID, string, string, string, []string, func(string, stremio.Meta) error) error
}

var _ catalogueVisitor = (*iptv.Service)(nil)

// The fast path is deliberately limited to the subscription's own native
// homogeneous movie/series libraries. Do not bypass rating restrictions,
// translated listings, explicit library caps, mixed libraries or any
// noncommercial source. Those keep the original native path.
func (s *Service) commercialOrderLibrary(ctx context.Context, user accounts.User, parent accounts.ID, genre string) (view, library, source, catalogueVisitor, bool, error) {
	if user.ProviderIssuer != accounts.MegaOTTIssuer { return view{},library{},source{},nil,false,nil }
	selected, scoped := accounts.SubscriptionSource(ctx,user.ID)
	if !scoped { return view{},library{},source{},nil,false,nil }
	v, err := s.view(ctx,user)
	if err != nil { return view{},library{},source{},nil,false,err }
	l, ok := v.library(parent)
	visit, supported := s.iptv.(catalogueVisitor)
	if !ok || !supported || l.addon.addon.ID != selected || !l.addon.addon.IPTV() ||
		(l.catalog.Type != "movie" && l.catalog.Type != "series") || l.mixed || l.skipLocal ||
		l.maxItems > 0 || v.narrows() || v.language != "" {
		return v,l,source{},nil,false,nil
	}
	src := l.catalogSource()
	if genre != "" {
		if l.genre != "" && genre != l.genre { return v,l,source{},nil,false,nil }
		src.genre = genre
	}
	return v,l,src,visit,true,nil
}

// CommercialOrderKeys streams the complete native catalogue, transforming
// small batches with the same titleItem and override machinery as
// Children. Only compact sort fields survive a batch. In particular it
// does not save tens of thousands of full item records to sort one page.
func (s *Service) CommercialOrderKeys(ctx context.Context, user accounts.User, parent accounts.ID, genre string) ([]CommercialTitleOrder, bool, error) {
	v,l,src,visit,ok,err := s.commercialOrderLibrary(ctx,user,parent,genre)
	if err != nil || !ok { return nil,ok,err }
	if opening(ctx) { s.openedLibrary(l) }
	const batchSize = 256
	var keys []CommercialTitleOrder
	items := make([]Item,0,batchSize)
	faces := make([]string,0,batchSize)
	var rank int32
	flush := func() {
		for i,item := range s.overridden(items) {
			if v.hidden.Hides(item) { continue }
			keys = append(keys,CommercialTitleOrder{Face:faces[i], Folded:NameKey(item), SortName:item.SortName,
				ID:item.ID, Kind:item.Kind, Name:item.Name, Added:item.Added, PremiereDate:item.PremiereDate,
				Year:item.ProductionYear, Rating:item.CommunityRating, CriticRating:item.CriticRating, Runtime:item.Runtime, Rank:rank})
			rank++
		}
		clear(items)
		items=items[:0]
		faces=faces[:0]
	}
	err=visit.VisitCatalogue(ctx,src.addon.addon.ID,src.catalog.Type,src.catalog.ID,src.genre,nil,func(face string, meta stremio.Meta) error {
		if err:=ctx.Err(); err!=nil { return err }
		item,_,err:=s.titleItem(l.addon,l.catalog,meta,l.item.ID,v.country)
		if err!=nil { return nil } // same unsupported title rule as libraryChildren
		items=append(items,item)
		faces=append(faces,face)
		if len(items)==batchSize { flush() }
		return nil
	})
	if err!=nil { return nil,true,err }
	flush()
	return keys,true,nil
}

// CommercialOrderItems rechecks the native subscription/library scope and
// visibility, then reads only the selected keys and saves the real native
// records of those items. Never turn a cached order key into a new route
// to an item outside the caller's current source or category.
func (s *Service) CommercialOrderItems(ctx context.Context, user accounts.User, parent accounts.ID, genre string, keys []CommercialTitleOrder) ([]Item,error) {
	if len(keys)==0 { return []Item{},nil }
	v,l,src,visit,ok,err:=s.commercialOrderLibrary(ctx,user,parent,genre)
	if err!=nil { return nil,err }
	if !ok { return nil,ErrNotFound }
	faces:=make([]string,len(keys))
	wanted:=make(map[string]accounts.ID,len(keys))
	for i,k:=range keys { faces[i]=k.Face; wanted[k.Face]=k.ID }
	items:=make([]Item,0,len(keys))
	records:=make([]record,0,len(keys))
	byFace:=make(map[string]int,len(keys))
	err=visit.VisitCatalogue(ctx,src.addon.addon.ID,src.catalog.Type,src.catalog.ID,src.genre,faces,func(face string,meta stremio.Meta)error{
		item,r,err:=s.titleItem(l.addon,l.catalog,meta,l.item.ID,v.country)
		if err!=nil { return err }
		if want,found:=wanted[face]; !found || want!=item.ID || v.hidden.Hides(item) { return ErrNotFound }
		if _,duplicate:=byFace[face];duplicate { return fmt.Errorf("commercial listing returned a repeated face") }
		byFace[face]=len(items)
		items=append(items,item)
		records=append(records,r)
		return nil
	})
	if err!=nil { return nil,err }
	if len(items)!=len(keys) { return nil,ErrNotFound }
	if err:=s.save(ctx,records);err!=nil { return nil,err }
	items=s.overridden(items)
	result:=make([]Item,len(keys))
	for i,key:=range keys { result[i]=items[byFace[key.Face]] }
	return result,nil
}

// SubscriptionLibraryType identifies a library of the caller's current
// authorized source, without comparing provider-controlled names.
func (s *Service) SubscriptionLibraryType(ctx context.Context, user accounts.User, id accounts.ID) string {
	selected,scoped:=accounts.SubscriptionSource(ctx,user.ID)
	if !scoped || user.ProviderIssuer!=accounts.MegaOTTIssuer { return "" }
	v,err:=s.view(ctx,user)
	if err!=nil { return "" }
	l,ok:=v.library(id)
	if !ok || l.addon.addon.ID!=selected || !l.addon.addon.IPTV() { return "" }
	return l.item.CollectionType
}
