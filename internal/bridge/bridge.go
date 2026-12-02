package bridge

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "sort"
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
 loginWindow time.Time
 loginCount int
 loginGate chan struct{}
 catalogMu sync.Mutex
 catalog map[cacheKey]*part
 fetchGate chan struct{}
 requestGate chan struct{}
}
type cacheKey struct{token [32]byte;kind string}
const cacheTTL=2*time.Minute
const cacheMaxCost int64=96<<20
const cacheMaxParts=6

func New(p *Provider,key []byte,publicURL string)(*Bridge,error){
 u,e:=url.Parse(publicURL)
 if p==nil||len(key)<32||e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Path!=""{return nil,errors.New("invalid bridge configuration")}
 return &Bridge{provider:p,key:append([]byte(nil),key...),serverID:stableID(key,"server",publicURL),publicURL:publicURL,now:time.Now,sessions:map[[32]byte]*session{},loginGate:make(chan struct{},2),catalog:map[cacheKey]*part{},fetchGate:make(chan struct{},1),requestGate:make(chan struct{},8)},nil
}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
func failure(w http.ResponseWriter,e error){if errors.Is(e,ErrDenied){w.WriteHeader(401)}else{w.WriteHeader(503)}}
func (b *Bridge) publicInfo()map[string]any{return map[string]any{"LocalAddress":b.publicURL,"ServerName":"VivoAPK","Version":"12.4.0","ProductName":"VivoAPK","OperatingSystem":"Linux","Id":b.serverID,"StartupWizardCompleted":true}}
func (b *Bridge) user(s *session)map[string]any{return map[string]any{"Name":s.account.name,"Id":s.uid,"ServerId":b.serverID,"HasPassword":true,"HasConfiguredPassword":true,"Configuration":map[string]any{"GroupedFolders":[]string{},"LatestItemsExcludes":[]string{},"MyMediaExcludes":[]string{},"OrderedViews":[]string{},"SubtitleMode":"Default"},"Policy":map[string]any{"IsAdministrator":false,"IsDisabled":false,"IsHidden":true,"EnableRemoteAccess":true,"EnableAllDevices":true,"EnableAllFolders":true,"EnableAllChannels":true,"EnableLiveTvAccess":true,"EnableMediaPlayback":false,"EnableContentDownloading":false}}}
func (b *Bridge) sessionInfo(s *session)map[string]any{
 return map[string]any{"Id":s.id,"UserId":s.uid,"UserName":s.account.name,"ServerId":b.serverID,"Client":s.device.Client,"DeviceId":s.device.DeviceID,"DeviceName":s.device.Device,"ApplicationVersion":s.device.Version,"IsActive":true,"LastActivityDate":s.created.UTC(),"PlayableMediaTypes":[]string{},"Capabilities":map[string]any{"PlayableMediaTypes":[]string{},"SupportedCommands":[]string{}},"PlayState":map[string]any{"CanSeek":false,"IsPaused":false,"RepeatMode":"RepeatNone","PlaybackOrder":"Default"},"AdditionalUsers":[]string{},"NowPlayingQueue":[]string{},"SupportedCommands":[]string{}}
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
 b.mu.Lock()
 if now.Sub(b.loginWindow)>=time.Minute{b.loginWindow=now;b.loginCount=0}
 if b.loginCount>=30{b.mu.Unlock();w.WriteHeader(429);return}
 b.loginCount++
 b.mu.Unlock()
 a:=account{name:body.Username,password:body.Pw}
 ent,e:=b.provider.validate(r.Context(),a,now);if e!=nil{failure(w,e);return}
 now=b.now();if !ent.expiry.IsZero()&&!now.Before(ent.expiry){w.WriteHeader(401);return}
 token,e:=randomToken();if e!=nil{w.WriteHeader(503);return}
 id,e:=randomToken();if e!=nil{w.WriteHeader(503);return}
 c.Token=""
 ctx,cancel:=context.WithCancel(context.Background())
 s:=&session{account:a,device:c,uid:stableID(b.key,"user",b.provider.base.String(),a.name),id:id[:32],tokenHash:sha256.Sum256([]byte(token)),auth:ent,checked:now,created:now,ctx:ctx,cancel:cancel}
 b.mu.Lock()
 var retired []*session
 for k,old:=range b.sessions{
  if now.Sub(old.created)>=sessionTTL||old.uid==s.uid&&old.device.DeviceID==s.device.DeviceID {delete(b.sessions,k);retired=append(retired,old)}
 }
 if len(b.sessions)>=maxSessions{b.mu.Unlock();for _,old:=range retired{old.cancel();b.dropCatalog(old.tokenHash)};cancel();w.WriteHeader(503);return}
 b.sessions[s.tokenHash]=s
 b.mu.Unlock()
 for _,old:=range retired{old.cancel();b.dropCatalog(old.tokenHash)}
 writeJSON(w,200,map[string]any{"User":b.user(s),"SessionInfo":b.sessionInfo(s),"AccessToken":token,"ServerId":b.serverID})
}

