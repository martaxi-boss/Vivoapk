package bridge

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "errors"
 "io"
 "io/fs"
 "net/http"
 "net/url"
 "sort"
 "encoding/hex"
 "strconv"
 "strings"
 "sync"
 "time"
)

type Bridge struct {
 provider *Provider
 key []byte
 serverID,publicURL string
 now func()time.Time
 mu sync.Mutex
 sessions map[[32]byte]*session
 sessionFile string
 sessionRecords map[[32]byte]sessionRecord
 sessionLimit int
 loginWindow time.Time
 loginCount int
 loginClients map[string]*loginClient
 trustLoopbackProxy bool
 loginGate chan struct{}
 catalogMu sync.Mutex
 catalog map[cacheKey]*part
 loading map[cacheKey]chan struct{}
 fetchGate chan struct{}
 requestGate chan struct{}
 socketGate chan struct{}
 details *detailCache
 artGate chan struct{}
 media *mediaManager
 webFiles fs.FS
 fallbackFonts *fallbackFontSet
 guide *guideCache
 state *userStateStore
 budget *resourceBudget
 sqlCatalog *sqlCatalog
}
type cacheKey struct{scope,kind string}
const cacheTTL=15*time.Minute

func New(p *Provider,key []byte,publicURL string)(*Bridge,error){
 u,e:=url.Parse(publicURL)
 if p==nil||len(key)<32||e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Path!=""{return nil,errors.New("invalid bridge configuration")}
 budget:=newResourceBudget()
 return &Bridge{budget:budget,provider:p,key:append([]byte(nil),key...),serverID:stableID(key,"server",publicURL),publicURL:publicURL,now:time.Now,sessions:map[[32]byte]*session{},sessionLimit:maxSessions,loginClients:map[string]*loginClient{},loginGate:make(chan struct{},2),catalog:map[cacheKey]*part{},loading:map[cacheKey]chan struct{}{},fetchGate:make(chan struct{},2),requestGate:make(chan struct{},8),socketGate:make(chan struct{},maxSessions*clientSocketsPerSession),details:newDetailCache(budget),artGate:make(chan struct{},4),media:newMediaManager(budget),guide:newGuideCache(budget),state:newUserState()},nil
}
// Wait for capacity, as the existing catalog fetch gate does. A burst of
// Jellyfin requests must not be rejected just because another is in flight.
func (b *Bridge) acquireRequest(ctx context.Context) bool {
 if ctx.Err()!=nil{return false}
 select {
 case b.requestGate<-struct{}{}:
  if ctx.Err()!=nil{<-b.requestGate;return false}
  return true
 case <-ctx.Done():
  return false
 }
}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
func failure(w http.ResponseWriter,e error){if errors.Is(e,ErrDenied){w.WriteHeader(401)}else{w.WriteHeader(503)}}
func (b *Bridge) publicInfo()map[string]any{return map[string]any{"LocalAddress":b.publicURL,"ServerName":"VivoAPK","Version":"12.4.0","ProductName":jellyfinProduct,"OperatingSystem":"Linux","Id":b.serverID,"StartupWizardCompleted":true}}
func (b *Bridge) user(s *session)map[string]any{return map[string]any{"Name":s.account.name,"Id":s.uid,"ServerId":b.serverID,"HasPassword":true,"HasConfiguredPassword":true,"Configuration":b.userConfiguration(s),"Policy":map[string]any{"IsAdministrator":false,"IsDisabled":false,"IsHidden":true,"EnableRemoteAccess":true,"EnableUserPreferenceAccess":true,"EnableAllDevices":true,"EnableAllFolders":true,"EnableAllChannels":true,"EnableLiveTvAccess":true,"EnableMediaPlayback":b.media.probePath!="","EnablePlaybackRemuxing":b.media.remuxPath!="","EnableAudioPlaybackTranscoding":b.media.remuxPath!="","EnableVideoPlaybackTranscoding":b.media.probePath!=""&&b.media.remuxPath!=""&&b.media.videoCaps.h264,"EnableContentDownloading":false,"EnableMediaConversion":false,"EnableContentDeletion":false,"EnableLiveTvManagement":false,"EnableRemoteControlOfOtherUsers":false,"EnableSharedDeviceControl":false,"EnableCollectionManagement":false,"EnableSubtitleManagement":false,"EnablePublicSharing":false,"SyncPlayAccess":"None"}}}
func (b *Bridge) sessionInfo(s *session)map[string]any{
 s.mu.Lock();defer s.mu.Unlock()
 return b.sessionInfoLocked(s)
}
func (b *Bridge) sessionInfoLocked(s *session)map[string]any{
 mediaTypes:=[]string{};persistent:=true
 if s.caps!=nil{mediaTypes=append(mediaTypes,s.caps.mediaTypes...);persistent=s.caps.persistent}
 return map[string]any{"Id":s.id,"UserId":s.uid,"UserName":s.account.name,"ServerId":b.serverID,"Client":s.device.Client,"DeviceId":s.device.DeviceID,"DeviceName":s.device.Device,"ApplicationVersion":s.device.Version,"IsActive":true,"LastActivityDate":s.lastActivity.UTC(),"PlayableMediaTypes":mediaTypes,"SupportsRemoteControl":false,"Capabilities":map[string]any{"PlayableMediaTypes":mediaTypes,"SupportedCommands":[]string{},"SupportsMediaControl":false,"SupportsPersistentIdentifier":persistent},"PlayState":map[string]any{"CanSeek":false,"IsPaused":false,"RepeatMode":"RepeatNone","PlaybackOrder":"Default"},"AdditionalUsers":[]string{},"NowPlayingQueue":[]string{},"SupportedCommands":[]string{}}
}
func (b *Bridge) login(w http.ResponseWriter,r *http.Request){
 c:=readCredentials(r)
 var body struct{Username,Pw string}
 d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,8192))
 if !c.complete()||d.Decode(&body)!=nil||strings.TrimSpace(body.Username)==""||body.Pw==""||len(body.Username)>256||len(body.Pw)>512||strings.ContainsRune(body.Username,0){w.WriteHeader(400);return}
 var tail any
 if d.Decode(&tail)!=io.EOF{w.WriteHeader(400);return}
 select{case b.loginGate<-struct{}{}:defer func(){<-b.loginGate}();default:w.WriteHeader(429);return}
 now:=b.now()
 address:=b.loginAddress(r)
 if !b.admitLogin(address,now){w.WriteHeader(429);return}
 a:=account{name:body.Username,password:body.Pw}
 source,binding,ent,e:=b.loginSource(r.Context(),a,c,r.UserAgent(),now);if e!=nil{if errors.Is(e,ErrDenied){b.failedLogin(address,b.now())};failure(w,e);return}
 now=b.now();if !ent.expiry.IsZero()&&!now.Before(ent.expiry){w.WriteHeader(401);return}
 token,e:=newAccessToken();if e!=nil{w.WriteHeader(503);return}
 id,e:=randomToken();if e!=nil{w.WriteHeader(503);return}
 c.Token=""
 ctx,cancel:=context.WithCancel(context.Background())
 s:=&session{account:a,device:c,provider:source,binding:binding,id:id[:32],tokenHash:sha256.Sum256([]byte(token)),auth:ent,checked:now,created:now,lastActivity:now,ctx:ctx,cancel:cancel}
 b.sessionIdentity(s)
 if e=b.state.load(s.stateScope());e!=nil{cancel();failure(w,e);return}
 // The periodic Sweep expires idle sessions. Do not inspect mutable
 // activity timestamps while holding b.mu (session lock comes first).
 b.mu.Lock()
 var retired []*session
 for _,old:=range b.sessions{
  if old.uid==s.uid&&(old.device.DeviceID==s.device.DeviceID||old.stateScope()!=s.stateScope()){retired=append(retired,old)}
 }
 if len(b.sessions)-len(retired)>=b.sessionLimit{b.mu.Unlock();cancel();w.WriteHeader(503);return}
 if e=b.recordLoginLocked(s,retired);e!=nil{b.mu.Unlock();cancel();w.WriteHeader(503);return}
 for _,old:=range retired{delete(b.sessions,old.tokenHash);old.cancel()}
 b.sessions[s.tokenHash]=s
 b.mu.Unlock()
 for _,old:=range retired{b.dropUnusedCatalog(old.scope)}
 if b.sqlCatalog!=nil{b.queueSQLRefresh(s)}
 writeJSON(w,200,map[string]any{"User":b.user(s),"SessionInfo":b.sessionInfo(s),"AccessToken":token,"ServerId":b.serverID})
}

