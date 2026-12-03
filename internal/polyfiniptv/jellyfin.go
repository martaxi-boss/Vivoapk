package polyfiniptv

import (
 "context"
 "errors"
 "fmt"
 "strconv"
 "strings"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgtype"
)

// SQL projection of the original Polyfin title/line-up tables for Jellyfin's
// cross-library API. No extra materialised catalogue, no source URL.
type Item struct {
 ID pgtype.UUID
 Key,Kind,Name,Category,Number,Image,Extension,EPG,Modified string
 Added int64
 Year int
}

type ItemQuery struct {
 Kinds []string
 Term string
 Genres []string
 IDs,ExcludeIDs []pgtype.UUID
 Years []int32
 Prefix string
 Order string
 Desc bool
 Start,Limit int
}

var ErrWholeLiveLimit=errors.New("whole channel list exceeds limit")
var ErrAmbiguousItem=errors.New("ambiguous linked item")

// The original shownTitle, notGroupedAway, channelJoins and shownSQL
// conditions remain authoritative. The bridge only uses original provider
// groups and one channel per entry, never merged/custom stream sources.
const jellyfinItems = `WITH items AS (
 SELECT t.jellyfin_id AS id, t.key, CASE t.type WHEN 'movie' THEN 'Movie' ELSE 'Series' END AS kind,
 t.name, t.category, ''::text AS number, t.poster AS image, t.extension, ''::text AS epg,
 t.version AS modified, coalesce(extract(epoch FROM t.added)::bigint,0) AS added,
 coalesce(t.year,0) AS year, t.search AS search,
 CASE t.type WHEN 'movie' THEN 1 ELSE 2 END AS library_order, 0::int AS category_order, t.position::double precision AS position
 FROM iptv_titles t JOIN iptv_sources i ON i.addon_id=t.addon_id
 WHERE t.addon_id=$1 AND t.jellyfin_id IS NOT NULL AND `+shownTitle+` AND `+notGroupedAway+`
 UNION ALL
 SELECT e.jellyfin_id, e.key, 'TvChannel', coalesce(l.name,l.provider_name),coalesce(c.name,c.provider_name),
 coalesce(nullif(CASE WHEN l.number IS NULL AND i.numbering='provider' THEN l.provider_guide_number ELSE '' END,''),
 l.number::text,CASE WHEN i.numbering='provider' THEN l.provider_number::text END,''),
 coalesce(l.logo,l.provider_logo),'',l.guide_id,'',0::bigint,0,l.search,3,c.position,l.sort
 `+channelJoins+`
 JOIN iptv_entries e ON e.addon_id=l.addon_id AND e.key=l.id
 WHERE l.addon_id=$1 AND e.jellyfin_id IS NOT NULL AND i.live_tv AND i.channel_mode='original' AND `+shownSQL+`
 )`

const itemColumns="id,key,kind,name,category,number,image,extension,epg,modified,added,year"
func scanJellyfinItem(row pgx.CollectableRow)(Item,error){
 var x Item
 e:=row.Scan(&x.ID,&x.Key,&x.Kind,&x.Name,&x.Category,&x.Number,&x.Image,&x.Extension,&x.EPG,&x.Modified,&x.Added,&x.Year)
 return x,e
}

func itemFilter(source pgtype.UUID,q ItemQuery)(string,[]any){
 args:=[]any{source,q.Kinds}
 filter:=" FROM items WHERE kind=ANY($2::text[])"
 bind:=func(v any)string{args=append(args,v);return "$"+strconv.Itoa(len(args))}
 if q.Term!=""{filter+=" AND search LIKE "+bind(likePattern(q.Term))}
 if q.Genres!=nil{filter+=" AND lower(category)=ANY("+bind(q.Genres)+"::text[])"}
 if q.IDs!=nil{filter+=" AND id=ANY("+bind(q.IDs)+"::uuid[])"}
 if len(q.ExcludeIDs)>0{filter+=" AND NOT(id=ANY("+bind(q.ExcludeIDs)+"::uuid[]))"}
 if len(q.Years)>0{filter+=" AND year=ANY("+bind(q.Years)+"::int[])"}
 if q.Prefix!=""{filter+=" AND left(replace(id::text,'-',''),14)="+bind(q.Prefix)}
 return filter,args
}

func itemOrder(q ItemQuery,args *[]any)string{
 direction:=" ASC";if q.Desc{direction=" DESC"}
 switch q.Order{
 case "name":return " ORDER BY lower(name)"+direction+",id"+direction
 case "added":return " ORDER BY added"+direction+",id"+direction
 case "rank":
  *args=append(*args,Fold(strings.TrimSpace(q.Term)))
  p:="$"+strconv.Itoa(len(*args))
  // Jellyfin search hints: exact name, prefix, substring. Original
  // Polyfin Fold/likePattern still define the matching key.
  return " ORDER BY CASE WHEN search="+p+" THEN 1 WHEN left(search,length("+p+"))="+p+" THEN 2 ELSE 3 END,library_order,category_order,position,id"
 default:return " ORDER BY library_order,category_order,position,id"
 }
}