// Sweep discards expired sessions and their catalogs even without a request.
func (b *Bridge) Sweep(){
 b.mu.Lock();ss:=make([]*session,0,len(b.sessions));for _,s:=range b.sessions{ss=append(ss,s)};b.mu.Unlock()
 for _,s:=range ss{s.mu.Lock();if s.expired(b.now()){b.deleteSession(s)};s.mu.Unlock()}
 b.catalogMu.Lock();defer b.catalogMu.Unlock()
 for k,p:=range b.catalog{if !b.now().Before(p.until){delete(b.catalog,k)}}
}
func (b *Bridge) dropCatalog(token [32]byte){b.catalogMu.Lock();defer b.catalogMu.Unlock();for k:=range b.catalog{if k.token==token{delete(b.catalog,k)}}}
func (b *Bridge) catalogPart(r *http.Request,s *session,kind string)(*part,error){
 k:=cacheKey{s.tokenHash,kind}
 get:=func()*part{b.catalogMu.Lock();defer b.catalogMu.Unlock();p:=b.catalog[k];if p!=nil&&b.now().Before(p.until){return p};delete(b.catalog,k);return nil}
 if p:=get();p!=nil{return p,nil}
 select{case b.fetchGate<-struct{}{}:defer func(){<-b.fetchGate}();case <-r.Context().Done():return nil,ErrOrigin;case <-s.ctx.Done():return nil,ErrDenied}
 if p:=get();p!=nil{return p,nil}
 ctx,cancel:=context.WithCancel(r.Context());defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 p,e:=b.provider.load(ctx,s.account,kind,func(t,k string)string{return stableID(b.key,"item",s.uid,t,k)})
 if e!=nil{if errors.Is(e,ErrDenied){b.deleteSession(s)};return nil,e}
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 p.until=b.now().Add(cacheTTL)
 b.catalogMu.Lock();defer b.catalogMu.Unlock()
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 var total int64
 for key,v:=range b.catalog{if !b.now().Before(v.until){delete(b.catalog,key)}else{total+=v.cost}}
 for total+p.cost>cacheMaxCost||len(b.catalog)>=cacheMaxParts{
  var oldest cacheKey;var t time.Time
  for key,v:=range b.catalog{if t.IsZero()||v.until.Before(t){oldest,t=key,v.until}}
  if t.IsZero(){return nil,ErrLimit}
  total-=b.catalog[oldest].cost;delete(b.catalog,oldest)
 }
 b.catalog[k]=p
 return p,nil
}
func (b *Bridge) viewID(s *session,kind string)string{return stableID(b.key,"view",s.uid,kind)}
var kinds=[]string{"Movie","Series","TvChannel"}
func (b *Bridge) views(s *session)[]map[string]any{
 v:=[]map[string]any{}
 for i,k:=range kinds{
  name:=[]string{"Filmes","Séries","TV em direto"}[i]
  typ:=[]string{"movies","tvshows","livetv"}[i]
  v=append(v,map[string]any{"Id":b.viewID(s,k),"ServerId":b.serverID,"Name":name,"Type":"CollectionFolder","CollectionType":typ,"IsFolder":true})
 }
 return v
}
func result(items []map[string]any,total,start int)map[string]any{return map[string]any{"Items":items,"TotalRecordCount":total,"StartIndex":start}}
func (b *Bridge) dto(s *session,x catalogItem)map[string]any{
 v:=map[string]any{"Id":x.id,"ServerId":b.serverID,"Name":x.name,"SortName":x.name,"Type":x.kind,"ParentId":b.viewID(s,x.kind),"IsFolder":x.kind=="Series","MediaType":"Video","LocationType":"Remote","CanDownload":false}
 if x.category!=""{v["Genres"]=[]string{x.category}}
 if x.kind=="TvChannel"{v["ChannelType"]="TV";v["ChannelNumber"]=x.number;v["Number"]=x.number}
 return v
}
func page(r *http.Request)(int,int,bool){
 parse:=func(name string,def int)(int,bool){v:=query(r,name);if v==""{return def,true};n,e:=strconv.Atoi(v);return n,e==nil&&n>=0}
 start,ok:=parse("StartIndex",0);limit,ok2:=parse("Limit",100)
 return start,limit,ok&&ok2&&limit<=5000
}
func containsCSV(csv,value string)bool{for _,v:=range strings.Split(csv,","){if strings.EqualFold(strings.TrimSpace(v),value){return true}};return false}
func (b *Bridge) list(w http.ResponseWriter,r *http.Request,s *session,live bool){
 start,limit,ok:=page(r);if !ok{w.WriteHeader(400);return}
 wholeLive:=live&&query(r,"Limit")==""
 // Reject semantic filters that this first catalog layer does not implement.
 for _,k:=range []string{"IsFavorite","IsPlayed","IsResumable","GenreIds","Years","OfficialRatings","Filters","Tags","ExcludeItemTypes","MediaTypes","Ids","MinCommunityRating","IsFolder","IsNotFolder","IsMissing","IsUnaired","IsInBoxSet","PersonIds","StudioIds"}{if query(r,k)!=""{w.WriteHeader(501);return}}
 if sortBy:=query(r,"SortBy");sortBy!=""&&!strings.EqualFold(sortBy,"SortName")&&!strings.EqualFold(sortBy,"Name"){w.WriteHeader(501);return}
 parent:=query(r,"ParentId");term:=strings.ToLower(query(r,"SearchTerm"));genres:=query(r,"Genres");include:=query(r,"IncludeItemTypes")
 if include!=""{for _,t:=range strings.Split(include,","){if !containsCSV("Movie,Series,TvChannel",t){w.WriteHeader(501);return}}}
 var all []catalogItem
 matched:=parent==""
 for _,kind:=range kinds{
  if parent==b.viewID(s,kind){matched=true}
  if live&&kind!="TvChannel"||!live&&kind=="TvChannel"&&parent==""||parent!=""&&parent!=b.viewID(s,kind)||include!=""&&!containsCSV(include,kind){continue}
  p,e:=b.catalogPart(r,s,kind);if e!=nil{failure(w,e);return}
  for _,x:=range p.items{
   if term!=""&&!strings.Contains(strings.ToLower(x.name),term){continue}
   if genres!=""&&!strings.EqualFold(genres,x.category){continue}
   all=append(all,x)
  }
 }
 if !matched{w.WriteHeader(404);return}
 if query(r,"SortBy")!=""{desc:=strings.EqualFold(query(r,"SortOrder"),"Descending");sort.SliceStable(all,func(i,j int)bool{a,c:=strings.ToLower(all[i].name),strings.ToLower(all[j].name);if desc{return a>c};return a<c})}
 total:=len(all);from:=min(start,total)
 if wholeLive{if total-from>20000{w.WriteHeader(503);return};limit=total-from}
 to:=from+min(limit,total-from)
 out:=make([]map[string]any,0,to-from);for _,x:=range all[from:to]{out=append(out,b.dto(s,x))}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 writeJSON(w,200,result(out,total,start))
}
func (b *Bridge) item(w http.ResponseWriter,r *http.Request,s *session,id string,live bool){
 if !live{for _,v:=range b.views(s){if v["Id"]==id{writeJSON(w,200,v);return}}}
 for _,kind:=range kinds{if live&&kind!="TvChannel"{continue};p,e:=b.catalogPart(r,s,kind);if e!=nil{failure(w,e);return};for _,x:=range p.items{if x.id==id{if s.ctx.Err()!=nil{w.WriteHeader(401);return};writeJSON(w,200,b.dto(s,x));return}}}
 w.WriteHeader(404)
}

