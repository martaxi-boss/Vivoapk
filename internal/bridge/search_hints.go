// Jellyfin SearchController v12.4 and Polyfin v0.100.1
// docs/jellyfin-api.md: use the subscriber's existing catalog, rank
// exact names before prefixes before substrings, and include only
// already-known episodes. No second index, catalogue or provider scan.
package bridge

import(
 "net/http"
 "sort"
 "strings"
)

func hintRank(name,term string)int{
 if name==term{return 1}
 if strings.HasPrefix(name,term){return 2}
 if strings.Contains(name,term){return 3}
 return 0
}

func(b *Bridge) searchHints(w http.ResponseWriter,r *http.Request,s *session){
 start,limit,ok:=page(r)
 term,present,e:=singleParam(r,"SearchTerm")
 term=strings.TrimSpace(term)
 if !ok||e!=nil||!present||term==""||len(term)>512{w.WriteHeader(400);return}
 fold:=strings.ToLower(term)
 hints:=[]map[string]any{}
 total:=0
 answer:=func(){
  if r.Context().Err()!=nil||s.ctx.Err()!=nil{failure(w,ErrDenied);return}
  writeJSON(w,200,map[string]any{"SearchHints":hints,"TotalRecordCount":total})
 }
 include,_,e:=singleParam(r,"IncludeItemTypes");if e!=nil{w.WriteHeader(400);return}
 exclude,_,e:=singleParam(r,"ExcludeItemTypes");if e!=nil{w.WriteHeader(400);return}
 media,_,e:=singleParam(r,"MediaTypes");if e!=nil{w.WriteHeader(400);return}
 includeMedia,hasMedia,e:=navigationBool(r,"includeMedia")
 if e!=nil{w.WriteHeader(400);return}
 movie,hasMovie,e:=navigationBool(r,"isMovie");if e!=nil{w.WriteHeader(400);return}
 series,hasSeries,e:=navigationBool(r,"isSeries");if e!=nil{w.WriteHeader(400);return}
 // These classifications are not reliably exposed by Xtream metadata.
 // Do not invent positive matches. No people/music/EPG hints are offered.
 for _,name:=range []string{"isNews","isKids","isSports"}{
  v,has,e:=navigationBool(r,name);if e!=nil{w.WriteHeader(400);return}
  if has&&v{answer();return}
 }
 if hasMedia&&!includeMedia||media!=""&&!containsCSV(media,"Video"){answer();return}
 accepts:=func(kind string)bool{
  return (include==""||containsCSV(include,kind))&&!containsCSV(exclude,kind)&&
   (!hasMovie||movie==(kind=="Movie"))&&(!hasSeries||series==(kind=="Series"))
 }
 parent,_,e:=singleParam(r,"ParentId");if e!=nil{w.WriteHeader(400);return};parent=clientGUID(parent)
 root:=parent==""||parent==b.rootID()
 movieView,seriesView:=b.viewID(s,"Movie"),b.viewID(s,"Series")
 // Parent constraints are evaluated on the current subscriber's view
 // or current known series/season. Foreign IDs never widen the search.
 useMovies:=accepts("Movie")&&(root||parent==movieView)
 useSeries:=accepts("Series")&&(root||parent==seriesView)
 useEpisodes:=accepts("Episode")&&parent!=movieView&&parent!=b.viewID(s,"TvChannel")
 var parts []*part
 var seriesPart *part
 for _,kind:=range []string{"Movie","Series"}{
  if kind=="Movie"&&!useMovies||kind=="Series"&&!useSeries&&!useEpisodes{continue}
  p,release,e:=b.catalogPart(r,s,kind);if e!=nil{catalogFailure(w,e);return}
  defer release()
  if kind=="Series"{seriesPart=p}
  if kind=="Movie"||useSeries{parts=append(parts,p)}
 }
 inPage:=func()bool{index:=total;total++;return index>=start&&len(hints)<limit}
 appendHint:=func(id,name,kind,image string,year int,extra func(map[string]any)){
  v:=map[string]any{"Id":id,"ItemId":id,"Name":name,"Type":kind,"MediaType":"Video","MatchedTerm":term,"IsFolder":kind=="Series"}
  if year>0{v["ProductionYear"]=year}
  if b.sourceFor(s).allowedArtwork(image){v["PrimaryImageTag"]=b.artTag(s,id,"primary")}
  if extra!=nil{extra(v)}
  hints=append(hints,v)
 }
 // Traverse the same immutable parts and folded names as catalogWindow.
 // Count all matches, construct only the requested page.
 if b.sqlCatalog!=nil{
  items,n,e:=b.catalogPage(r.Context(),s,parts,catalogFilter{term:fold},"rank",false,start,limit)
  if e!=nil{catalogFailure(w,e);return}
  total=n
  for _,x:=range items{appendHint(x.id,x.name,x.kind,x.image,x.year,nil)}
 }else{for rank:=1;rank<=3;rank++{
  for _,p:=range parts{
   for i,rec:=range p.records{
    if hintRank(p.str(rec.folded),fold)!=rank||!inPage(){continue}
    x:=p.item(uint32(i));appendHint(x.id,x.name,x.kind,x.image,x.year,nil)
   }
  }
 }}
 if useEpisodes&&seriesPart!=nil&&b.sqlCatalog!=nil{
  ctx,stop:=sqlContext(r.Context(),s);defer stop()
  constraint:=parent;if root||parent==seriesView{constraint=""}
  episodes,n,e:=b.sqlCatalog.store.EpisodeHints(ctx,sqlUUID(s.scope),b.now(),fold,constraint,max(0,start-total),max(0,limit-len(hints)))
  if e!=nil{catalogFailure(w,sqlError(e));return}
  total+=n
  for _,ep:=range episodes{appendHint(ep.ID,ep.Name,"Episode",ep.Image,0,func(v map[string]any){
   v["Series"]=ep.Series;v["IndexNumber"]=ep.Number;v["ParentIndexNumber"]=ep.Season
   if ep.Ticks>0{v["RunTimeTicks"]=ep.Ticks}
  })}
 }else if useEpisodes&&seriesPart!=nil{
  // Like Polyfin, search the details already loaded for opened series.
  // Validate the current catalog membership and provider revision before
  // exposing any child. Hold the detail lock only for in-memory work.
  b.details.mu.Lock()
  keys:=[]string{}
  for key,d:=range b.details.entries{
   if key.scope!=s.scope||!b.now().Before(d.until){continue}
   current,ok:=seriesPart.find(d.root.id);if !ok||current.modified!=d.root.modified{continue}
   if !root&&parent!=seriesView&&parent!=d.root.id{
    child,ok:=d.childIndex[parent];if !ok||!child.season{continue}
   }
   keys=append(keys,key.id)
  }
  sort.Strings(keys)
  for rank:=1;rank<=3;rank++{
   for _,id:=range keys{
    d:=b.details.entries[detailKey{s.scope,id}]
    season:=-1
    if !root&&parent!=seriesView&&parent!=d.root.id{season=d.seasons[d.childIndex[parent].index].number}
    for _,ep:=range d.episodes{
     if season>=0&&ep.season!=season||hintRank(strings.ToLower(ep.name),fold)!=rank||!inPage(){continue}
     appendHint(ep.id,ep.name,"Episode",ep.image,0,func(v map[string]any){
      v["Series"]=d.root.name;v["IndexNumber"]=ep.number;v["ParentIndexNumber"]=ep.season
      if ep.ticks>0{v["RunTimeTicks"]=ep.ticks}
     })
    }
   }
  }
  b.details.mu.Unlock()
 }
 answer()
}