// Sweep discards expired sessions and their catalogs even without a request.
func (b *Bridge) Sweep(){
 b.mu.Lock();ss:=make([]*session,0,len(b.sessions));for _,s:=range b.sessions{ss=append(ss,s)};b.mu.Unlock()
 for _,s:=range ss{s.mu.Lock();if s.expired(b.now()){b.deleteSession(s)};s.mu.Unlock()}
 b.pruneLoginClients(b.now())
 b.pruneDetails()
 b.media.prune(b.now())
 b.guide.prune(b.now())
 if b.sqlCatalog!=nil{b.sweepSQL(ss)}
 b.catalogMu.Lock();defer b.catalogMu.Unlock()
 b.pruneCatalogLocked()
}
func(b *Bridge) removePartLocked(k cacheKey){if p:=b.catalog[k];p!=nil{delete(b.catalog,k);b.budget.release(p.cost)}}
// Call only with catalogMu held. A leased snapshot remains accounted for
// until its final reader releases it, even after expiry or revocation.
func (b *Bridge) pruneCatalogLocked(){
 for k,p:=range b.catalog{if p.refs==0&&(p.invalid||!b.now().Before(p.until)){b.removePartLocked(k)}}
}
func (b *Bridge) invalidateCatalog(scope string){
 if b.sqlCatalog!=nil{b.deleteSQLCatalog(scope)}
 b.invalidateDetails(scope)
 b.media.revoke(scope)
 b.guide.invalidate(scope)
 b.catalogMu.Lock();defer b.catalogMu.Unlock()
 for k,p:=range b.catalog{if k.scope==scope{p.invalid=true}}
 b.pruneCatalogLocked()
}
func (b *Bridge) dropUnusedCatalog(scope string){
 b.mu.Lock();defer b.mu.Unlock()
 for _,s:=range b.sessions{if s.scope==scope&&s.ctx.Err()==nil{return}}
 b.invalidateCatalog(scope)
}
func (b *Bridge) releasePart(k cacheKey,p *part){
 b.catalogMu.Lock();defer b.catalogMu.Unlock()
 p.refs--
 if p.refs==0&&(p.invalid||!b.now().Before(p.until))&&b.catalog[k]==p{b.removePartLocked(k)}
}
func (b *Bridge) cachedPart(k cacheKey)(*part,error){
 b.catalogMu.Lock();defer b.catalogMu.Unlock()
 p:=b.catalog[k]
 if p==nil{return nil,nil}
 if p.invalid||!b.now().Before(p.until){
  if p.refs>0{return nil,ErrLimit}
  b.removePartLocked(k);return nil,nil
 }
 p.refs++;p.lastUse=b.now()
 return p,nil
}
func (b *Bridge) catalogPart(r *http.Request,s *session,kind string)(*part,func(),error){
 if b.sqlCatalog!=nil{
  if e:=b.ensureSQL(r.Context(),s,true);e!=nil{return nil,nil,e}
  return &part{kind:kind},func(){},nil
 }
 k:=cacheKey{s.scope,kind}
 get:=func()(*part,func(),error){
  if s.ctx.Err()!=nil{return nil,nil,ErrDenied}
  p,e:=b.cachedPart(k)
  if e!=nil||p==nil{return nil,nil,e}
  if s.ctx.Err()!=nil{b.releasePart(k,p);return nil,nil,ErrDenied}
  return p,func(){b.releasePart(k,p)},nil
 }
 if p,release,e:=get();p!=nil||e!=nil{return p,release,e}
 select{case b.fetchGate<-struct{}{}:defer func(){<-b.fetchGate}();case <-r.Context().Done():return nil,nil,ErrOrigin;case <-s.ctx.Done():return nil,nil,ErrDenied}
 // Coalesce loads of the same subscription and part, even with two slots.
 b.catalogMu.Lock()
 if f:=b.loading[k];f!=nil{
  b.catalogMu.Unlock()
  select{case <-f:case <-r.Context().Done():return nil,nil,ErrOrigin;case <-s.ctx.Done():return nil,nil,ErrDenied}
  if p,release,e:=get();p!=nil||e!=nil{return p,release,e}
  return nil,nil,ErrOrigin
 }
 if p:=b.catalog[k];p!=nil&&!p.invalid&&b.now().Before(p.until){
  p.refs++;p.lastUse=b.now();b.catalogMu.Unlock()
  if s.ctx.Err()!=nil{b.releasePart(k,p);return nil,nil,ErrDenied}
  return p,func(){b.releasePart(k,p)},nil
 }
 flight:=make(chan struct{});b.loading[k]=flight;b.catalogMu.Unlock()
 defer func(){b.catalogMu.Lock();delete(b.loading,k);close(flight);b.catalogMu.Unlock()}()
 ctx,cancel:=context.WithCancel(r.Context());defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 p,e:=b.sourceFor(s).load(ctx,s.account,kind,func(t,k string)string{return stableID(b.key,"item",s.itemScope(),t,k)},b.budget.limit)
 if e!=nil{if errors.Is(e,ErrDenied){b.revokeScope(s)};return nil,nil,e}
 if s.ctx.Err()!=nil{return nil,nil,ErrDenied}
 p.until=b.now().Add(cacheTTL);p.lastUse=b.now()
 b.catalogMu.Lock();defer b.catalogMu.Unlock()
 if s.ctx.Err()!=nil{return nil,nil,ErrDenied}
 b.pruneCatalogLocked()
 if b.catalog[k]!=nil{return nil,nil,ErrLimit}
 for !b.budget.reserve(p.cost){
  var oldest cacheKey;var victim *part
  for key,v:=range b.catalog{
   if v.refs>0{continue}
   // Prefer retaining the other libraries of the requesting subscription.
   if victim==nil||(oldest.scope==k.scope&&key.scope!=k.scope)||((oldest.scope==k.scope)==(key.scope==k.scope)&&v.lastUse.Before(victim.lastUse)){oldest,victim=key,v}
  }
  if victim==nil{return nil,nil,ErrLimit}
  b.removePartLocked(oldest)
 }
 p.refs=1;b.catalog[k]=p
 return p,func(){b.releasePart(k,p)},nil
}
func (b *Bridge) viewID(s *session,kind string)string{return stableID(b.key,"view",s.uid,kind)}
var kinds=[]string{"Movie","Series","TvChannel"}
func (b *Bridge) views(s *session)[]map[string]any{
 v:=[]map[string]any{}
 for i,k:=range kinds{
  name:=[]string{"Filmes","Séries","TV em direto"}[i]
  typ:=[]string{"movies","tvshows","livetv"}[i]
  itemType:="CollectionFolder";if k=="TvChannel"{itemType="UserView"}
  v=append(v,map[string]any{"Id":b.viewID(s,k),"ServerId":b.serverID,"Name":name,"Type":itemType,"CollectionType":typ,"ParentId":b.rootID(),"IsFolder":true})
 }
 return v
}
func result(items []map[string]any,total,start int)map[string]any{return map[string]any{"Items":items,"TotalRecordCount":total,"StartIndex":start}}
func (b *Bridge) dto(s *session,x catalogItem)map[string]any{
 v:=map[string]any{"Id":x.id,"ServerId":b.serverID,"Name":x.name,"SortName":x.name,"Type":x.kind,"ParentId":b.viewID(s,x.kind),"IsFolder":x.kind=="Series","MediaType":"Video","LocationType":"Remote","CanDownload":false}
 if x.category!=""{v["Genres"]=[]string{x.category};v["GenreItems"]=[]map[string]string{{"Id":b.genreID(s,x.category),"Name":x.category}}}
 if x.added>0{v["DateCreated"]=time.Unix(x.added,0).UTC()}
 if x.year>0{v["ProductionYear"]=x.year}
 if x.extension!=""{v["Container"]=x.extension}
 if x.kind=="TvChannel"{v["ChannelType"]="TV";v["ChannelNumber"]=x.number;v["Number"]=x.number}
 b.setArt(s,v,x.id,x.image,"")
 b.applyUserData(s,v)
 return v
}
func page(r *http.Request)(int,int,bool){
 parse:=func(name string,def int)(int,bool){v:=query(r,name);if v==""{return def,true};n,e:=strconv.Atoi(v);return n,e==nil&&n>=0}
 start,ok:=parse("StartIndex",0);limit,ok2:=parse("Limit",100)
 return start,limit,ok&&ok2&&limit<=5000
}
func containsCSV(csv,value string)bool{for _,v:=range strings.Split(csv,","){if strings.EqualFold(strings.TrimSpace(v),value){return true}};return false}
func (b *Bridge) genreID(s *session,name string)string{return stableID(b.key,"genre",s.uid,strings.ToLower(name))}
func (b *Bridge) selectedParts(r *http.Request,s *session,live bool)([]*part,func(),error){
 return b.selectedPartsExcept(r,s,live,nil)
}
func (b *Bridge) selectedPartsExcept(r *http.Request,s *session,live bool,exclude []string)([]*part,func(),error){
 parent:=query(r,"ParentId");include:=query(r,"IncludeItemTypes")
 if include!=""{for _,t:=range strings.Split(include,","){if !containsCSV("Movie,Series,TvChannel",t){return nil,nil,errUnsupported}}}
 matched:=parent==""
 var parts []*part;var releases []func()
 release:=func(){for _,f:=range releases{f()}}
 for _,kind:=range kinds{
  if parent==b.viewID(s,kind){matched=true}
  if parent==""&&containsViewID(exclude,b.viewID(s,kind)){continue}
  if live&&kind!="TvChannel"||!live&&kind=="TvChannel"&&parent==""&&!containsCSV(include,kind)||parent!=""&&parent!=b.viewID(s,kind)||include!=""&&!containsCSV(include,kind){continue}
  p,f,e:=b.catalogPart(r,s,kind);if e!=nil{release();return nil,nil,e}
  parts=append(parts,p);releases=append(releases,f)
 }
 if !matched{release();return nil,nil,errNotFound}
 return parts,release,nil
}
var errUnsupported=errors.New("unsupported query")
var errNotFound=errors.New("item not found")
func catalogFailure(w http.ResponseWriter,e error){
 if errors.Is(e,errUnsupported){w.WriteHeader(501)}else if errors.Is(e,errNotFound){w.WriteHeader(404)}else{failure(w,e)}
}
func splitFilter(s string)[]string{return strings.FieldsFunc(s,func(r rune)bool{return r=='|'||r==','})}
func (b *Bridge) filters(r *http.Request,s *session,parts []*part)(catalogFilter,error){
 f:=catalogFilter{term:strings.ToLower(query(r,"SearchTerm"))}
 if len(f.term)>512{return f,errUnsupported}
 if g:=query(r,"Genres");g!=""{
  f.genres=map[string]bool{}
  for _,v:=range strings.Split(g,"|"){f.genres[strings.ToLower(v)]=true}
 }
 if ids:=query(r,"GenreIds");ids!=""{
  wanted:=map[string]bool{}
  for _,v:=range splitFilter(ids){wanted[strings.ToLower(v)]=true}
  if f.genres==nil{f.genres=map[string]bool{}}
  matched:=map[string]bool{}
  if b.sqlCatalog!=nil{
   names,_,e:=b.sqlFacets(r.Context(),s,parts);if e!=nil{return f,e}
   for _,n:=range names{folded:=strings.ToLower(n);if wanted[b.genreID(s,n)]&&(len(f.genres)==0||f.genres[folded]){matched[folded]=true}}
  }else{
   for _,p:=range parts{for _,c:=range p.categories[1:]{
    n:=p.str(c.name);folded:=p.str(c.folded)
    if wanted[b.genreID(s,n)]&&(len(f.genres)==0||f.genres[folded]){matched[folded]=true}
   }}
  }
  // A nonempty filter with no matching category must not match all.
  if len(matched)==0{matched["\x00"]=true}
  f.genres=matched
 }
 if ids:=query(r,"Ids");ids!=""{
  f.ids=map[[16]byte]bool{}
  for _,v:=range splitFilter(ids){var id [16]byte;if n,e:=hex.Decode(id[:],[]byte(v));e!=nil||n!=16{return f,errUnsupported};f.ids[id]=true}
 }
 if years:=query(r,"Years");years!=""{
  f.years=map[int]bool{}
  for _,v:=range splitFilter(years){n,e:=strconv.Atoi(v);if e!=nil||n<1800||n>3000{return f,errUnsupported};f.years[n]=true}
 }
 return f,nil
}
func sortRequest(r *http.Request)(string,bool,bool){
 order:=query(r,"SortBy");desc:=strings.EqualFold(query(r,"SortOrder"),"Descending")
 switch strings.ToLower(order){case "":return "",false,true;case "sortname","name":return "name",desc,true;case "datecreated":return "added",desc,true}
 return "",false,false
}
func (b *Bridge) list(w http.ResponseWriter,r *http.Request,s *session,live bool){
 start,limit,ok:=page(r);if !ok{w.WriteHeader(400);return}
 wholeLive:=live&&query(r,"Limit")==""
 if !live&&query(r,"ParentId")!=""{
  parent:=strings.ToLower(query(r,"ParentId"))
  if d,c,e:=b.resolveChild(r,s,parent);e==nil&&c.season{b.writeChildren(w,r,s,d,false,parent,start,limit);return}else if e!=nil&&e!=errNotFound{catalogFailure(w,e);return}
  // A known series ID, rather than a library view, exposes its seasons.
  if !containsCSV(b.viewID(s,"Movie")+","+b.viewID(s,"Series")+","+b.viewID(s,"TvChannel"),parent)&&containsCSV(query(r,"IncludeItemTypes"),"Season"){b.showChildren(w,r,s,parent,true);return}
 }
 for _,k:=range []string{"OfficialRatings","Tags","ExcludeItemTypes","MinCommunityRating","IsFolder","IsNotFolder","IsMissing","IsUnaired","IsInBoxSet","PersonIds","StudioIds"}{if query(r,k)!=""{w.WriteHeader(501);return}}
 if mt:=query(r,"MediaTypes");mt!=""&&!containsCSV(mt,"Video"){writeJSON(w,200,result([]map[string]any{},0,start));return}
 m,e:=parseMarkFilter(r);if e!=nil{if e==errUnsupported{w.WriteHeader(501)}else{w.WriteHeader(400)};return}
 if m.positive()||strings.EqualFold(query(r,"SortBy"),"DatePlayed"){b.markedList(w,r,s,m,live,false);return}
 order,desc,ok:=sortRequest(r);if !ok{w.WriteHeader(501);return}
 parts,release,e:=b.selectedParts(r,s,live);if e!=nil{catalogFailure(w,e);return};defer release()
 f,e:=b.filters(r,s,parts);if e!=nil{catalogFailure(w,e);return}
 if e=b.fillMarkFilter(s,&f,m);e!=nil{failure(w,e);return}
 if wholeLive{limit=-1}
 items,total,e:=b.catalogPage(r.Context(),s,parts,f,order,desc,start,limit)
 if e!=nil{catalogFailure(w,e);return}
 out:=make([]map[string]any,0,len(items));for _,x:=range items{out=append(out,b.dto(s,x))}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,result(out,total,start))
}
func (b *Bridge) categories(w http.ResponseWriter,r *http.Request,s *session,mode string){
 start,limit,ok:=page(r);if !ok{w.WriteHeader(400);return}
 parts,release,e:=b.selectedParts(r,s,false);if e!=nil{catalogFailure(w,e);return};defer release()
 type genre struct{Id,Name string}
 byName:=map[string]genre{};ys:=map[int]bool{}
 if b.sqlCatalog!=nil{
  names,years,e:=b.sqlFacets(r.Context(),s,parts);if e!=nil{catalogFailure(w,e);return}
  for _,n:=range names{if n!=""{key:=strings.ToLower(n);if _,ok:=byName[key];!ok{byName[key]=genre{b.genreID(s,n),n}}}}
  if mode=="filters"{for _,y:=range years{ys[int(y)]=true}}
 }else{for _,p:=range parts{
  for _,c:=range p.categories[1:]{
   n:=p.str(c.name);if n!=""{key:=p.str(c.folded);if _,ok:=byName[key];!ok{byName[key]=genre{b.genreID(s,n),n}}}
  }
  if mode=="filters"{for _,r:=range p.records{if r.year>0{ys[int(r.year)]=true}}}
 }}
 keys:=make([]string,0,len(byName));for k:=range byName{keys=append(keys,k)};sort.Strings(keys)
 genres:=make([]genre,0,len(keys));for _,k:=range keys{genres=append(genres,byName[k])}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 switch mode{
 case "filters":
  names:=make([]string,0,len(genres));for _,g:=range genres{names=append(names,g.Name)}
  years:=make([]int,0,len(ys));for y:=range ys{years=append(years,y)};sort.Ints(years)
  writeJSON(w,200,map[string]any{"Genres":names,"Years":years,"OfficialRatings":[]string{},"Tags":[]string{}})
 case "filters2":
  writeJSON(w,200,map[string]any{"Genres":genres,"Tags":[]string{},"AudioLanguages":[]any{},"SubtitleLanguages":[]any{}})
 default:
  term:=strings.ToLower(query(r,"SearchTerm"))
  list:=make([]map[string]any,0,min(limit,len(genres)));total:=0
  for _,g:=range genres{if term!=""&&!strings.Contains(strings.ToLower(g.Name),term){continue};if total>=start&&len(list)<limit{list=append(list,map[string]any{"Id":g.Id,"Name":g.Name,"Type":"Genre","ServerId":b.serverID,"IsFolder":true})};total++}
  writeJSON(w,200,result(list,total,start))
 }
}
func (b *Bridge) findItem(r *http.Request,s *session,id string,live bool)(catalogItem,func(),error){
 if b.sqlCatalog!=nil{
  if !validID(id){return catalogItem{},nil,errNotFound}
  if e:=b.ensureSQL(r.Context(),s,true);e!=nil{return catalogItem{},nil,e}
  selected:=kinds;if live{selected=[]string{"TvChannel"}}
  x,ok,e:=b.sqlFind(r.Context(),s,id,selected);if e!=nil{return catalogItem{},nil,e};if !ok{return catalogItem{},nil,errNotFound}
  return x,func(){},nil
 }
 // Prefer a current cached snapshot, so opening an item does not download
 // unrelated large libraries merely to identify its type.
 for _,kind:=range kinds{
  if live&&kind!="TvChannel"{continue}
  k:=cacheKey{s.scope,kind}
  p,e:=b.cachedPart(k);if e!=nil||p==nil{continue}
  if x,ok:=p.find(id);ok{return x,func(){b.releasePart(k,p)},nil}
  b.releasePart(k,p)
 }
 for _,kind:=range kinds{
  if live&&kind!="TvChannel"{continue}
  p,release,e:=b.catalogPart(r,s,kind);if e!=nil{return catalogItem{},nil,e}
  if x,ok:=p.find(id);ok{return x,release,nil}
  release()
 }
 return catalogItem{},nil,errNotFound
}
func (b *Bridge) item(w http.ResponseWriter,r *http.Request,s *session,id string,live bool){
 if !live{for _,v:=range b.views(s){if v["Id"]==id{writeJSON(w,200,v);return}}}
 if !live{
  if d,c,e:=b.resolveChild(r,s,id);e==nil{writeJSON(w,200,b.childDTO(s,d,c));return}else if e!=errNotFound{catalogFailure(w,e);return}
  if v,_,_,e:=b.resolveProgram(r,s,id);e==nil{writeJSON(w,200,v);return}else if e!=errNotFound{catalogFailure(w,e);return}
 }
 x,release,e:=b.findItem(r,s,id,live);if e!=nil{catalogFailure(w,e);return};defer release()
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 if x.kind=="Movie"||x.kind=="Series"{d,e:=b.getDetails(r,s,x);if e!=nil{catalogFailure(w,e);return};if s.ctx.Err()!=nil{w.WriteHeader(401);return};writeJSON(w,200,b.detailedDTO(s,d));return}
 writeJSON(w,200,b.dto(s,x))
}
func(b *Bridge) liveInfo(w http.ResponseWriter,r *http.Request,s *session){
 p,release,e:=b.catalogPart(r,s,"TvChannel");if e!=nil{catalogFailure(w,e);return};defer release()
 n:=len(p.records)
 if b.sqlCatalog!=nil{_,total,e:=b.catalogPage(r.Context(),s,[]*part{p},catalogFilter{},"",false,0,0);if e!=nil{catalogFailure(w,e);return};n=total}
 enabled:=[]string{};if n>0{enabled=append(enabled,s.uid)}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,map[string]any{"IsEnabled":len(enabled)>0,"EnabledUsers":enabled,"Services":[]map[string]any{{"Name":"VivoAPK","Status":"Ok","Tuners":[]string{}}}})
}
func (b *Bridge) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 if b.webRoute(w,r){return}
 path:=strings.Trim(r.URL.Path,"/");parts:=strings.Split(path,"/")
 if len(parts)>0&&strings.EqualFold(parts[0],"jellyfin"){parts=parts[1:]}
 for i,part:=range parts{parts[i]=clientGUID(part)}
 p:=strings.ToLower(strings.Join(parts,"/"))
 // Keep upgraded sockets out of the short-lived HTTP request gate.
 if p=="socket"{if isClientSocket(r){b.serveClientSocket(w,r)}else{w.WriteHeader(404)};return}
 get:=r.Method=="GET"||r.Method=="HEAD"
 if b.guideRoute(w,r,p){return}
 switch p{
 case "system/info/public":if get{writeJSON(w,200,b.publicInfo());return}
 case "branding/configuration":if get{writeJSON(w,200,map[string]bool{"SplashscreenEnabled":false});return}
 case "branding/css","branding/css.css":if get{w.Header().Set("Content-Type","text/css; charset=utf-8");w.WriteHeader(200);return}
 case "system/ping":if get||r.Method=="POST"{writeJSON(w,200,jellyfinProduct);return}
 case "users/public":if get{writeJSON(w,200,[]any{});return}
 case "quickconnect/enabled":if get{writeJSON(w,200,false);return}
 case "users/authenticatebyname":if r.Method=="POST"{b.login(w,r);return}
 }
 if get&&len(parts)>=3&&strings.EqualFold(parts[0],"Videos")&&len(parts[1])==32{
  if route,ok:=parseVODHLSRoute(parts);ok{
   b.streamRoute(w,r,strings.ToLower(parts[1]),"",route);return
  }
  if len(parts)==5&&strings.EqualFold(parts[2],"hls1"){w.WriteHeader(404);return}
 }
 if get&&len(parts)>=3&&len(parts)<=4&&strings.EqualFold(parts[0],"Videos")&&len(parts[1])==32{
  if len(parts)==3&&(strings.EqualFold(parts[2],"stream")||strings.HasPrefix(strings.ToLower(parts[2]),"stream.")){b.stream(w,r,strings.ToLower(parts[1]),"");return}
  if len(parts)==4&&strings.EqualFold(parts[2],"live"){
   target:=strings.ToLower(parts[3])
   id,kind,typed:=strings.Cut(target,".")
   if validID(id)&&(!typed||kind=="ts"||kind=="mp4"||kind=="m4s"){b.stream(w,r,strings.ToLower(parts[1]),target);return}
   w.WriteHeader(404);return
  }
 }
 // Jellyfin's attached fonts share the same authorized media grant.
 if get&&len(parts)==5&&strings.EqualFold(parts[0],"Videos")&&strings.EqualFold(parts[3],"Attachments"){
  b.attachmentStream(w,r,parts);return
 }
 // Jellyfin's subtitle routes share the authorized media grant.
 if get&&(len(parts)==6||len(parts)==7)&&strings.EqualFold(parts[0],"Videos")&&strings.EqualFold(parts[3],"Subtitles"){
  b.subtitleStream(w,r,parts);return
 }
 if get&&len(parts)>=4&&len(parts)<=5&&strings.EqualFold(parts[0],"Items")&&strings.EqualFold(parts[2],"Images"){
  if len(parts)==5&&parts[4]!="0"{w.WriteHeader(404);return};b.artwork(w,r,strings.ToLower(parts[1]),strings.ToLower(parts[3]));return
 }
 if !b.acquireRequest(r.Context()){return};defer func(){<-b.requestGate}()
 s,e:=b.lookup(r);if e!=nil{failure(w,e);return}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 if uid:=query(r,"UserId");uid!=""&&!strings.EqualFold(uid,s.uid){w.WriteHeader(403);return}
 if len(parts)>=2&&strings.EqualFold(parts[0],"Users")&&p!="users/me"&&p!="users/configuration"{
  if !strings.EqualFold(parts[1],s.uid){w.WriteHeader(403);return}
  if len(parts)>2{parts=parts[2:];p=strings.ToLower(strings.Join(parts,"/"));if p=="views"{p="userviews"}}
 }
 if get&&(p=="items"||p=="livetv/channels"||p=="genres"||p=="items/filters"||p=="items/filters2"||p=="items/resume"||p=="useritems/resume"||p=="items/latest"||p=="shows/nextup"||navigationLookup(parts,p)){
  // Large upstream list downloads have their own bounded five-minute
  // transport, not the default 120-second HTTP write deadline.
  _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(6*time.Minute))
  ctx,cancel:=context.WithTimeout(r.Context(),6*time.Minute);defer cancel();r=r.WithContext(ctx)
 }
 if b.clientPreferenceRoute(w,r,s,parts,p){return}
 if b.userStateRoute(w,r,s,parts,p){return}
 if b.fallbackFontRoute(w,r,parts){return}
 if get&&b.navigationRoute(w,r,s,parts,p){return}
 switch {
 case get&&(p=="users/me"||p=="users/"+s.uid):writeJSON(w,200,b.user(s))
 case get&&p=="sessions":b.listSessions(w,r,s)
 case get&&(p=="items/root"||p=="items/"+b.rootID()):writeJSON(w,200,b.rootDTO(s))
 case get&&p=="items"&&query(r,"ParentId")==b.rootID():b.rootChildren(w,r,s)
 case get&&p=="system/info":writeJSON(w,200,b.publicInfo())
 case get&&p=="localization/cultures":writeJSON(w,200,clientCultures())
 case get&&p=="system/endpoint":writeJSON(w,200,map[string]bool{"IsLocal":false,"IsInNetwork":false})
 case get&&p=="playback/bitratetest":bitrateTest(w,r)
 case r.Method=="POST"&&p=="sessions/playing/ping":b.pingPlay(w,r,s)
 case r.Method=="DELETE"&&p=="videos/activeencodings":b.stopEncoding(w,r,s)
 case r.Method=="POST"&&p=="sessions/logout":if b.deleteSession(s)!=nil{w.WriteHeader(503)}else{w.WriteHeader(204)}
 case (get||r.Method=="POST")&&len(parts)==3&&p=="items/"+strings.ToLower(parts[1])+"/playbackinfo":b.playbackInfo(w,r,s,strings.ToLower(parts[1]))
 case r.Method=="POST"&&(p=="sessions/capabilities"||p=="sessions/capabilities/full"):b.capabilities(w,r,s)
 case r.Method=="POST"&&(p=="sessions/playing"||p=="sessions/playing/progress"):b.reportPlay(w,r,s,false)
 case r.Method=="POST"&&p=="sessions/playing/stopped":b.reportPlay(w,r,s,true)
 case get&&p=="userviews":b.writeUserViews(w,r,s)
 case get&&p=="items":b.list(w,r,s,false)
 case get&&p=="genres":b.categories(w,r,s,"genres")
 case get&&p=="items/filters":b.categories(w,r,s,"filters")
 case get&&p=="items/filters2":b.categories(w,r,s,"filters2")
 case get&&len(parts)==3&&p=="shows/"+strings.ToLower(parts[1])+"/seasons":b.showChildren(w,r,s,strings.ToLower(parts[1]),true)
 case get&&len(parts)==3&&p=="shows/"+strings.ToLower(parts[1])+"/episodes":b.showChildren(w,r,s,strings.ToLower(parts[1]),false)
 case get&&p=="livetv/info":b.liveInfo(w,r,s)
 case get&&p=="livetv/channels":b.list(w,r,s,true)
 case get&&len(parts)==2&&strings.EqualFold(parts[0],"items")&&len(parts[1])==32:b.item(w,r,s,strings.ToLower(parts[1]),false)
 case get&&len(parts)==3&&p=="livetv/channels/"+strings.ToLower(parts[2]):b.item(w,r,s,strings.ToLower(parts[2]),true)
 default:w.WriteHeader(501)
 }
}
