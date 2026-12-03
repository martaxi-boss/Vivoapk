// On-demand Xtream detail parsing follows Polyfin v0.100.1
// internal/iptv/vodserve.go (MIT; see third_party/polyfin/LICENSE).
package bridge

import (
 "context"
 "encoding/json"
 "net/http"
 "net/url"
 "sort"
 "strconv"
 "strings"
 "sync"
 "time"
)

// Exact source limits: Polyfin internal/iptv/vodserve.go.
const detailTTL=7*24*time.Hour
const maxDetailBytes int64=16<<20

type detailKey struct{scope,id string}
type detailCache struct{
 mu sync.Mutex
 entries map[detailKey]*detailEntry
 budget *resourceBudget
 gate chan struct{}
 next time.Time
}
type detailEntry struct{
 root catalogItem
 info itemInfo
 seasons []seasonItem
 episodes []episodeItem
 childIndex map[string]childRef
 cost int64
 until,last time.Time
}
type childRef struct{season bool;index int}
type seasonItem struct{id,name,image string;number,count int}
type episodeItem struct{id,key,name,extension,image,plot,date string;season,number int;ticks int64}
type itemInfo struct{
 plot,poster,backdrop,date,extension,genre,cast,director,tmdb,imdb string
 ticks int64
 rating float64
 hasRating bool
}
func first(values ...string)string{for _,v:=range values{if strings.TrimSpace(v)!=""{return strings.TrimSpace(v)}};return ""}
type detailWire struct{
 Plot,Description,Genre,Cast,Actors,Director,Cover string
 CoverBig string `json:"cover_big"`
 MovieImage string `json:"movie_image"`
 Released string `json:"releasedate"`
 Released2 string `json:"releaseDate"`
 Released3 string `json:"release_date"`
 AirDate string `json:"air_date"`
 Backdrop json.RawMessage `json:"backdrop_path"`
 Seconds wireText `json:"duration_secs"`
 Duration wireText
 Rating wireText
 TMDB wireText
 TMDBID wireText `json:"tmdb_id"`
 IMDB wireText
}
func object(raw json.RawMessage,out any)error{
 s:=strings.TrimSpace(string(raw))
 if s==""||s=="null"||s=="[]"{return nil}
 if !strings.HasPrefix(s,"{")||json.Unmarshal(raw,out)!=nil{return ErrOrigin}
 return nil
}
func ticks(seconds,clock string)int64{
 n,e:=strconv.ParseInt(seconds,10,64)
 if e!=nil||n<=0{
  v:=strings.Split(clock,":")
  if len(v)!=3{return 0}
  h,e1:=strconv.ParseInt(v[0],10,64);m,e2:=strconv.ParseInt(v[1],10,64);s,e3:=strconv.ParseInt(v[2],10,64)
  if e1!=nil||e2!=nil||e3!=nil||h<0||h>24000||m<0||m>59||s<0||s>59{return 0}
  n=h*3600+m*60+s
 }
 if n<=0||n>86400000{return 0}
 return n*10000000
}
func firstImage(raw json.RawMessage)string{
 var s string
 if json.Unmarshal(raw,&s)==nil{return s}
 var a []string
 if json.Unmarshal(raw,&a)==nil{for _,v:=range a{if v!=""{return v}}}
 return ""
}
func (v detailWire) info()itemInfo{
 rating,e:=strconv.ParseFloat(string(v.Rating),64)
 return itemInfo{plot:first(v.Plot,v.Description),poster:first(v.CoverBig,v.MovieImage,v.Cover),backdrop:firstImage(v.Backdrop),date:first(v.Released,v.Released2,v.Released3,v.AirDate),genre:v.Genre,cast:first(v.Cast,v.Actors),director:v.Director,tmdb:first(string(v.TMDB),string(v.TMDBID)),imdb:string(v.IMDB),ticks:ticks(string(v.Seconds),string(v.Duration)),rating:rating,hasRating:e==nil&&rating>=0&&rating<=10}
}
func infoCost(i itemInfo)int64{return int64(256+len(i.plot)+len(i.poster)+len(i.backdrop)+len(i.date)+len(i.extension)+len(i.genre)+len(i.cast)+len(i.director)+len(i.tmdb)+len(i.imdb))}
func validInfo(i itemInfo)bool{
 for _,s:=range []string{i.poster,i.backdrop,i.date,i.extension,i.genre,i.cast,i.director,i.tmdb,i.imdb}{if len(s)>4096{return false}}
 return len(i.plot)<=65536
}
type episodeWire struct{
 ID wireText
 Number wireText `json:"episode_num"`
 Title string
 Extension string `json:"container_extension"`
 Season wireText
 Info json.RawMessage
}
type seasonWire struct{
 Number wireText `json:"season_number"`
 Name,Cover string
 CoverBig string `json:"cover_big"`
}
func indexNumber(v string)(int,bool){n,e:=strconv.Atoi(v);return n,e==nil&&n>=0&&n<=100000}
func(p *Provider) details(ctx context.Context,a account,root catalogItem,id func(...string)string,retainedLimit int64)(*detailEntry,error){
 action,extra:="get_vod_info",url.Values{"vod_id":{root.key}}
 if root.kind=="Series"{action,extra="get_series_info",url.Values{"series_id":{root.key}}}else if root.kind!="Movie"{return nil,errNotFound}
 res,e:=p.request(ctx,a,action,extra);if e!=nil{return nil,e}
 type reply struct{Info,Seasons,Episodes json.RawMessage;Movie json.RawMessage `json:"movie_data"`}
 v,e:=decodeBounded(res,maxDetailBytes,func(d *json.Decoder)(reply,error){var v reply;e:=d.Decode(&v);return v,e});if e!=nil{return nil,e}
 if len(v.Info)==0{return nil,ErrOrigin}
 var wire detailWire
 if e=object(v.Info,&wire);e!=nil{return nil,e}
 root=cloneCatalogItem(root)
 out:=&detailEntry{root:root,info:wire.info(),childIndex:map[string]childRef{},seasons:[]seasonItem{},episodes:[]episodeItem{}}
 if !validInfo(out.info){return nil,ErrLimit}
 out.cost=1024+infoCost(out.info)+int64(len(root.id)+len(root.key)+len(root.name)+len(root.category)+len(root.image)+len(root.extension)+len(root.epg)+len(root.modified)+len(root.number))
 if root.kind=="Movie"{
  var movie struct{Extension string `json:"container_extension"`}
  if e=object(v.Movie,&movie);e!=nil{return nil,e}
  if len(movie.Extension)>128{return nil,ErrLimit}
  out.info.extension=first(movie.Extension,root.extension)
  return out,nil
 }
 if len(v.Episodes)==0||string(v.Episodes)=="null"{return nil,ErrOrigin}
 bySeason:=map[int]seasonItem{}
 var seasons []seasonWire
 if len(v.Seasons)>0&&string(v.Seasons)!="null"{
  if json.Unmarshal(v.Seasons,&seasons)!=nil{return nil,ErrOrigin}
  if len(seasons)>10000{return nil,ErrLimit}
 }
 for _,s:=range seasons{
  n,ok:=indexNumber(string(s.Number));if !ok{return nil,ErrOrigin}
  name:=first(s.Name,"Temporada "+strconv.Itoa(n));image:=first(s.CoverBig,s.Cover)
  if len(name)>4096||len(image)>4096{return nil,ErrLimit}
  if _,ok:=bySeason[n];ok{return nil,ErrOrigin}
  bySeason[n]=seasonItem{id:id("season",root.key,strconv.Itoa(n)),number:n,name:name,image:image}
  out.cost+=256+int64(len(name)+len(image))
 }
 add:=func(v episodeWire,group string)error{
  if len(out.episodes)>=maxTitles{return ErrLimit}
  key:=string(v.ID);if key==""||len(key)>128||strings.ContainsRune(key,0){return ErrOrigin}
  n,ok:=indexNumber(first(string(v.Season),group));if !ok{return ErrOrigin}
  if group!=""{g,ok:=indexNumber(group);if !ok||g!=n{return ErrOrigin}}
  ep,ok:=indexNumber(string(v.Number));if !ok{return ErrOrigin}
  var info detailWire
  if e:=object(v.Info,&info);e!=nil{return e}
  d:=info.info();if !validInfo(d){return ErrLimit}
  name:=first(v.Title,"Episódio "+strconv.Itoa(ep))
  if len(name)>4096||len(v.Extension)>128{return ErrLimit}
  eid:=id("episode",root.key,key)
  if _,ok:=out.childIndex[eid];ok{return ErrOrigin}
  out.childIndex[eid]=childRef{index:len(out.episodes)}
  out.episodes=append(out.episodes,episodeItem{id:eid,key:key,name:name,extension:v.Extension,image:d.poster,plot:d.plot,date:d.date,season:n,number:ep,ticks:d.ticks})
  s,ok:=bySeason[n];if !ok{s=seasonItem{id:id("season",root.key,strconv.Itoa(n)),number:n,name:"Temporada "+strconv.Itoa(n)};out.cost+=256}
  s.count++;bySeason[n]=s
  out.cost+=512+int64(len(key)+len(name)+len(v.Extension)+len(d.poster)+len(d.plot)+len(d.date))
  if out.cost>retainedLimit{return ErrLimit}
  return nil
 }
 var groups map[string][]episodeWire
 if json.Unmarshal(v.Episodes,&groups)==nil&&groups!=nil{
  for group,eps:=range groups{for _,ep:=range eps{if e=add(ep,group);e!=nil{return nil,e}}}
 }else{
  var nested [][]episodeWire
  if json.Unmarshal(v.Episodes,&nested)==nil&&nested!=nil{
   for _,eps:=range nested{for _,ep:=range eps{if e=add(ep,"");e!=nil{return nil,e}}}
  }else{
   var flat []episodeWire
   if json.Unmarshal(v.Episodes,&flat)!=nil||flat==nil{return nil,ErrOrigin}
   for _,ep:=range flat{if e=add(ep,"");e!=nil{return nil,e}}
  }
 }
 if out.cost>retainedLimit{return nil,ErrLimit}
 for _,s:=range bySeason{out.seasons=append(out.seasons,s)}
 sort.Slice(out.seasons,func(i,j int)bool{return out.seasons[i].number<out.seasons[j].number})
 sort.Slice(out.episodes,func(i,j int)bool{a,b:=out.episodes[i],out.episodes[j];if a.season!=b.season{return a.season<b.season};if a.number!=b.number{return a.number<b.number};return a.id<b.id})
 for i,s:=range out.seasons{out.childIndex[s.id]=childRef{season:true,index:i}}
 for i,ep:=range out.episodes{out.childIndex[ep.id]=childRef{index:i}}
 return out,nil
}
// Do not retain references into a large catalog arena after its lease ends.
func cloneCatalogItem(x catalogItem)catalogItem{
 x.id=strings.Clone(x.id);x.key=strings.Clone(x.key);x.name=strings.Clone(x.name);x.category=strings.Clone(x.category);x.number=strings.Clone(x.number);x.image=strings.Clone(x.image);x.extension=strings.Clone(x.extension);x.epg=strings.Clone(x.epg);x.modified=strings.Clone(x.modified)
 return x
}
func newDetailCache(budget *resourceBudget)*detailCache{return &detailCache{budget:budget,entries:map[detailKey]*detailEntry{},gate:make(chan struct{},1)}}
func(d *detailCache) removeLocked(k detailKey){if v:=d.entries[k];v!=nil{delete(d.entries,k);d.budget.release(v.cost)}}
func(b *Bridge) invalidateDetails(scope string){
 d:=b.details;d.mu.Lock();defer d.mu.Unlock()
 for k:=range d.entries{if k.scope==scope{d.removeLocked(k)}}
}
func(b *Bridge) pruneDetails(){
 d:=b.details;d.mu.Lock();defer d.mu.Unlock()
 for k,v:=range d.entries{if !b.now().Before(v.until){d.removeLocked(k)}}
}
func(b *Bridge) getDetails(r *http.Request,s *session,x catalogItem)(*detailEntry,error){
 if b.sqlCatalog!=nil{return b.getSQLDetails(r,s,x)}
 d:=b.details;k:=detailKey{s.scope,x.id}
 get:=func()*detailEntry{
  d.mu.Lock();defer d.mu.Unlock()
  if v:=d.entries[k];v!=nil&&b.now().Before(v.until)&&v.root.modified==x.modified{v.last=b.now();return v}
  d.removeLocked(k);return nil
 }
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 if v:=get();v!=nil{return v,nil}
 select{case d.gate<-struct{}{}:defer func(){<-d.gate}();case <-r.Context().Done():return nil,ErrOrigin;case <-s.ctx.Done():return nil,ErrDenied}
 if v:=get();v!=nil{return v,nil}
 // Same one-request-per-second host detail pacing as Polyfin. No
 // prefetch: only opening an item, its artwork, or a series page uses it.
 if wait:=time.Until(d.next);wait>0{
  timer:=time.NewTimer(wait);defer timer.Stop()
  select{case <-timer.C:case <-r.Context().Done():return nil,ErrOrigin;case <-s.ctx.Done():return nil,ErrDenied}
 }
 d.next=time.Now().Add(time.Second)
 ctx,cancel:=context.WithCancel(r.Context());defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 v,e:=b.sourceFor(s).details(ctx,s.account,x,func(parts ...string)string{return b.linkedChildID(s,x.id,parts...)},b.budget.limit)
 if e!=nil{if e==ErrDenied{b.revokeScope(s)};return nil,e}
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 v.until=b.now().Add(detailTTL);v.last=b.now()
 d.mu.Lock();defer d.mu.Unlock()
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 for key,p:=range d.entries{if !b.now().Before(p.until){d.removeLocked(key)}}
 for !d.budget.reserve(v.cost){
  var oldest detailKey;var victim *detailEntry
  for key,p:=range d.entries{if victim==nil||p.last.Before(victim.last){oldest,victim=key,p}}
  if victim==nil{return v,nil} // valid details may be served uncached when the shared pool is full
  d.removeLocked(oldest)
 }
 d.entries[k]=v
 return v,nil
}
func(b *Bridge) cachedDetails(s *session,id string)*detailEntry{
 d:=b.details;d.mu.Lock();defer d.mu.Unlock();v:=d.entries[detailKey{s.scope,id}]
 if v!=nil&&b.now().Before(v.until)&&s.ctx.Err()==nil{v.last=b.now();return v};return nil
}
func(b *Bridge) child(s *session,id string)(*detailEntry,childRef,bool){
 d:=b.details;d.mu.Lock();defer d.mu.Unlock()
 if s.ctx.Err()!=nil{return nil,childRef{},false}
 for k,v:=range d.entries{
  if k.scope!=s.scope||!b.now().Before(v.until){continue}
  if child,ok:=v.childIndex[id];ok{v.last=b.now();return v,child,true}
 }
 return nil,childRef{},false
}
func applyInfo(v map[string]any,i itemInfo){
 if i.plot!=""{v["Overview"]=i.plot}
 if i.ticks>0{v["RunTimeTicks"]=i.ticks}
 if i.extension!=""{v["Container"]=i.extension}
 if i.hasRating{v["CommunityRating"]=i.rating}
 if len(i.date)>=10{if d,e:=time.Parse("2006-01-02",i.date[:10]);e==nil{v["PremiereDate"]=d;v["ProductionYear"]=d.Year()}}
 providers:=map[string]string{}
 if i.tmdb!=""{providers["Tmdb"]=i.tmdb};if i.imdb!=""{providers["Imdb"]=i.imdb}
 if len(providers)>0{v["ProviderIds"]=providers}
}
func(b *Bridge) detailedDTO(s *session,d *detailEntry)map[string]any{
 v:=b.dto(s,d.root);applyInfo(v,d.info)
 if d.root.kind=="Series"{v["ChildCount"]=len(d.seasons)}
 b.setArt(s,v,d.root.id,first(d.info.poster,d.root.image),d.info.backdrop)
 return v
}
func(b *Bridge) seasonDTO(s *session,d *detailEntry,x seasonItem)map[string]any{
 v:=map[string]any{"Id":x.id,"Name":x.name,"Type":"Season","ServerId":b.serverID,"SeriesId":d.root.id,"SeriesName":d.root.name,"ParentId":d.root.id,"IndexNumber":x.number,"IsFolder":true,"ChildCount":x.count}
 b.setArt(s,v,x.id,x.image,"")
 b.applyUserData(s,v)
 return v
}
func(b *Bridge) episodeDTO(s *session,d *detailEntry,x episodeItem)map[string]any{
 seasonID:="";seasonName:=""
 for _,se:=range d.seasons{if se.number==x.season{seasonID,seasonName=se.id,se.name;break}}
 v:=map[string]any{"Id":x.id,"Name":x.name,"Type":"Episode","ServerId":b.serverID,"SeriesId":d.root.id,"SeriesName":d.root.name,"SeasonId":seasonID,"SeasonName":seasonName,"ParentId":seasonID,"ParentIndexNumber":x.season,"IndexNumber":x.number,"MediaType":"Video","IsFolder":false,"LocationType":"Remote","CanDownload":false}
 applyInfo(v,itemInfo{plot:x.plot,ticks:x.ticks,date:x.date,extension:x.extension})
 b.setArt(s,v,x.id,x.image,"")
 b.applyUserData(s,v)
 return v
}
func(b *Bridge) childDTO(s *session,d *detailEntry,c childRef)map[string]any{
 if c.season{return b.seasonDTO(s,d,d.seasons[c.index])}
 return b.episodeDTO(s,d,d.episodes[c.index])
}
func(b *Bridge) showChildren(w http.ResponseWriter,r *http.Request,s *session,id string,seasons bool){
 start,limit,ok:=page(r);if !ok{w.WriteHeader(400);return}
 x,release,e:=b.findItem(r,s,id,false);if e!=nil{catalogFailure(w,e);return};defer release()
 if x.kind!="Series"{w.WriteHeader(404);return}
 d,e:=b.getDetails(r,s,x);if e!=nil{catalogFailure(w,e);return}
 b.writeChildren(w,r,s,d,seasons,query(r,"SeasonId"),start,limit)
}
func(b *Bridge) writeChildren(w http.ResponseWriter,r *http.Request,s *session,d *detailEntry,seasons bool,seasonID string,start,limit int){
 if query(r,"Limit")==""{limit=max(len(d.episodes),len(d.seasons))}
 m,e:=parseMarkFilter(r);if e!=nil{catalogFailure(w,e);return}
 marks,e:=b.state.snapshot(s.stateScope());if e!=nil{failure(w,e);return}
 out:=[]map[string]any{};total:=0;season:=-1
 if seasonID!=""{
  child,ok:=d.childIndex[strings.ToLower(seasonID)];if !ok||!child.season{w.WriteHeader(404);return}
  season=d.seasons[child.index].number
 }
 if n:=query(r,"Season");n!=""{v,ok:=indexNumber(n);if !ok||season>=0&&season!=v{w.WriteHeader(400);return};season=v}
 if seasons{
  for _,x:=range d.seasons{if !m.matches(marks[x.id]){continue};if total>=start&&len(out)<limit{out=append(out,b.seasonDTO(s,d,x))};total++}
 }else{
  for _,x:=range d.episodes{if season>=0&&x.season!=season||!m.matches(marks[x.id]){continue};if total>=start&&len(out)<limit{out=append(out,b.episodeDTO(s,d,x))};total++}
 }
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,result(out,total,start))
}
