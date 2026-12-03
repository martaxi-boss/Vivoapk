// XMLTV streaming import, based on the principles of Polyfin v0.100.1
// internal/xmltv/xmltv.go and internal/library/guide.go (MIT notice retained).
// Only channels authorized by the Xtream list are mapped. No name guessing,
// no guide files on disk. Production publishes through sql_guide.go.
package bridge

import (
 "bufio"
 "bytes"
 "compress/gzip"
 "context"
 "encoding/json"
 "encoding/xml"
 "errors"
 "io"
 "log"
 "net/http"
 "net/url"
 "sort"
 "strconv"
 "strings"
 "sync"
 "time"
 "unsafe"
)

const guideTTL=30*time.Minute
const guideNoDataTTL=5*time.Minute
const guidePast=24*time.Hour
const guideAhead=72*time.Hour
const guideWireLimit int64=300<<20
const guideExpandedLimit int64=4*guideWireLimit
const guideMaxRecords=500000
const guideMaxElements=4000000
const guideElementLimit=1<<20
var errNoGuide=errors.New("guide not provided")

type guideRecord struct {
 channel uint32
 start,end int64
 title,subtitle,description,genres textRef
}
type guideSnapshot struct{
 keys map[string]uint32
 arena string
 rows []guideRecord
 cost int64
 from,to,until,last time.Time
 refs int
 invalid bool
}
type guideWarm struct{ pending bool; retry time.Time }
type guideCache struct{
 mu sync.Mutex
 entries map[string]*guideSnapshot
 budget *resourceBudget
 load chan struct{}
 requests chan struct{}
 warming map[string]*guideWarm
}
func newGuideCache(budget *resourceBudget)*guideCache{return &guideCache{budget:budget,entries:map[string]*guideSnapshot{},load:make(chan struct{},1),requests:make(chan struct{},3),warming:map[string]*guideWarm{}}}
func(g *guideCache) removeLocked(scope string){if v:=g.entries[scope];v!=nil{delete(g.entries,scope);g.budget.release(v.cost)}}
func(g *guideCache) pruneLocked(now time.Time){
 for key,v:=range g.entries{if v.refs==0&&(v.invalid||!now.Before(v.until)){g.removeLocked(key)}}
 for key,w:=range g.warming{if !w.pending&&!now.Before(w.retry){delete(g.warming,key)}}
}
func(g *guideCache) prune(now time.Time){g.mu.Lock();defer g.mu.Unlock();g.pruneLocked(now)}
func(g *guideCache) invalidate(scope string){g.mu.Lock();defer g.mu.Unlock();if v:=g.entries[scope];v!=nil{v.invalid=true;if v.refs==0{g.removeLocked(scope)}}}
func(g *guideCache) release(scope string,v *guideSnapshot){g.mu.Lock();defer g.mu.Unlock();v.refs--;if v.refs==0&&v.invalid&&g.entries[scope]==v{g.removeLocked(scope)}}

