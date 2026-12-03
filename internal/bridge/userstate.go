// Minimal per-subscription user state. The Polyfin user-data and
// preference contracts use one bounded record, not its SQL database.
// No provider credentials, catalog entries or media are copied here.
package bridge

import (
 "encoding/hex"
 "encoding/json"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "sort"
 "strconv"
 "strings"
 "sync"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/clientprefs"
)

const maxStateAccounts=128
const maxStateMarks=2048
const maxStateFile int64=256<<10
type userMark struct {
 Kind string `json:"k"`
 Favorite bool `json:"f,omitempty"`
 Played bool `json:"p,omitempty"`
 Count int `json:"c,omitempty"`
 Position int64 `json:"t,omitempty"`
 Runtime int64 `json:"r,omitempty"`
 Last int64 `json:"l,omitempty"`
}
type markMap map[string]userMark
type storedDisplay struct{
 Value clientprefs.DisplayState
 Updated int64
}
// Version 1 extends the previous bare mark map. Keep that old encoding
// when no preferences are saved; both use the same private file/limit.
type accountState struct{
 Version int `json:"v"`
 Marks markMap `json:"marks"`
 Configuration *clientprefs.UserConfiguration `json:"configuration,omitempty"`
 Displays map[string]storedDisplay `json:"displays,omitempty"`
 Tracks map[string]clientprefs.TrackChoice `json:"tracks,omitempty"`
}
func emptyAccountState()accountState{return accountState{Version:1,Marks:markMap{}}}
func(v accountState) empty()bool{return len(v.Marks)==0&&v.Configuration==nil&&len(v.Displays)==0&&len(v.Tracks)==0}
func(v accountState) bytes()([]byte,error){
 if v.Version!=1||v.Marks==nil||len(v.Marks)>maxStateMarks||len(v.Displays)>maxDisplayPerUser||len(v.Tracks)>maxStateMarks{return nil,ErrLimit}
 var data []byte;var e error
 if v.Configuration==nil&&len(v.Displays)==0&&len(v.Tracks)==0{data,e=json.Marshal(v.Marks)}else{data,e=json.Marshal(v)}
 if e!=nil{return nil,ErrOrigin};if int64(len(data))>maxStateFile{return nil,ErrLimit}
 return data,nil
}
type userStateStore struct{
 mu sync.Mutex
 dir string
 accountLimit int
 entries map[string]accountState
 files map[string]bool
}
func newUserState()*userStateStore{return &userStateStore{accountLimit:maxStateAccounts,entries:map[string]accountState{},files:map[string]bool{}}}
func markKind(k string)bool{return containsCSV("Movie,Series,Season,Episode,TvChannel",k)}
func validMark(m userMark)bool{return markKind(m.Kind)&&m.Count>=0&&m.Count<=1000000&&m.Position>=0&&m.Position<=864000000000000&&m.Runtime>=0&&m.Runtime<=864000000000000&&m.Last>=0&&m.Last<=253402300799&&(m.Runtime==0||m.Position<=m.Runtime)}
func(m userMark) empty()bool{return !m.Favorite&&!m.Played&&m.Count==0&&m.Position==0&&m.Last==0}
func(b *Bridge) ConfigureState(dir string)error{
 if dir==""{return nil}
 if !filepath.IsAbs(dir){return ErrOrigin}
 real,e:=filepath.EvalSymlinks(dir);if e!=nil||real!=filepath.Clean(dir){return ErrOrigin}
 st,e:=os.Stat(real);if e!=nil||!st.IsDir()||st.Mode().Perm()!=0700{return ErrOrigin}
 entries,e:=os.ReadDir(real);if e!=nil{return ErrOrigin}
 files:=map[string]bool{}
 for _,d:=range entries{
  name:=d.Name()
  bound:=maxStateFile;if name==sessionStoreName||name==sessionQuarantineName||strings.HasPrefix(name,".pending-session-"){bound=maxSessionStoreBytes}
  i,e:=d.Info();if e!=nil||!i.Mode().IsRegular()||i.Mode().Perm()!=0600||i.Size()>bound{return ErrOrigin}
  if name==sessionStoreName||name==sessionQuarantineName{continue}
  if strings.HasPrefix(name,".pending-"){if e=os.Remove(filepath.Join(real,name));e!=nil{return ErrOrigin};continue}
  id:=strings.TrimSuffix(name,".json")
  if !strings.HasSuffix(name,".json")||!validID(id)||id!=strings.ToLower(id){return ErrOrigin}
  files[id]=true;if len(files)>b.state.accountLimit{return ErrLimit}
 }
 if e=b.configureSessions(real);e!=nil{return e}
 b.state.dir=real;b.state.files=files
 return nil
}
func(s *userStateStore) read(scope string)(accountState,error){
 if !s.files[scope]{return emptyAccountState(),nil}
 if s.dir==""{return accountState{},ErrOrigin}
 name:=filepath.Join(s.dir,scope+".json")
 st,e:=os.Lstat(name);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()!=0600||st.Size()>maxStateFile{return accountState{},ErrOrigin}
 f,e:=os.Open(name);if e!=nil{return accountState{},ErrOrigin};defer f.Close()
 data,e:=io.ReadAll(io.LimitReader(f,maxStateFile+1))
 if e!=nil||int64(len(data))>maxStateFile{return accountState{},ErrOrigin}
 var shape map[string]json.RawMessage
 if json.Unmarshal(data,&shape)!=nil||shape==nil{return accountState{},ErrOrigin}
 v:=emptyAccountState()
 if _,versioned:=shape["v"];versioned{
  if json.Unmarshal(data,&v)!=nil||v.Version!=1{return accountState{},ErrOrigin}
 }else if json.Unmarshal(data,&v.Marks)!=nil{return accountState{},ErrOrigin}
 if v.Marks==nil||len(v.Marks)>maxStateMarks||len(v.Displays)>maxDisplayPerUser||len(v.Tracks)>maxStateMarks{return accountState{},ErrOrigin}
 for id,m:=range v.Marks{if !validID(id)||id!=strings.ToLower(id)||!validMark(m){return accountState{},ErrOrigin}}
 if v.Configuration!=nil{
  raw,e:=json.Marshal(v.Configuration)
  if e!=nil||len(raw)>maxPreferenceBytes{return accountState{},ErrOrigin}
  if _,errs:=clientprefs.ParseConfiguration(raw);len(errs)!=0{return accountState{},ErrOrigin}
  // A persisted preference must never enable another authentication path.
  v.Configuration.EnableLocalPassword=false
 }
 for id,choice:=range v.Tracks{if !validID(id)||id!=strings.ToLower(id)||!validTrackChoice(choice){return accountState{},ErrOrigin}}
 for id,display:=range v.Displays{
  raw,e:=json.Marshal(display.Value)
  if !validID(id)||id!=strings.ToLower(id)||display.Updated<0||e!=nil||len(raw)>maxPreferenceBytes{return accountState{},ErrOrigin}
 }
 return v,nil
}
func(s *userStateStore) loadLocked(scope string)(accountState,error){
 if !validID(scope){return accountState{},ErrOrigin}
 if v,ok:=s.entries[scope];ok{return v,nil}
 if len(s.entries)>=s.accountLimit{
  for k,v:=range s.entries{if v.empty()||s.dir!=""&&s.files[k]{delete(s.entries,k);break}}
  if len(s.entries)>=s.accountLimit{return accountState{},ErrLimit}
 }
 v,e:=s.read(scope);if e!=nil{return accountState{},e}
 s.entries[scope]=v
 return v,nil
}
func(s *userStateStore) load(scope string)error{s.mu.Lock();defer s.mu.Unlock();_,e:=s.loadLocked(scope);return e}
func(s *userStateStore) snapshot(scope string)(markMap,error){
 s.mu.Lock();defer s.mu.Unlock()
 v,e:=s.loadLocked(scope);return v.Marks,e
}
// Every mutation, including preferences, uses this one atomic writer.
// Apply the same existing byte limit even when the optional directory
// is disabled, so RAM does not become an unbounded substitute for disk.
func(s *userStateStore) saveLocked(scope string,v accountState)error{
 data,e:=v.bytes();if e!=nil{return e}
 if s.dir!=""{
  if e=s.persist(scope,v.empty(),data);e!=nil{
   // Reload actual disk state on next access if rename succeeded
   // but the directory sync failed.
   delete(s.entries,scope);return e
  }
 }
 s.entries[scope]=v
 return nil
}
func(s *userStateStore) persist(scope string,empty bool,data []byte)error{
 if empty{
  if !s.files[scope]{return nil}
  if e:=os.Remove(filepath.Join(s.dir,scope+".json"));e!=nil{return ErrOrigin}
  delete(s.files,scope)
  return s.syncDir()
 }
 if !s.files[scope]&&len(s.files)>=s.accountLimit{return ErrLimit}
 f,e:=os.CreateTemp(s.dir,".pending-");if e!=nil{return ErrOrigin}
 name:=f.Name();defer os.Remove(name)
 if _,e=f.Write(data);e!=nil{f.Close();return ErrOrigin}
 if e=f.Sync();e!=nil{f.Close();return ErrOrigin}
 if e=f.Close();e!=nil{return ErrOrigin}
 if e=os.Rename(name,filepath.Join(s.dir,scope+".json"));e!=nil{return ErrOrigin}
 s.files[scope]=true
 return s.syncDir()
}
func(s *userStateStore) syncDir()error{
 d,e:=os.Open(s.dir);if e!=nil{return ErrOrigin};defer d.Close()
 if e=d.Sync();e!=nil{return ErrOrigin};return nil
}
// Copy-on-write only when a mark changes; page readers see immutable maps.
func(s *userStateStore) change(scope,id,kind string,edit func(*userMark))(userMark,error){
 s.mu.Lock();defer s.mu.Unlock()
 if !validID(id)||!markKind(kind){return userMark{},ErrOrigin}
 record,e:=s.loadLocked(scope);if e!=nil{return userMark{},e}
 prev:=record.Marks
 m:=prev[id];m.Kind=kind;edit(&m)
 if !validMark(m){return userMark{},ErrOrigin}
 if m==prev[id]{return m,nil}
 v:=make(markMap,len(prev)+1);for k,x:=range prev{v[k]=x}
 if m.empty(){delete(v,id)}else{v[id]=m}
 record.Marks=v
 if e=s.saveLocked(scope,record);e!=nil{return userMark{},e}
 return m,nil
}
func userDataDTO(id string,m userMark)map[string]any{
 v:=map[string]any{"Key":id,"ItemId":id,"IsFavorite":m.Favorite,"Played":m.Played,"PlayCount":m.Count,"PlaybackPositionTicks":m.Position}
 if m.Last>0{v["LastPlayedDate"]=time.Unix(m.Last,0).UTC()}
 if m.Runtime>0&&m.Position>0{v["PlayedPercentage"]=float64(m.Position)/float64(m.Runtime)*100}
 return v
}
func(b *Bridge) applyUserData(s *session,v map[string]any){
 id,_:=v["Id"].(string);if !validID(id){return}
 marks,e:=b.state.snapshot(s.stateScope());if e==nil{v["UserData"]=userDataDTO(id,marks[id])}
}
func(b *Bridge) authorizedMarkItem(r *http.Request,s *session,id string)(map[string]any,error){
 if !validID(id){return nil,errNotFound}
 if d,c,e:=b.resolveChild(r,s,id);e==nil{return b.childDTO(s,d,c),nil}else if e!=errNotFound{return nil,e}
 x,release,e:=b.findItem(r,s,id,false);if e!=nil{return nil,e};defer release()
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 return b.dto(s,x),nil
}
type markFilter struct{favorite,played,resume *bool}
func(f markFilter) empty()bool{return f.favorite==nil&&f.played==nil&&f.resume==nil}
func(f markFilter) positive()bool{return f.favorite!=nil&&*f.favorite||f.played!=nil&&*f.played||f.resume!=nil&&*f.resume}
func(f markFilter) matches(m userMark)bool{
 return (f.favorite==nil||*f.favorite==m.Favorite)&&(f.played==nil||*f.played==m.Played)&&(f.resume==nil||*f.resume==(m.Position>0&&!m.Played))
}
func parseMarkFilter(r *http.Request)(markFilter,error){
 var f markFilter
 for name,target:=range map[string]**bool{"IsFavorite":&f.favorite,"IsPlayed":&f.played,"IsResumable":&f.resume}{
  if raw:=query(r,name);raw!=""{v,e:=strconv.ParseBool(raw);if e!=nil{return f,ErrOrigin};*target=&v}
 }
 set:=func(target **bool,v bool)error{if *target!=nil&&**target!=v{return ErrOrigin};*target=&v;return nil}
 for _,k:=range splitFilter(query(r,"Filters")){
  var e error
  switch strings.ToLower(k){
  case "isfavorite":e=set(&f.favorite,true)
  case "isplayed":e=set(&f.played,true)
  case "isunplayed":e=set(&f.played,false)
  case "isresumable":e=set(&f.resume,true)
  default:return f,errUnsupported
  }
  if e!=nil{return f,e}
 }
 return f,nil
}
func(b *Bridge) fillMarkFilter(s *session,f *catalogFilter,m markFilter)error{
 if m.empty(){return nil}
 marks,e:=b.state.snapshot(s.stateScope());if e!=nil{return e}
 f.user=m;f.marks=map[[16]byte]userMark{}
 for id,v:=range marks{var k [16]byte;if n,e:=hex.Decode(k[:],[]byte(id));e==nil&&n==16{f.marks[k]=v}}
 return nil
}
func(b *Bridge) userStateRoute(w http.ResponseWriter,r *http.Request,s *session,parts []string,p string)bool{
 if r.Method=="GET"&&(p=="items/resume"||p=="useritems/resume"){
  yes:=true;b.markedList(w,r,s,markFilter{resume:&yes},false,true);return true
 }
 if r.Method=="GET"&&p=="items/latest"{b.latest(w,r,s);return true}
 if r.Method=="GET"&&p=="shows/nextup"{b.nextUp(w,r,s);return true}
 if len(parts)<2{return false}
 first:=strings.ToLower(parts[0]);id:=strings.ToLower(parts[1])
 action:=""
 switch first{
 case "userfavoriteitems","favoriteitems":action="favorite"
 case "userplayeditems","playeditems":action="played"
 case "useritems","items":if len(parts)==3&&strings.EqualFold(parts[2],"UserData"){action="data"}
 }
 if action==""{return false}
 remove:=r.Method=="DELETE"&&len(parts)==2||r.Method=="POST"&&len(parts)==3&&strings.EqualFold(parts[2],"Delete")&&action!="data"
 if action!="data"&&!(remove||r.Method=="POST"&&len(parts)==2)||action=="data"&&r.Method!="GET"&&r.Method!="POST"{w.WriteHeader(405);return true}
 dto,e:=b.authorizedMarkItem(r,s,id);if e!=nil{catalogFailure(w,e);return true}
 kind,_:=dto["Type"].(string);if !markKind(kind){w.WriteHeader(501);return true}
 if action=="data"&&r.Method=="GET"{
  marks,e:=b.state.snapshot(s.stateScope());if e!=nil{failure(w,e);return true};writeJSON(w,200,userDataDTO(id,marks[id]));return true
 }
 if action=="played"&&kind!="Movie"&&kind!="Episode"{w.WriteHeader(501);return true}
 now:=b.now().Unix()
 var update struct{IsFavorite,Played *bool;PlaybackPositionTicks *int64;PlayCount *int}
 if action=="data"{
  if e=decodeRequest(w,r,&update,16<<10);e!=nil||update.PlaybackPositionTicks!=nil&&(*update.PlaybackPositionTicks<0||*update.PlaybackPositionTicks>864000000000000)||update.PlayCount!=nil&&(*update.PlayCount<0||*update.PlayCount>1000000){w.WriteHeader(400);return true}
  if kind!="Movie"&&kind!="Episode"&&(update.Played!=nil||update.PlaybackPositionTicks!=nil||update.PlayCount!=nil){w.WriteHeader(501);return true}
 }
 if s.ctx.Err()!=nil{w.WriteHeader(401);return true}
 m,e:=b.state.change(s.stateScope(),id,kind,func(m *userMark){
  switch action{
  case "favorite":m.Favorite=!remove
  case "played":
   if !remove{if !m.Played&&m.Count<1000000{m.Count++};m.Played=true;m.Position=0;m.Last=now}else{m.Played=false;m.Count=0;m.Position=0;m.Last=0}
  case "data":
   if update.IsFavorite!=nil{m.Favorite=*update.IsFavorite}
   if update.Played!=nil{m.Played=*update.Played}
   if update.PlaybackPositionTicks!=nil{m.Position=*update.PlaybackPositionTicks;m.Last=now;if m.Runtime>0&&m.Position>m.Runtime{m.Runtime=0}}
   if update.PlayCount!=nil{m.Count=*update.PlayCount}
   if m.Played{m.Position=0}
  }
 })
 if e!=nil{failure(w,e);return true}
 b.notifyUserData(s,id)
 writeJSON(w,200,userDataDTO(id,m));return true
}
// Positive mark queries are naturally sparse. Revalidate each matching
// ID against the current entitlement, including on-demand child lookup.
func(b *Bridge) markedList(w http.ResponseWriter,r *http.Request,s *session,f markFilter,live,resume bool){
 start,limit,ok:=page(r);if !ok{w.WriteHeader(400);return}
 for _,name:=range []string{"Genres","GenreIds","Years","OfficialRatings","Tags","ExcludeItemTypes","PersonIds","StudioIds","MinCommunityRating","IsMissing","IsUnaired","IsInBoxSet","IsFolder","IsNotFolder"}{if query(r,name)!=""{w.WriteHeader(501);return}}
 if resume&&query(r,"Limit")==""{limit=20};if live&&query(r,"Limit")==""{limit=maxStateMarks}
 include:=query(r,"IncludeItemTypes");parent:=query(r,"ParentId");term:=strings.ToLower(query(r,"SearchTerm"));order:=strings.ToLower(query(r,"SortBy"))
 if order!=""&&!containsCSV("sortname,name,dateplayed,datecreated",order){w.WriteHeader(501);return}
 ids:=map[string]bool{};for _,id:=range splitFilter(query(r,"Ids")){if !validID(id){w.WriteHeader(400);return};ids[strings.ToLower(id)]=true}
 if mt:=query(r,"MediaTypes");mt!=""&&!containsCSV(mt,"Video"){writeJSON(w,200,result([]map[string]any{},0,start));return}
 marks,e:=b.state.snapshot(s.stateScope());if e!=nil{failure(w,e);return}
 type row struct{id string;m userMark;dto map[string]any}
 rows:=[]row{}
 for id,m:=range marks{
  if !f.matches(m)||len(ids)>0&&!ids[id]||order=="dateplayed"&&m.Last==0||live&&m.Kind!="TvChannel"||!live&&include!=""&&!containsCSV(include,m.Kind){continue}
  if resume&&m.Kind!="Movie"&&m.Kind!="Episode"{continue}
  if r.Context().Err()!=nil||s.ctx.Err()!=nil{failure(w,ErrOrigin);return}
  v,e:=b.authorizedMarkItem(r,s,id)
  if e==errNotFound{continue}
  if e!=nil{catalogFailure(w,e);return}
  name,_:=v["Name"].(string);if term!=""&&!strings.Contains(strings.ToLower(name),term){continue}
  if parent!=""&&v["ParentId"]!=parent&&v["SeriesId"]!=parent&&!(m.Kind=="Episode"&&parent==b.viewID(s,"Series")){continue}
  rows=append(rows,row{id,m,v})
 }
 desc:=strings.EqualFold(query(r,"SortOrder"),"Descending")||query(r,"SortOrder")==""&&(resume||order=="dateplayed")
 sort.Slice(rows,func(i,j int)bool{
  a,c:=rows[i],rows[j];cmp:=0
  switch order{
  case "dateplayed":if a.m.Last<c.m.Last{cmp=-1}else if a.m.Last>c.m.Last{cmp=1}
  case "datecreated":at,_:=a.dto["DateCreated"].(time.Time);ct,_:=c.dto["DateCreated"].(time.Time);if at.Before(ct){cmp=-1}else if at.After(ct){cmp=1}
  default:
   if resume{if a.m.Last<c.m.Last{cmp=-1}else if a.m.Last>c.m.Last{cmp=1}}else{cmp=strings.Compare(strings.ToLower(a.dto["Name"].(string)),strings.ToLower(c.dto["Name"].(string)))}
  }
  if cmp==0{cmp=strings.Compare(a.id,c.id)}
  if desc{return cmp>0};return cmp<0
 })
 out:=[]map[string]any{}
 for i:=min(start,len(rows));i<len(rows)&&len(out)<limit;i++{out=append(out,rows[i].dto)}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,result(out,len(rows),start))
}
func(b *Bridge) latest(w http.ResponseWriter,r *http.Request,s *session){
 _,limit,ok:=page(r);if !ok{w.WriteHeader(400);return};if query(r,"Limit")==""{limit=20}
 configuration,e:=b.state.configuration(s.stateScope());if e!=nil{failure(w,e);return}
 parts,release,e:=b.selectedPartsExcept(r,s,false,configuration.LatestItemsExcludes);if e!=nil{catalogFailure(w,e);return};defer release()
 f,e:=b.filters(r,s,parts);if e!=nil{catalogFailure(w,e);return}
 m,e:=parseMarkFilter(r);if e!=nil{catalogFailure(w,e);return}
 if m.played==nil&&configuration.HidePlayedInLatest{unplayed:=false;m.played=&unplayed}
 if e=b.fillMarkFilter(s,&f,m);e!=nil{failure(w,e);return}
 items,_,e:=b.catalogPage(r.Context(),s,parts,f,"added",true,0,limit)
 if e!=nil{catalogFailure(w,e);return}
 out:=[]map[string]any{};for _,x:=range items{out=append(out,b.dto(s,x))}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,out)
}