func (b *Bridge) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 path:=strings.Trim(r.URL.Path,"/");parts:=strings.Split(path,"/")
 if len(parts)>0&&strings.EqualFold(parts[0],"jellyfin"){parts=parts[1:]}
 p:=strings.ToLower(strings.Join(parts,"/"))
 get:=r.Method=="GET"||r.Method=="HEAD"
 switch p{
 case "system/info/public":if get{writeJSON(w,200,b.publicInfo());return}
 case "system/ping":if get||r.Method=="POST"{writeJSON(w,200,"VivoAPK");return}
 case "users/public":if get{writeJSON(w,200,[]any{});return}
 case "quickconnect/enabled":if get{writeJSON(w,200,false);return}
 case "users/authenticatebyname":if r.Method=="POST"{b.login(w,r);return}
 }
 select{case b.requestGate<-struct{}{}:defer func(){<-b.requestGate}();default:w.WriteHeader(503);return}
 s,e:=b.lookup(r);if e!=nil{failure(w,e);return}
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 if uid:=query(r,"UserId");uid!=""&&!strings.EqualFold(uid,s.uid){w.WriteHeader(403);return}
 if len(parts)>=2&&strings.EqualFold(parts[0],"Users")&&p!="users/me"{
  if !strings.EqualFold(parts[1],s.uid){w.WriteHeader(403);return}
  if len(parts)>2{parts=parts[2:];p=strings.ToLower(strings.Join(parts,"/"));if p=="views"{p="userviews"}}
 }
 switch {
 case get&&(p=="users/me"||p=="users/"+s.uid):writeJSON(w,200,b.user(s))
 case get&&p=="system/info":writeJSON(w,200,b.publicInfo())
 case r.Method=="POST"&&p=="sessions/logout":b.deleteSession(s);w.WriteHeader(204)
 case get&&p=="userviews":v:=b.views(s);writeJSON(w,200,result(v,len(v),0))
 case get&&p=="items":b.list(w,r,s,false)
 case get&&p=="livetv/channels":b.list(w,r,s,true)
 case get&&len(parts)==2&&strings.EqualFold(parts[0],"items")&&len(parts[1])==32:b.item(w,r,s,strings.ToLower(parts[1]),false)
 case get&&len(parts)==3&&p=="livetv/channels/"+strings.ToLower(parts[2]):b.item(w,r,s,strings.ToLower(parts[2]),true)
 default:w.WriteHeader(501)
 }
}