func guideKeys(p *part)(map[string]uint32,error){
 keys:=map[string]uint32{};var cost int64
 for _,r:=range p.records{
  k:=strings.TrimSpace(p.str(r.epg))
  if k==""{continue}
  if _,ok:=keys[k];!ok{cost+=int64(len(k)+96);if cost>8<<20{return nil,ErrLimit};keys[strings.Clone(k)]=uint32(len(keys)+1)}
 }
 return keys,nil
}
func sameGuideKeys(a,b map[string]uint32)bool{
 if len(a)!=len(b){return false};for k:=range a{if _,ok:=b[k];!ok{return false}};return true
}
func(v *guideSnapshot) str(r textRef)string{return v.arena[r.off:r.off+r.size]}
type guideReader struct{r *bufio.Reader;left int}
func(m *guideReader) ReadByte()(byte,error){if m.left<=0{return 0,ErrLimit};b,e:=m.r.ReadByte();if e==nil{m.left--};return b,e}
func(m *guideReader) Read(p []byte)(int,error){
 if m.left<=0{return 0,ErrLimit};if len(p)>m.left{p=p[:m.left]}
 n,e:=m.r.Read(p);m.left-=n;return n,e
}
type guideText struct{Lang string `xml:"lang,attr"`;Value string `xml:",chardata"`}
type xmlProgramme struct{
 Channel string `xml:"channel,attr"`
 Start string `xml:"start,attr"`
 Stop string `xml:"stop,attr"`
 Titles []guideText `xml:"title"`
 Subtitles []guideText `xml:"sub-title"`
 Descriptions []guideText `xml:"desc"`
 Categories []guideText `xml:"category"`
}
func guideTextValue(a []guideText)string{
 for _,v:=range a{lang,_,_:=strings.Cut(strings.ToLower(v.Lang),"-");if lang=="pt"||lang=="por"{if s:=strings.TrimSpace(v.Value);s!=""{return s}}}
 for _,v:=range a{if s:=strings.TrimSpace(v.Value);s!=""{return s}}
 return ""
}
func xmlTime(v string)(time.Time,bool){
 s:=strings.Join(strings.Fields(v)," ")
 for _,layout:=range []string{"20060102150405 -0700","20060102150405-0700","20060102150405","20060102150405 Z"}{if t,e:=time.Parse(layout,s);e==nil{return t.UTC(),true}}
 return time.Time{},false
}
// The response and any gzip expansion have independent limits. XML tokens
// and children each have a separate size bound before they can allocate.
func readGuide(ctx context.Context,body io.Reader,keys map[string]uint32,now time.Time,retainedLimit int64)(*guideSnapshot,error){
 v:=&guideSnapshot{keys:keys,rows:[]guideRecord{},from:now.Add(-guidePast).UTC(),to:now.Add(guideAhead).UTC()}
 wire:=&io.LimitedReader{R:body,N:guideWireLimit+1}
 input:=bufio.NewReader(wire)
 var document io.Reader=input
 var expanded *io.LimitedReader
 magic,_:=input.Peek(2)
 if bytes.Equal(magic,[]byte{0x1f,0x8b}){
  z,e:=gzip.NewReader(input);if e!=nil{return nil,ErrOrigin};defer z.Close()
  expanded=&io.LimitedReader{R:z,N:guideExpandedLimit+1};document=expanded
 }
 meter:=&guideReader{r:bufio.NewReader(document),left:guideElementLimit}
 d:=xml.NewDecoder(meter)
 var arena strings.Builder
 keyCost:=int64(1024)
 for k:=range keys{keyCost+=int64(len(k)+96)}
 cost:=func()int64{return keyCost+int64(arena.Cap())+int64(cap(v.rows))*int64(unsafe.Sizeof(guideRecord{}))}
 put:=func(s string)(textRef,error){
  if len(s)>65536||int64(arena.Len()+len(s))>retainedLimit{return textRef{},ErrLimit}
  r:=textRef{uint32(arena.Len()),uint32(len(s))};arena.WriteString(s);return r,nil
 }
 root,closed:=false,false
 elements:=0
 for{
  if ctx.Err()!=nil{return nil,ErrOrigin}
  meter.left=guideElementLimit
  token,e:=d.Token()
  if errors.Is(e,io.EOF){break}
  if e!=nil{if errors.Is(e,ErrLimit)||wire.N==0||expanded!=nil&&expanded.N==0{return nil,ErrLimit};return nil,ErrOrigin}
  switch t:=token.(type){
  case xml.StartElement:
   if !root{
    if t.Name.Local!="tv"||closed{return nil,ErrOrigin};root=true;continue
   }
   if closed{return nil,ErrOrigin}
   elements++;if elements>guideMaxElements{return nil,ErrLimit}
   if t.Name.Local!="programme"{
    if e=d.Skip();e!=nil{if errors.Is(e,ErrLimit){return nil,ErrLimit};return nil,ErrOrigin};continue
   }
   var p xmlProgramme
   if e=d.DecodeElement(&p,&t);e!=nil{if errors.Is(e,ErrLimit){return nil,ErrLimit};return nil,ErrOrigin}
   channel,allowed:=keys[strings.TrimSpace(p.Channel)]
   if !allowed{continue}
   start,ok:=xmlTime(p.Start);end,ok2:=xmlTime(p.Stop)
   // XMLTV records without valid times/title cannot represent a real
   // programme. Never manufacture its times or its name.
   title:=guideTextValue(p.Titles)
   if !ok||!ok2||!end.After(start)||title==""||!end.After(v.from)||!start.Before(v.to){continue}
   if len(v.rows)>=guideMaxRecords{return nil,ErrLimit}
   genres:=[]string{};seen:=map[string]bool{}
   for _,c:=range p.Categories{
    s:=strings.TrimSpace(c.Value);if s==""||strings.ContainsRune(s,'\x1f')||seen[strings.ToLower(s)]{continue}
    seen[strings.ToLower(s)]=true;genres=append(genres,s)
   }
   r:=guideRecord{channel:channel,start:start.Unix(),end:end.Unix()}
   if r.title,e=put(title);e!=nil{return nil,e}
   if r.subtitle,e=put(guideTextValue(p.Subtitles));e!=nil{return nil,e}
   if r.description,e=put(guideTextValue(p.Descriptions));e!=nil{return nil,e}
   if r.genres,e=put(strings.Join(genres,"\x1f"));e!=nil{return nil,e}
   v.rows=append(v.rows,r);if cost()>retainedLimit{return nil,ErrLimit}
  case xml.EndElement:
   if !root||closed||t.Name.Local!="tv"{return nil,ErrOrigin};closed=true
  case xml.CharData:
   if strings.TrimSpace(string(t))!=""{return nil,ErrOrigin}
  }
 }
 if !root||!closed||wire.N<=0||expanded!=nil&&expanded.N<=0{return nil,ErrOrigin}
 v.arena=arena.String()
 sort.Slice(v.rows,func(i,j int)bool{
  a,b:=v.rows[i],v.rows[j]
  if a.start!=b.start{return a.start<b.start};if a.channel!=b.channel{return a.channel<b.channel};if a.end!=b.end{return a.end<b.end}
  return v.str(a.title)<v.str(b.title)
 })
 // Exact duplicate programme entries are the same schedule event.
 n:=0
 for _,r:=range v.rows{
  if n>0{prev:=v.rows[n-1];if prev.start==r.start&&prev.end==r.end&&prev.channel==r.channel&&v.str(prev.title)==v.str(r.title){continue}}
  v.rows[n]=r;n++
 }
 v.rows=v.rows[:n];v.cost=cost();if v.cost>retainedLimit{return nil,ErrLimit}
 return v,nil
}
func(p *Provider) xmltv(ctx context.Context,a account,keys map[string]uint32,now time.Time,retainedLimit int64)(*guideSnapshot,error){
 if p.mega!=nil{return nil,ErrOrigin}
 u:=*p.base;u.Path=strings.TrimRight(u.Path,"/")+"/xmltv.php";u.RawPath=""
 u.RawQuery=url.Values{"username":{a.name},"password":{a.password}}.Encode()
 r,e:=http.NewRequestWithContext(ctx,"GET",u.String(),nil);if e!=nil{return nil,ErrOrigin}
 r.Header.Set("Accept","application/xml, text/xml, application/gzip")
 if p.userAgent!=""{r.Header.Set("User-Agent",p.userAgent)}
 res,e:=p.lists.Do(r);if e!=nil{return nil,ErrOrigin};defer res.Body.Close()
 switch res.StatusCode{case 404,410,204:return nil,errNoGuide;case 401,403:return nil,ErrDenied;case 200:
 case 429,503:if after:=providerRetryAfter(res.Header.Get("Retry-After"),time.Now());after>0{return nil,retryOriginError{after}};return nil,ErrOrigin
 default:return nil,ErrOrigin}
 if res.ContentLength>guideWireLimit{return nil,ErrLimit}
 return readGuide(ctx,res.Body,keys,now,retainedLimit)
}
func(b *Bridge) guidePart(r *http.Request,s *session,p *part)(*guideSnapshot,func(),error){
 keys,e:=guideKeys(p);if e!=nil{return nil,nil,e};g:=b.guide
 get:=func()(*guideSnapshot,func(),error){
  g.mu.Lock();defer g.mu.Unlock();g.pruneLocked(b.now())
  if s.ctx.Err()!=nil{return nil,nil,ErrDenied}
  if v:=g.entries[s.scope];v!=nil{
   if !v.invalid&&b.now().Before(v.until)&&sameGuideKeys(v.keys,keys){v.refs++;v.last=b.now();return v,func(){g.release(s.scope,v)},nil}
   if v.refs>0{return nil,nil,ErrLimit}
   g.removeLocked(s.scope)
  }
  return nil,nil,nil
 }
 if v,release,e:=get();v!=nil||e!=nil{return v,release,e}
 select{case g.load<-struct{}{}:defer func(){<-g.load}();case <-r.Context().Done():return nil,nil,ErrOrigin;case <-s.ctx.Done():return nil,nil,ErrDenied}
 if v,release,e:=get();v!=nil||e!=nil{return v,release,e}
 ctx,cancel:=context.WithCancel(r.Context());defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 var v *guideSnapshot
 now:=b.now()
 ttl:=guideTTL
 if len(keys)==0{e=errNoGuide}else{v,e=b.sourceFor(s).xmltv(ctx,s.account,keys,now,b.budget.limit)}
 if errors.Is(e,errNoGuide){
  cost:=int64(1024);for k:=range keys{cost+=int64(len(k)+96)}
  v=&guideSnapshot{keys:keys,from:now.Add(-guidePast).UTC(),to:now.Add(guideAhead).UTC(),cost:cost};ttl=guideNoDataTTL
 }else if e!=nil{return nil,nil,e}
 if s.ctx.Err()!=nil{return nil,nil,ErrDenied}
 v.until=b.now().Add(ttl);v.last=b.now()
 g.mu.Lock();defer g.mu.Unlock()
 if s.ctx.Err()!=nil{return nil,nil,ErrDenied}
 g.pruneLocked(b.now())
 if g.entries[s.scope]!=nil{return nil,nil,ErrLimit}
 for !g.budget.reserve(v.cost){
  var victim *guideSnapshot;var key string
  for k,x:=range g.entries{if x.refs==0&&(victim==nil||x.last.Before(victim.last)){victim,key=x,k}}
  if victim==nil{return nil,nil,ErrLimit}
  g.removeLocked(key)
 }
 v.refs=1;g.entries[s.scope]=v
 return v,func(){g.release(s.scope,v)},nil
}
type guideList []string
func(l *guideList)UnmarshalJSON(data []byte)error{
 var s string
 if json.Unmarshal(data,&s)==nil{*l=strings.FieldsFunc(s,func(r rune)bool{return r==','});return nil}
 var a []string;if e:=json.Unmarshal(data,&a);e!=nil{return e};*l=a;return nil
}
type guideQuery struct{
 UserId string
 ChannelIds,Genres guideList
 MinStartDate,MaxStartDate,MinEndDate,MaxEndDate string
 IsAiring,HasAired,IsMovie,IsSeries,IsNews,IsKids,IsSports *bool
 StartIndex,Limit *int
 SortBy,SortOrder guideList
 SearchTerm string
}
func readGuideQuery(w http.ResponseWriter,r *http.Request)(guideQuery,error){
 var q guideQuery
 if r.Method=="POST"{
  if e:=decodeRequest(w,r,&q,256<<10);e!=nil{return q,e}
 }else{
  q.UserId=query(r,"UserId");q.ChannelIds=guideList(splitFilter(query(r,"ChannelIds")));q.Genres=guideList(strings.FieldsFunc(query(r,"Genres"),func(r rune)bool{return r=='|'}))
  q.MinStartDate=query(r,"MinStartDate");q.MaxStartDate=query(r,"MaxStartDate");q.MinEndDate=query(r,"MinEndDate");q.MaxEndDate=query(r,"MaxEndDate")
  q.SortBy=guideList(splitFilter(query(r,"SortBy")));q.SortOrder=guideList(splitFilter(query(r,"SortOrder")));q.SearchTerm=query(r,"SearchTerm")
  for name,target:=range map[string]**bool{"IsAiring":&q.IsAiring,"HasAired":&q.HasAired,"IsMovie":&q.IsMovie,"IsSeries":&q.IsSeries,"IsNews":&q.IsNews,"IsKids":&q.IsKids,"IsSports":&q.IsSports}{
   if raw:=query(r,name);raw!=""{n,e:=strconv.ParseBool(raw);if e!=nil{return q,ErrOrigin};v:=n;*target=&v}
  }
  for name,target:=range map[string]**int{"StartIndex":&q.StartIndex,"Limit":&q.Limit}{
   if raw:=query(r,name);raw!=""{n,e:=strconv.Atoi(raw);if e!=nil{return q,ErrOrigin};v:=n;*target=&v}
  }
 }
 q.UserId=clientGUID(q.UserId)
 if q.UserId!=""&&!validID(q.UserId){return q,ErrOrigin}
 for i,id:=range q.ChannelIds{
  q.ChannelIds[i]=clientGUID(strings.TrimSpace(id))
  if !validID(q.ChannelIds[i]){return q,ErrOrigin}
 }
 if len(q.ChannelIds)>maxChannels||len(q.Genres)>256||len(q.SearchTerm)>512||q.StartIndex!=nil&&*q.StartIndex<0||q.Limit!=nil&&(*q.Limit<0||*q.Limit>20000){return q,ErrLimit}
 if len(q.SortBy)>1||len(q.SortBy)==1&&!strings.EqualFold(q.SortBy[0],"StartDate"){return q,errUnsupported}
 if len(q.SortOrder)>1||len(q.SortOrder)==1&&!strings.EqualFold(q.SortOrder[0],"Ascending")&&!strings.EqualFold(q.SortOrder[0],"Descending"){return q,errUnsupported}
 return q,nil
}
type guideFilter struct{q guideQuery;minStart,maxStart,minEnd,maxEnd time.Time;now int64}
func makeGuideFilter(q guideQuery,now time.Time)(guideFilter,error){
 q.SearchTerm=strings.ToLower(q.SearchTerm)
 f:=guideFilter{q:q,now:now.Unix()}
 fields:=[]struct{s string;t *time.Time}{{q.MinStartDate,&f.minStart},{q.MaxStartDate,&f.maxStart},{q.MinEndDate,&f.minEnd},{q.MaxEndDate,&f.maxEnd}}
 for _,x:=range fields{if x.s!=""{t,e:=time.Parse(time.RFC3339Nano,x.s);if e!=nil{return f,ErrOrigin};*x.t=t}}
 if f.minStart.IsZero()&&f.minEnd.IsZero()&&q.HasAired==nil{f.minEnd=now}
 return f,nil
}
func genreFlags(genres []string)map[string]bool{
 out:=map[string]bool{}
 for _,g:=range genres{
  switch strings.ToLower(strings.TrimSpace(g)){
  case "movie","movies","film","filme","filmes","cinema":out["IsMovie"]=true
  case "series","série","séries","serie","tv series","soap","soap opera":out["IsSeries"]=true
  case "news","notícias","noticias","informação","information","current affairs":out["IsNews"]=true
  case "children","kids","childrens","infantil","crianças","children's":out["IsKids"]=true
  case "sport","sports","desporto","desportos","esporte","football","futebol":out["IsSports"]=true
  }
 }
 return out
}
func(f guideFilter) matches(v *guideSnapshot,r guideRecord)([]string,map[string]bool,bool){
 if !f.minStart.IsZero()&&r.start<f.minStart.Unix()||!f.maxStart.IsZero()&&r.start>f.maxStart.Unix()||!f.minEnd.IsZero()&&r.end<f.minEnd.Unix()||!f.maxEnd.IsZero()&&r.end>f.maxEnd.Unix(){return nil,nil,false}
 if f.q.IsAiring!=nil&&*f.q.IsAiring!=(r.start<=f.now&&r.end>f.now){return nil,nil,false}
 if f.q.HasAired!=nil&&*f.q.HasAired!=(r.end<=f.now){return nil,nil,false}
 if f.q.SearchTerm!=""&&!strings.Contains(strings.ToLower(v.str(r.title)),f.q.SearchTerm){return nil,nil,false}
 var genres []string
 if raw:=v.str(r.genres);raw!=""{genres=strings.Split(raw,"\x1f")}
 if len(f.q.Genres)>0{
  matched:=false;for _,g:=range genres{for _,want:=range f.q.Genres{if strings.EqualFold(g,want){matched=true}}}
  if !matched{return nil,nil,false}
 }
 flags:=genreFlags(genres)
 for _,x:=range []struct{name string;value *bool}{{"IsMovie",f.q.IsMovie},{"IsSeries",f.q.IsSeries},{"IsNews",f.q.IsNews},{"IsKids",f.q.IsKids},{"IsSports",f.q.IsSports}}{if x.value!=nil&&*x.value!=flags[x.name]{return nil,nil,false}}
 return genres,flags,true
}
type guideChannel struct{id,name,number,image string}

