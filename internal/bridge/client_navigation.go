// Jellyfin navigation contracts from Polyfin v0.100.1
// internal/jellyfin/{users,root,browse,auxiliary,recordings}.go and
// internal/library/library.go (MIT; third_party/polyfin/LICENSE).
// The source of truth is the current subscriber's SQL catalogue in production,
// detail cache and user marks. No recording engine or second catalog.
package bridge

import (
 "net/http"
 "strings"
)

// Counts are informational, as in Polyfin's KnownPages: do not download
// a catalog merely to count it. Unlike its SQL store, only snapshots
// already retained and still valid are known here.
type navigationCounts struct {
 MovieCount,SeriesCount,EpisodeCount,ArtistCount,ProgramCount,TrailerCount int
 SongCount,AlbumCount,MusicVideoCount,BoxSetCount,BookCount,ItemCount int
}
func(c *navigationCounts) add(kind string,n int){
 switch kind{
 case "Movie":c.MovieCount+=n
 case "Series":c.SeriesCount+=n
 case "Episode":c.EpisodeCount+=n
 case "Program":c.ProgramCount+=n
 }
 c.ItemCount+=n
}
func navigationBool(r *http.Request,name string)(bool,bool,error){
 raw,present,e:=singleParam(r,name)
 if e!=nil||!present{return false,present,e}
 switch strings.ToLower(raw){
 case "true":return true,true,nil
 case "false":return false,true,nil
 default:return false,true,ErrOrigin
 }
}

func(b *Bridge) itemCounts(w http.ResponseWriter,r *http.Request,s *session){
 favorite,filter,e:=navigationBool(r,"isFavorite")
 if e!=nil{w.WriteHeader(400);return}
 var counts navigationCounts
 var marks markMap
 if filter{
  marks,e=b.state.snapshot(s.stateScope())
  if e!=nil{failure(w,e);return}
 }
 if filter&&favorite{
  // Resolve only actual saved favorite IDs, rechecking ownership.
  for id,m:=range marks{
   if !m.Favorite{continue}
   if r.Context().Err()!=nil||s.ctx.Err()!=nil{failure(w,ErrDenied);return}
   item,e:=b.authorizedMarkItem(r,s,id)
   if e==errNotFound{continue}
   if e!=nil{catalogFailure(w,e);return}
   kind,_:=item["Type"].(string)
   counts.add(kind,1)
  }
 }else if b.sqlCatalog!=nil{
  if e:=b.sqlNavigationCounts(r.Context(),s,&counts,marks,filter);e!=nil{catalogFailure(w,e);return}
 }else{
  // Lease existing snapshots: no cold download, no catalog copy.
  var series *part
  for _,kind:=range kinds{
   k:=cacheKey{s.scope,kind}
   p,e:=b.cachedPart(k)
   if e!=nil||p==nil{continue}
   defer b.releasePart(k,p)
   n:=len(p.records)
   if filter{
    for id,m:=range marks{
     if m.Favorite&&m.Kind==kind{if _,ok:=p.find(id);ok{n--}}
    }
   }
   counts.add(kind,n)
   if kind=="Series"{series=p}
  }
  // Child counts are known only for current series whose details have
  // already been loaded. Never import every series to count episodes.
  if series!=nil{
   b.details.mu.Lock()
   for key,d:=range b.details.entries{
    if key.scope!=s.scope||!b.now().Before(d.until){continue}
    if _,ok:=series.find(d.root.id);!ok{continue}
    seasons,episodes:=len(d.seasons),len(d.episodes)
    if filter{
     for id,m:=range marks{
      if !m.Favorite{continue}
      if child,ok:=d.childIndex[id];ok{if child.season{seasons--}else{episodes--}}
     }
    }
    counts.add("Season",seasons)
    counts.add("Episode",episodes)
   }
   b.details.mu.Unlock()
  }
 }
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,counts)
}