// Next Up is derived exclusively from recorded episode state and the
// current authorized series details. Unwatched catalogs are not imported.
func(b *Bridge) nextUp(w http.ResponseWriter,r *http.Request,s *session){
 start,limit,ok:=page(r);if !ok{w.WriteHeader(400);return};if query(r,"Limit")==""{limit=20}
 marks,e:=b.state.snapshot(s.stateScope());if e!=nil{failure(w,e);return}
 type recent struct{id string;last int64}
 recents:=[]recent{}
 for id,m:=range marks{if m.Kind=="Episode"&&m.Last>0&&(m.Played||m.Position>0){recents=append(recents,recent{id,m.Last})}}
 sort.Slice(recents,func(i,j int)bool{if recents[i].last!=recents[j].last{return recents[i].last>recents[j].last};return recents[i].id<recents[j].id})
 seen:=map[string]bool{};out:=[]map[string]any{};total:=0
 seriesID:=strings.ToLower(query(r,"SeriesId"));parent:=strings.ToLower(query(r,"ParentId"))
 if parent!=""&&parent!=b.viewID(s,"Series")&&parent!=seriesID{writeJSON(w,200,result(out,0,start));return}
 for _,v:=range recents{
  if r.Context().Err()!=nil||s.ctx.Err()!=nil{failure(w,ErrOrigin);return}
  d,c,e:=b.resolveChild(r,s,v.id)
  if e==errNotFound{continue};if e!=nil{catalogFailure(w,e);return}
  if c.season||seen[d.root.id]||seriesID!=""&&d.root.id!=seriesID{continue}
  seen[d.root.id]=true
  from:=c.index;if marks[v.id].Played{from++}
  for i:=from;i<len(d.episodes);i++{
   ep:=d.episodes[i];if marks[ep.id].Played{continue}
   if total>=start&&len(out)<limit{out=append(out,b.episodeDTO(s,d,ep))}
   total++;break
  }
 }
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,result(out,total,start))
}