// Polyfin v0.100.1 internal/jellyfin/livetv.go programs: the official
// Web home waits for On Now before loading its other rows. Serve kept
// data; a missing guide is fetched for the next request, not this one.
// Only the existing authorized channel/guide snapshots are used.
func(b *Bridge) keptGuide(s *session)(*part,func(),*guideSnapshot,func()){
 k:=cacheKey{s.scope,"TvChannel"}
 p,e:=b.cachedPart(k)
 if e!=nil||p==nil{return nil,nil,nil,nil}
 release:=func(){b.releasePart(k,p)}
 keys,e:=guideKeys(p);if e!=nil{release();return nil,nil,nil,nil}
 g:=b.guide
 g.mu.Lock()
 v:=g.entries[s.scope]
 if v==nil||v.invalid||!b.now().Before(v.until)||!sameGuideKeys(v.keys,keys)||s.ctx.Err()!=nil{
  g.mu.Unlock();release();return nil,nil,nil,nil
 }
 v.refs++;v.last=b.now()
 g.mu.Unlock()
 return p,release,v,func(){g.release(s.scope,v)}
}

// One bounded refresh per scope, using the existing catalog fetch and
// XMLTV gates. It ends on logout, expiry or the normal import deadline.
// No separate catalog or synthetic programme is introduced.
func(b *Bridge) queueGuide(s *session){
 g:=b.guide
 g.mu.Lock();g.pruneLocked(b.now())
 if s.ctx.Err()!=nil||g.warming[s.scope]!=nil||len(g.warming)>=maxSessions{g.mu.Unlock();return}
 job:=&guideWarm{pending:true};g.warming[s.scope]=job;g.mu.Unlock()
 go func(){
  defer func(){g.mu.Lock();defer g.mu.Unlock();if g.warming[s.scope]==job{
   job.pending=false;job.retry=b.now().Add(guideNoDataTTL)
  }}()
  ctx,cancel:=context.WithTimeout(s.ctx,6*time.Minute);defer cancel()
  if _,e:=b.validateSession(ctx,s);e!=nil{return}
  r:=(&http.Request{}).WithContext(ctx)
  p,release,e:=b.catalogPart(r,s,"TvChannel")
  if e!=nil{if ctx.Err()==nil{log.Print("guide refresh: channel catalog unavailable")};return};defer release()
  _,done,e:=b.guidePart(r,s,p)
  if e!=nil{if ctx.Err()==nil{log.Print("guide refresh: programme data unavailable")};return}
  done()
 }()
}