// Items does the count and page within one repeatable-read SQL snapshot.
// Limit -1 is the official client's unpaged live-TV request; cap as in
// the existing bridge rather than claiming a truncated list is complete.
func(s *Store) Items(ctx context.Context,source pgtype.UUID,q ItemQuery)([]Item,int,error){
 if !validScope(source)||q.Start<0||q.Limit < -1||q.Limit>20000{return nil,0,errors.New("invalid items query")}
 if len(q.Kinds)==0{return []Item{},0,nil}
 if q.Limit==-1&&(len(q.Kinds)!=1||q.Kinds[0]!="TvChannel"){return nil,0,errors.New("whole list is live TV only")}
 tx,e:=s.db.BeginTx(ctx,pgx.TxOptions{IsoLevel:pgx.RepeatableRead,AccessMode:pgx.ReadOnly})
 if e!=nil{return nil,0,e};defer tx.Rollback(ctx)
 filter,args:=itemFilter(source,q)
 var total int
 if e=tx.QueryRow(ctx,jellyfinItems+" SELECT count(*)"+filter,args...).Scan(&total);e!=nil{return nil,0,e}
 limit:=q.Limit
 if limit==-1{limit=max(0,total-q.Start);if limit>20000{return nil,0,ErrWholeLiveLimit}}
 if limit==0||q.Start>=total{if e=tx.Commit(ctx);e!=nil{return nil,0,e};return []Item{},total,nil}
 order:=itemOrder(q,&args)
 args=append(args,limit,q.Start)
 rows,e:=tx.Query(ctx,jellyfinItems+" SELECT "+itemColumns+filter+order+fmt.Sprintf(" LIMIT $%d OFFSET $%d",len(args)-1,len(args)),args...)
 if e!=nil{return nil,0,e}
 out,e:=pgx.CollectRows(rows,scanJellyfinItem);if e!=nil{return nil,0,e}
 if e=tx.Commit(ctx);e!=nil{return nil,0,e}
 return out,total,nil
}

func(s *Store) FindItem(ctx context.Context,source,id pgtype.UUID,kinds []string)(Item,bool,error){
 list,n,e:=s.Items(ctx,source,ItemQuery{Kinds:kinds,IDs:[]pgtype.UUID{id},Limit:2})
 if e!=nil{return Item{},false,e}
 if n>1{return Item{},false,ErrAmbiguousItem}
 if n==0{return Item{},false,nil}
 return list[0],true,nil
}
func(s *Store) LinkedParent(ctx context.Context,source pgtype.UUID,kind,prefix string)(Item,bool,error){
 if len(prefix)!=14{return Item{},false,errors.New("invalid linked prefix")}
 list,n,e:=s.Items(ctx,source,ItemQuery{Kinds:[]string{kind},Prefix:prefix,Limit:2})
 if e!=nil{return Item{},false,e};if n>1{return Item{},false,ErrAmbiguousItem};if n==0{return Item{},false,nil}
 return list[0],true,nil
}

func(s *Store) Facets(ctx context.Context,source pgtype.UUID,kinds []string)([]string,[]int32,error){
 if !validScope(source){return nil,nil,errors.New("invalid source")}
 var genres []string;var years []int32
 e:=s.db.QueryRow(ctx,jellyfinItems+` SELECT coalesce(array_agg(DISTINCT category) FILTER(WHERE category<>''),'{}'::text[]),
 coalesce(array_agg(DISTINCT year) FILTER(WHERE year>0),'{}'::int[]) FROM items WHERE kind=ANY($2::text[])`,source,kinds).Scan(&genres,&years)
 return genres,years,e
}

type RefreshState struct{Fetched,Due bool}
func(s *Store) RefreshState(ctx context.Context,source pgtype.UUID,now time.Time)(RefreshState,error){
 if !validScope(source){return RefreshState{},errors.New("invalid source")}
 var checked,retry,fetched,expiry *time.Time
 e:=s.db.QueryRow(ctx,"SELECT checked_at,next_try_at,fetched_at,authorized_until FROM iptv_sources WHERE addon_id=$1",source).Scan(&checked,&retry,&fetched,&expiry)
 if errors.Is(e,pgx.ErrNoRows){return RefreshState{Due:true},nil}
 if e!=nil{return RefreshState{},e}
 if expiry!=nil&&!now.Before(*expiry){return RefreshState{Due:true},nil}
 return RefreshState{Fetched:fetched!=nil,Due:Due(checked,retry,RefreshInterval,now)},nil
}
func(s *Store) DeleteSource(ctx context.Context,source pgtype.UUID)error{
 if !validScope(source){return errors.New("invalid source")}
 _,e:=s.db.Exec(ctx,"DELETE FROM iptv_sources WHERE addon_id=$1",source);return e
}
func(s *Store) PruneExpired(ctx context.Context,now time.Time)error{
 _,e:=s.db.Exec(ctx,"DELETE FROM iptv_sources WHERE authorized_until IS NOT NULL AND authorized_until<=$1",now);return e
}

// The existing XMLTV mapper needs only EPG-linked channels. Read them
// from one SQL snapshot, bounded by the original provider channel limit.
// These rows are request-scoped; no retained second live catalogue.
func(s *Store) GuideItems(ctx context.Context,source pgtype.UUID)([]Item,error){
 if !validScope(source){return nil,errors.New("invalid source")}
 rows,e:=s.db.Query(ctx,jellyfinItems+" SELECT "+itemColumns+" FROM items WHERE kind='TvChannel' AND epg<>'' ORDER BY library_order,category_order,position,id LIMIT 100001",source)
 if e!=nil{return nil,e}
 list,e:=pgx.CollectRows(rows,scanJellyfinItem)
 if len(list)>100000{return nil,ErrWholeLiveLimit}
 return list,e
}