func(b *Bridge) navigationItem(r *http.Request,s *session,id string)(map[string]any,error){
 if !validID(id){return nil,errNotFound}
 if id==b.rootID(){return b.rootDTO(s),nil}
 for _,view:=range b.views(s){if view["Id"]==id{return view,nil}}
 item,e:=b.authorizedMarkItem(r,s,id)
 if e!=errNotFound{return item,e}
 // An EPG program's parent is its authorized channel.
 if strings.HasPrefix(id,programmePrefix){
  program,channel,_,e:=b.resolveProgram(r,s,id)
  if e!=nil{return nil,e}
  program["ParentId"]=channel.id
  return program,nil
 }
 return nil,errNotFound
}

// Polyfin's ancestors are nearest first, with a six-level bound.
// The existing season, series, view and root IDs are used unchanged.
func(b *Bridge) itemAncestors(w http.ResponseWriter,r *http.Request,s *session,id string){
 item,e:=b.navigationItem(r,s,id)
 if e!=nil{catalogFailure(w,e);return}
 out:=[]map[string]any{}
 seen:=map[string]bool{id:true}
 for parent,_:=item["ParentId"].(string);parent!=""&&len(out)<6;parent,_=item["ParentId"].(string){
  if seen[parent]{break};seen[parent]=true
  item,e=b.navigationItem(r,s,parent)
  if e==errNotFound{break}
  if e!=nil{catalogFailure(w,e);return}
  out=append(out,item)
 }
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,out)
}
func navigationLookup(parts []string,p string)bool{
 if p=="items/counts"||p=="search/hints"{return true}
 if len(parts)!=3{return false}
 switch strings.ToLower(parts[2]){
 case "ancestors","intros","collections","similar":return true
 }
 return false
}
func(b *Bridge) navigationRoute(w http.ResponseWriter,r *http.Request,s *session,parts []string,p string)bool{
 switch p{
 case "users":
  hidden,hasHidden,e:=navigationBool(r,"isHidden")
  disabled,hasDisabled,e2:=navigationBool(r,"isDisabled")
  if e!=nil||e2!=nil{w.WriteHeader(400);return true}
  // All subscribers are hidden and only the authenticated user is visible.
  // Never enumerate the other authenticated accounts on this bridge.
  out:=[]map[string]any{}
  if (!hasHidden||hidden)&&(!hasDisabled||!disabled){out=append(out,b.user(s))}
  writeJSON(w,200,out);return true
 case "items/counts":b.itemCounts(w,r,s);return true
 case "search/hints":b.searchHints(w,r,s);return true
 case "livetv/recordings","livetv/recordings/folders","livetv/timers","livetv/seriestimers":
  // As when Polyfin's recording engine is disabled: these are actually
  // empty. No recording folders, schedules or write endpoints are added.
  start:=0
  if p=="livetv/recordings"{var ok bool;start,_,ok=page(r);if !ok{w.WriteHeader(400);return true}}
  writeJSON(w,200,result([]map[string]any{},0,start));return true
 }
 if len(parts)!=3{return false}
 group,action:=strings.ToLower(parts[0]),strings.ToLower(parts[2])
 if group!="items"&&!(action=="similar"&&(group=="movies"||group=="shows")){return false}
 switch action{
 case "ancestors","intros","collections","similar":
  id:=parts[1]
  if !validID(id){w.WriteHeader(400);return true}
  if action=="ancestors"{b.itemAncestors(w,r,s,id);return true}
  // Polyfin returns no intros or collections when none exist, and no
  // similar titles when disabled. Authenticate the item before replying.
  start:=0
  if action=="collections"{var ok bool;start,_,ok=page(r);if !ok{w.WriteHeader(400);return true}}
  if _,e:=b.navigationItem(r,s,id);e!=nil{catalogFailure(w,e);return true}
  if s.ctx.Err()!=nil{w.WriteHeader(401);return true}
  writeJSON(w,200,result([]map[string]any{},0,start));return true
 }
 return false
}