func(b *Bridge) waitGuideRequest(w http.ResponseWriter,r *http.Request,s *session)bool{
 select{
 case b.guide.requests<-struct{}{}:return true
 case <-r.Context().Done():return false
 case <-s.ctx.Done():w.WriteHeader(401);return false
 }
}
func(b *Bridge) programs(w http.ResponseWriter,r *http.Request,s *session,recommended bool){
 q,e:=readGuideQuery(w,r);if e!=nil{if errors.Is(e,errUnsupported){w.WriteHeader(501)}else{w.WriteHeader(400)};return}
 if q.UserId!=""&&!strings.EqualFold(q.UserId,s.uid){w.WriteHeader(403);return}
 f,e:=makeGuideFilter(q,b.now());if e!=nil{w.WriteHeader(400);return}
 if b.sqlCatalog!=nil{b.sqlPrograms(w,r,s,f,recommended);return}
 var p *part
 var v *guideSnapshot
 var release,done func()
 kept:=recommended&&q.IsAiring!=nil&&*q.IsAiring
 if kept{
  p,release,v,done=b.keptGuide(s)
  if p==nil{
   if s.ctx.Err()!=nil{w.WriteHeader(401);return}
   b.queueGuide(s)
   start:=0;if q.StartIndex!=nil{start=*q.StartIndex}
   writeJSON(w,200,result([]map[string]any{},0,start));return
  }
 }else{
  if !b.waitGuideRequest(w,r,s){return};defer func(){<-b.guide.requests}()
  p,release,e=b.catalogPart(r,s,"TvChannel");if e!=nil{catalogFailure(w,e);return}
  defer release()
  v,done,e=b.guidePart(r,s,p);if e!=nil{catalogFailure(w,e);return}
 }
 if kept{defer release()}
 defer done()
 wanted:=map[string]bool{};for _,id:=range q.ChannelIds{wanted[strings.ToLower(strings.TrimSpace(id))]=true}
 channels:=map[uint32][]guideChannel{}
 for i,row:=range p.records{
  key:=v.keys[strings.TrimSpace(p.str(row.epg))];if key==0{continue}
  x:=p.item(uint32(i))
  if len(wanted)>0&&!wanted[x.id]{continue}
  channels[key]=append(channels[key],guideChannel{x.id,x.name,x.number,x.image})
 }
 // The snapshot's declared time window is explicit in GuideInfo. Do not
 // label an out-of-window query as a complete upstream result.
 for _,t:=range []time.Time{f.minStart,f.maxStart,f.minEnd,f.maxEnd}{
  if !t.IsZero()&&(t.Before(v.from)||t.After(v.to.Add(time.Minute))){w.WriteHeader(400);return}
 }
 start,limit:=0,20000;if recommended{limit=20}
 if q.StartIndex!=nil{start=*q.StartIndex};if q.Limit!=nil{limit=*q.Limit}
 out:=[]map[string]any{};total:=0;desc:=len(q.SortOrder)==1&&strings.EqualFold(q.SortOrder[0],"Descending")
 for i:=range v.rows{
  idx:=i;if desc{idx=len(v.rows)-1-i}
  row:=v.rows[idx];matches:=channels[row.channel];if len(matches)==0{continue}
  genres,flags,ok:=f.matches(v,row);if !ok{continue}
  if recommended&&len(matches)>1{matches=matches[:1]}
  for _,c:=range matches{
   if total>=start&&len(out)<limit{
    out=append(out,b.programDTO(s,v,row,c,genres,flags))
   }
   total++
  }
 }
 if s.ctx.Err()!=nil{w.WriteHeader(401);return}
 if q.Limit==nil&&!recommended&&total-start>limit{w.WriteHeader(503);return}
 writeJSON(w,200,result(out,total,start))
}
func(b *Bridge) guideID(s *session,channel string,r guideRecord,title string)string{return linkedID(programmePrefix,channel,stableID(b.key,"guide-program-v1",s.uid,channel,strconv.FormatInt(r.start,10),strconv.FormatInt(r.end,10),title))}
func(b *Bridge) guideRoute(w http.ResponseWriter,r *http.Request,p string)bool{
 programID:=""
 if strings.HasPrefix(p,"livetv/programs/")&&validID(strings.TrimPrefix(p,"livetv/programs/")){programID=strings.TrimPrefix(p,"livetv/programs/")}
 if p!="livetv/guideinfo"&&p!="livetv/programs"&&p!="livetv/programs/recommended"&&programID==""{return false}
 if r.Method!="GET"&&r.Method!="POST"&&r.Method!="HEAD"{w.WriteHeader(405);return true}
 s,e:=b.lookup(r);if e!=nil{failure(w,e);return true}
 if uid:=query(r,"UserId");uid!=""&&!strings.EqualFold(uid,s.uid){w.WriteHeader(403);return true}
 if p=="livetv/guideinfo"{
  now:=b.now().UTC();from,to:=now.Add(-guidePast),now.Add(guideAhead)
  if b.sqlCatalog!=nil{
   ctx,stop:=sqlContext(r.Context(),s);defer stop()
   st,e:=b.sqlCatalog.store.GuideState(ctx,sqlUUID(s.scope),now)
   if e!=nil{failure(w,ErrOrigin);return true}
   if st.Fetched{from,to=st.From,st.To}
  }else{
   b.guide.mu.Lock();if v:=b.guide.entries[s.scope];v!=nil&&!v.invalid&&now.Before(v.until){from,to=v.from,v.to};b.guide.mu.Unlock()
  }
  writeJSON(w,200,map[string]any{"StartDate":from,"EndDate":to});return true
 }
 _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(6*time.Minute))
 ctx,cancel:=context.WithTimeout(r.Context(),6*time.Minute);defer cancel()
 if programID!=""{if r.Method=="POST"{w.WriteHeader(405);return true};if !b.waitGuideRequest(w,r.WithContext(ctx),s){return true};defer func(){<-b.guide.requests}();v,_,_,e:=b.resolveProgram(r.WithContext(ctx),s,programID);if e!=nil{catalogFailure(w,e);return true};writeJSON(w,200,v);return true}
 b.programs(w,r.WithContext(ctx),s,p=="livetv/programs/recommended")
 return true
}

