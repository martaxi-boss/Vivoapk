package jellyfin

import (
	"cmp"
	"context"
	"slices"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
)

type commercialOrder struct {
	parent accounts.ID
	genre string
	titles []library.CommercialTitleOrder
}

func compactNameOrder(parent accounts.ID, genre string, titles []library.CommercialTitleOrder) nameOrder {
	slices.SortFunc(titles,func(a,b library.CommercialTitleOrder) int {
		aa,bb:=a.SortItem(),b.SortItem()
		return library.CompareNames(&aa,&bb,a.Folded,b.Folded)
	})
	order:=nameOrder{commercial:&commercialOrder{parent,genre,titles}, whole:true, keys:make([]string,len(titles)), ranks:make([]int32,len(titles))}
	for i,title:=range titles { order.keys[i]=title.Folded;order.ranks[i]=title.Rank }
	return order
}

func (o nameOrder) length() int {
	if o.commercial!=nil { return len(o.commercial.titles) }
	return len(o.items)
}

func (o nameOrder) kindAt(i int) library.Kind {
	if o.commercial!=nil { return o.commercial.titles[i].Kind }
	return o.items[i].Kind
}

func (o nameOrder) size() int {
	if o.commercial==nil { return len(o.items)*nameOrderTitleSize }
	// Count the compact projection, its dates, strings and order arrays
	// conservatively. All orders still share the original 128 MiB cache.
	n:=o.length()*288
	for _,k:=range o.commercial.titles { n+=len(k.Face)+len(k.Folded)+len(k.SortName)+len(k.Name) }
	return n
}

func (o nameOrder) compactSortedBy(sort titleSort) nameOrder {
	titles:=o.commercial.titles
	var compare func(a,b int32)int
	switch sort.key {
	case "DateCreated":
		compare=func(a,b int32)int{
			aa,bb:=titles[a].SortItem(),titles[b].SortItem()
			tie:=cmp.Compare(o.ranks[b],o.ranks[a])
			if o.added { tie=-tie }
			return cmp.Or(compareDates(dateAdded(&aa),dateAdded(&bb)),tie)
		}
	case "PremiereDate":
		compare=func(a,b int32)int{return compareDates(titles[a].PremiereDate,titles[b].PremiereDate)}
	case "ProductionYear":
		compare=func(a,b int32)int{aa,bb:=titles[a].SortItem(),titles[b].SortItem();return cmp.Compare(productionYear(&aa),productionYear(&bb))}
	case "CommunityRating":
		compare=func(a,b int32)int{return cmp.Compare(titles[a].Rating,titles[b].Rating)}
	case "Runtime":
		compare=func(a,b int32)int{return cmp.Compare(titles[a].Runtime,titles[b].Runtime)}
	default:return o
	}
	places:=make([]int32,len(titles))
	for i:=range places{places[i]=int32(i)}
	if sort.namesAgainst { slices.Reverse(places) }
	slices.SortStableFunc(places,compare)
	o.places=places
	return o
}

func (o nameOrder) compactPage(keep func(library.Item)bool,start,limit int,descending bool)([]library.CommercialTitleOrder,int){
	keeps:=byKind(keep)
	result:=make([]library.CommercialTitleOrder,0,max(0,min(limit,o.length()-start)))
	total:=0
	for pos:=0;pos<o.length();pos++ {
		title:=o.commercial.titles[o.at(pos,descending)]
		if !keeps(title.Kind) { continue }
		if total>=start&&len(result)<limit{result=append(result,title)}
		total++
	}
	return result,total
}

func (h *Handler) orderedPage(ctx context.Context,user accounts.User,o nameOrder,keep func(library.Item)bool,start,limit int,descending bool)([]library.Item,int,error){
	if o.commercial==nil { found,total:=o.page(keep,start,limit,descending);return found,total,nil }
	keys,total:=o.compactPage(keep,start,limit,descending)
	items,err:=h.Library.CommercialOrderItems(ctx,user,o.commercial.parent,o.commercial.genre,keys)
	return items,total,err
}