func(b *Bridge) programDTO(s *session,v *guideSnapshot,row guideRecord,c guideChannel,genres []string,flags map[string]bool)map[string]any{
 dto:=map[string]any{"Id":b.guideID(s,c.id,row,v.str(row.title)),"ServerId":b.serverID,"Name":v.str(row.title),"Type":"Program","MediaType":"Video","ChannelId":c.id,"ChannelName":c.name,"ChannelNumber":c.number,"StartDate":time.Unix(row.start,0).UTC(),"EndDate":time.Unix(row.end,0).UTC(),"RunTimeTicks":(row.end-row.start)*10000000,"Overview":v.str(row.description),"EpisodeTitle":v.str(row.subtitle),"Genres":genres}
 for key,value:=range flags{dto[key]=value}
 if b.sourceFor(s).allowedArtwork(c.image){dto["ChannelPrimaryImageTag"]=b.artTag(s,c.id,"primary")}
 return dto
}
func(b *Bridge) resolveProgram(r *http.Request,s *session,id string)(map[string]any,catalogItem,bool,error){
 if !validID(id)||!strings.HasPrefix(id,programmePrefix){return nil,catalogItem{},false,errNotFound}
 if b.sqlCatalog!=nil{return b.resolveSQLProgram(r,s,id)}
 p,release,e:=b.catalogPart(r,s,"TvChannel");if e!=nil{return nil,catalogItem{},false,e};defer release()
 channel,ok,e:=p.linkedParent(id);if e!=nil{return nil,catalogItem{},false,e};if !ok{return nil,catalogItem{},false,errNotFound}
 v,done,e:=b.guidePart(r,s,p);if e!=nil{return nil,catalogItem{},false,e};defer done()
 key:=v.keys[strings.TrimSpace(channel.epg)];if key==0{return nil,catalogItem{},false,errNotFound}
 for _,row:=range v.rows{
  if row.channel!=key||b.guideID(s,channel.id,row,v.str(row.title))!=id{continue}
  if s.ctx.Err()!=nil{return nil,catalogItem{},false,ErrDenied}
  var genres []string;if x:=v.str(row.genres);x!=""{genres=strings.Split(x,"\x1f")}
  now:=b.now().Unix()
  return b.programDTO(s,v,row,guideChannel{channel.id,channel.name,channel.number,channel.image},genres,genreFlags(genres)),cloneCatalogItem(channel),row.start<=now&&row.end>now,nil
 }
 return nil,catalogItem{},false,errNotFound
}
