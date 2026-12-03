package bridge

import (
 "context"
 "encoding/hex"
 "errors"
 "log"
 "github.com/jackc/pgx/v5/pgconn"
 "net/url"
 "strconv"
 "strings"
 "sync"
 "time"

 "github.com/jackc/pgx/v5/pgtype"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/martaxi-boss/Vivoapk/internal/polyfiniptv"
)

// Only authenticated session scopes reach the original Polyfin SQL
// catalogue. The old compact parts are not retained by production.
type sqlCatalog struct{
 store *polyfiniptv.Store
 pool *pgxpool.Pool
 ctx context.Context
 cancel context.CancelFunc
 mu sync.Mutex
 jobs,guideJobs map[string]chan struct{}
 gate,guideGate chan struct{}
 wg sync.WaitGroup
 closed bool
}
func newSQLCatalog(pool *pgxpool.Pool)*sqlCatalog{
 ctx,cancel:=context.WithCancel(context.Background())
 return &sqlCatalog{store:polyfiniptv.NewStore(pool),pool:pool,ctx:ctx,cancel:cancel,jobs:map[string]chan struct{}{},guideJobs:map[string]chan struct{}{},gate:make(chan struct{},1),guideGate:make(chan struct{},1)}
}

// Startup only. Same already-installed PostgreSQL server, local peer
// authentication, no global service or database credentials in Git.
func(b *Bridge) ConfigurePostgres(ctx context.Context)error{
 if b.sqlCatalog!=nil{return ErrOrigin}
 cfg,e:=pgxpool.ParseConfig("postgresql:///vivoapk?host=/var/run/postgresql&user=vivoapk&sslmode=disable")
 if e!=nil{return ErrOrigin}
 cfg.MaxConns=10;cfg.MinConns=0
 cfg.ConnConfig.RuntimeParams["application_name"]="vivoapk"
 cfg.ConnConfig.RuntimeParams["search_path"]="vivoapk_catalog,pg_catalog"
 cfg.ConnConfig.RuntimeParams["statement_timeout"]="300000"
 cfg.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"]="300000"
 pool,e:=pgxpool.NewWithConfig(ctx,cfg);if e!=nil{return ErrOrigin}
 c:=newSQLCatalog(pool)
 if e=pool.Ping(ctx);e==nil{e=c.store.Init(ctx)}
 if e!=nil{c.cancel();pool.Close();return ErrOrigin}
 b.sqlCatalog=c
 return nil
}
func(b *Bridge) ClosePostgres(){
 c:=b.sqlCatalog;if c==nil{return}
 c.mu.Lock();c.closed=true;c.cancel();c.mu.Unlock()
 c.wg.Wait();c.pool.Close()
}
func sqlUUID(id string)pgtype.UUID{
 var x pgtype.UUID
 if n,e:=hex.Decode(x.Bytes[:],[]byte(id));e==nil&&n==16{x.Valid=true}
 return x
}
func sqlItem(x polyfiniptv.Item)catalogItem{
 return catalogItem{id:hex.EncodeToString(x.ID.Bytes[:]),key:x.Key,kind:x.Kind,name:x.Name,category:x.Category,number:x.Number,image:x.Image,extension:x.Extension,epg:x.EPG,modified:x.Modified,added:x.Added,year:x.Year}
}
func sqlKinds(parts []*part)[]string{
 out:=make([]string,0,len(parts));for _,p:=range parts{out=append(out,p.kind)};return out
}
func sqlError(e error)error{
 if e==nil{return nil}
 if errors.Is(e,polyfiniptv.ErrWholeLiveLimit){return ErrLimit}
 return ErrOrigin
}
func sqlContext(ctx context.Context,s *session)(context.Context,func()){
 ctx,cancel:=context.WithCancel(ctx);stop:=context.AfterFunc(s.ctx,cancel)
 return ctx,func(){stop();cancel()}
}
func sqlArtwork(p *Provider,a account,address string)string{
 if !p.allowedArtwork(address){return ""}
 u,e:=url.Parse(address);if e!=nil{return ""}
 // Provider-controlled artwork is public content only. Reject the
 // subscription values wherever they occur as complete URL components,
 // including encoded paths and query parameters; never copy auth headers.
 if strings.ContainsAny(address,"\r\n\x00"){return ""}
 for _,v:=range strings.Split(u.Path,"/"){if v!=""&&(v==a.name||v==a.password){return ""}}
 query,e:=url.ParseQuery(u.RawQuery);if e!=nil{return ""}
 for k,values:=range query{
  switch strings.ToLower(k){case "username","user","password","pass","token","api_key","apikey","access_token","auth":return ""}
  for _,v:=range values{if v==a.name||v==a.password{return ""}}
 }
 return address
}

// The original Xtream decoder feeds PostgreSQL in bounded COPY batches.
// No total catalogue is charged to the retained-media RAM budget.
func(b *Bridge) streamSQL(ctx context.Context,s *session,typ string,add func(polyfiniptv.Title,polyfiniptv.Entry)error)error{
 kind:="";switch typ{case "movie":kind="Movie";case "series":kind="Series";case "live":kind="TvChannel";default:return ErrOrigin}
 p:=b.sourceFor(s)
 return p.walkCatalog(ctx,s.account,kind,nil,func(x catalogItem,category string)error{
   id:=sqlUUID(stableID(b.key,"item",s.itemScope(),kind,x.key))
   image:=sqlArtwork(p,s.account,x.image)
   if kind=="TvChannel"{
    n,_:=strconv.Atoi(strings.SplitN(x.number,".",2)[0]);if n<0||n>2147483647{n=0}
    guideNumber:="";if strings.Contains(x.number,"."){guideNumber=x.number}
    return add(polyfiniptv.Title{},polyfiniptv.Entry{JellyfinID:id,ID:x.key,Name:x.name,Group:category,Logo:image,GuideID:x.epg,Number:n,GuideNumber:guideNumber})
   }
   t:=polyfiniptv.Title{Type:typ,JellyfinID:id,Key:x.key,Name:x.name,Category:category,Poster:image,Extension:x.extension,Year:x.year,Version:x.modified}
   if x.added>0{at:=time.Unix(x.added,0).UTC();t.Added=&at}
   return add(t,polyfiniptv.Entry{})
 })
}

func catalogSQLDiagnostic(stage string,e error){
 if e==nil{return}
 reason:="invalid_or_unavailable"
 var pg *pgconn.PgError
 if errors.As(e,&pg){reason="sqlstate_"+pg.Code}
 if errors.Is(e,ErrLimit){reason="capacity"}
 if errors.Is(e,ErrDenied){reason="denied"}
 if errors.Is(e,context.Canceled)||errors.Is(e,context.DeadlineExceeded){reason="canceled_or_timeout"}
 log.Printf("catalog SQL %s: %s",stage,reason)
}

// Recheck authorization without refreshing the client's inactivity clock.
// No background task creates sessions or retains plaintext credentials
// beyond the existing authenticated, cancellable session.
func(b *Bridge) refreshAuthorization(ctx context.Context,s *session)(*time.Time,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.expired(b.now()){return nil,ErrDenied}
 if b.now().Sub(s.checked)>=checkTTL{
  a,e:=b.revalidateSource(ctx,s,b.now());if e!=nil{return nil,e}
  s.auth=a;s.checked=b.now()
 }
 if s.expired(b.now()){return nil,ErrDenied}
 if s.auth.expiry.IsZero(){return nil,nil}
 expiry:=s.auth.expiry;return &expiry,nil
}

func(b *Bridge) queueSQLRefresh(s *session)<-chan struct{}{
 c:=b.sqlCatalog
 c.mu.Lock();defer c.mu.Unlock()
 if c.closed||s.ctx.Err()!=nil{return nil}
 if done:=c.jobs[s.scope];done!=nil{return done}
 done:=make(chan struct{});c.jobs[s.scope]=done;c.wg.Add(1)
 go func(){
  defer c.wg.Done()
  defer func(){c.mu.Lock();delete(c.jobs,s.scope);close(done);c.mu.Unlock()}()
  ctx,cancel:=context.WithTimeout(c.ctx,20*time.Minute);defer cancel()
  stop:=context.AfterFunc(s.ctx,cancel);defer stop()
  select{case c.gate<-struct{}{}:defer func(){<-c.gate}();case <-ctx.Done():return}
  source:=sqlUUID(s.scope)
  state,e:=c.store.RefreshState(ctx,source,b.now());if e!=nil{catalogSQLDiagnostic("read_state",e);return};if !state.Due||ctx.Err()!=nil{return}
  at:=b.now().UTC().Truncate(time.Microsecond)
  _,e=b.refreshAuthorization(ctx,s)
  if e==nil{
   var counts polyfiniptv.SnapshotCounts
   counts,e=c.store.ReplaceAuthorizedStream(ctx,source,at,func(typ string,add func(polyfiniptv.Title,polyfiniptv.Entry)error)error{
    return b.streamSQL(ctx,s,typ,add)
   },func(ctx context.Context)(*time.Time,error){return b.refreshAuthorization(ctx,s)})
   if e==nil{log.Printf("catalog SQL snapshot committed: movies=%d series=%d channels=%d",counts.Movies,counts.Series,counts.Channels)}
  }
  if e!=nil{catalogSQLDiagnostic("refresh",e)}
  if errors.Is(e,ErrDenied){if ctx.Err()==nil{b.revokeScope(s)};return}
  if e!=nil&&ctx.Err()==nil{
   var retry retryOriginError;after:=time.Duration(0)
   if errors.As(e,&retry){after=retry.after}
   // Preserve the last complete generation, and persist the original
   // Polyfin retry schedule. No provider error text reaches SQL or logs.
   if err:=c.store.RecordFailure(ctx,source,at,after);err!=nil{catalogSQLDiagnostic("record_failure",err)}
  }
 }()
 return done
}

func(b *Bridge) ensureSQL(ctx context.Context,s *session,wait bool)error{
 c:=b.sqlCatalog
 ctx,stop:=sqlContext(ctx,s);defer stop()
 if s.ctx.Err()!=nil{return ErrDenied}
 st,e:=c.store.RefreshState(ctx,sqlUUID(s.scope),b.now());if e!=nil{catalogSQLDiagnostic("ensure_state",e);return ErrOrigin}
 if st.Fetched{if st.Due{b.queueSQLRefresh(s)};return nil}
 if !wait{return ErrOrigin}
 var done <-chan struct{}
 if st.Due{done=b.queueSQLRefresh(s)}else{c.mu.Lock();done=c.jobs[s.scope];c.mu.Unlock()}
 if done==nil{return ErrOrigin}
 timeout,cancel:=context.WithTimeout(ctx,100*time.Second);defer cancel()
 select{case <-done:case <-timeout.Done():return ErrOrigin}
 if s.ctx.Err()!=nil{return ErrDenied}
 st,e=c.store.RefreshState(ctx,sqlUUID(s.scope),b.now());if e!=nil||!st.Fetched{return ErrOrigin}
 return nil
}
func(b *Bridge) sweepSQL(sessions []*session){
 c:=b.sqlCatalog
 ctx,cancel:=context.WithTimeout(c.ctx,5*time.Second);defer cancel()
 _=c.store.PruneExpired(ctx,b.now())
 seen:=map[string]bool{}
 for _,s:=range sessions{
  if s.ctx.Err()!=nil||seen[s.scope]{continue};seen[s.scope]=true
  st,e:=c.store.RefreshState(ctx,sqlUUID(s.scope),b.now())
  if e==nil&&st.Due{b.queueSQLRefresh(s)}
  if e==nil&&st.Fetched{if g,e:=c.store.GuideState(ctx,sqlUUID(s.scope),b.now());e==nil&&g.Due{b.queueSQLGuide(s)}}
 }
}
func(b *Bridge) deleteSQLCatalog(scope string){
 c:=b.sqlCatalog
 ctx,cancel:=context.WithTimeout(c.ctx,5*time.Second);defer cancel()
 _=c.store.DeleteSource(ctx,sqlUUID(scope))
}

func(b *Bridge) sqlFacets(ctx context.Context,s *session,parts []*part)([]string,[]int32,error){
 ctx,stop:=sqlContext(ctx,s);defer stop()
 names,years,e:=b.sqlCatalog.store.Facets(ctx,sqlUUID(s.scope),sqlKinds(parts))
 return names,years,sqlError(e)
}
func(b *Bridge) catalogPage(ctx context.Context,s *session,parts []*part,f catalogFilter,order string,desc bool,start,limit int)([]catalogItem,int,error){
 if b.sqlCatalog==nil{
  if limit==-1{n:=0;for _,p:=range parts{n+=p.count(f)};if n-start>20000{return nil,0,ErrLimit};limit=max(0,n-start)}
  out,n:=catalogWindow(parts,f,order,desc,start,limit);return out,n,nil
 }
 if len(parts)==0{return []catalogItem{},0,nil}
 ctx,stop:=sqlContext(ctx,s);defer stop()
 q:=polyfiniptv.ItemQuery{Kinds:sqlKinds(parts),Term:f.term,Order:order,Desc:desc,Start:start,Limit:limit}
 if f.genres!=nil{q.Genres=[]string{};for genre:=range f.genres{if genre!="\x00"{q.Genres=append(q.Genres,genre)}}}
 for y:=range f.years{q.Years=append(q.Years,int32(y))}
 if f.ids!=nil{
  q.IDs=[]pgtype.UUID{};for id:=range f.ids{if f.user.matches(f.marks[id]){q.IDs=append(q.IDs,pgtype.UUID{Bytes:id,Valid:true})}}
 }else if !f.user.empty(){
  if f.user.matches(userMark{}){
   for id,m:=range f.marks{if !f.user.matches(m){q.ExcludeIDs=append(q.ExcludeIDs,pgtype.UUID{Bytes:id,Valid:true})}}
  }else{
   q.IDs=[]pgtype.UUID{};for id,m:=range f.marks{if f.user.matches(m){q.IDs=append(q.IDs,pgtype.UUID{Bytes:id,Valid:true})}}
  }
 }
 items,n,e:=b.sqlCatalog.store.Items(ctx,sqlUUID(s.scope),q);if e!=nil{return nil,0,sqlError(e)}
 out:=make([]catalogItem,0,len(items));for _,x:=range items{out=append(out,sqlItem(x))}
 return out,n,nil
}
func(b *Bridge) sqlFind(ctx context.Context,s *session,id string,kinds []string)(catalogItem,bool,error){
 ctx,stop:=sqlContext(ctx,s);defer stop()
 x,ok,e:=b.sqlCatalog.store.FindItem(ctx,sqlUUID(s.scope),sqlUUID(id),kinds)
 return sqlItem(x),ok,sqlError(e)
}
func(b *Bridge) sqlLinked(ctx context.Context,s *session,kind,prefix string)(catalogItem,bool,error){
 ctx,stop:=sqlContext(ctx,s);defer stop()
 x,ok,e:=b.sqlCatalog.store.LinkedParent(ctx,sqlUUID(s.scope),kind,prefix)
 return sqlItem(x),ok,sqlError(e)
}
func(b *Bridge) sqlNavigationCounts(ctx context.Context,s *session,counts *navigationCounts,marks markMap,filter bool)error{
 ctx,stop:=sqlContext(ctx,s);defer stop()
 st,e:=b.sqlCatalog.store.RefreshState(ctx,sqlUUID(s.scope),b.now());if e!=nil{return ErrOrigin};if !st.Fetched{return nil}
 var excluded []pgtype.UUID
 if filter{for id,m:=range marks{if m.Favorite{excluded=append(excluded,sqlUUID(id))}}}
 for _,kind:=range kinds{
  _,n,e:=b.sqlCatalog.store.Items(ctx,sqlUUID(s.scope),polyfiniptv.ItemQuery{Kinds:[]string{kind},ExcludeIDs:excluded,Limit:0})
  if e!=nil{return sqlError(e)};counts.add(kind,n)
 }
 excludedChildren:=[]string{}
 if filter{for id,m:=range marks{if m.Favorite{excludedChildren=append(excludedChildren,id)}}}
 seasons,episodes,e:=b.sqlCatalog.store.KnownChildCounts(ctx,sqlUUID(s.scope),b.now(),excludedChildren)
 if e!=nil{return sqlError(e)}
 counts.add("Season",seasons);counts.add("Episode",episodes)
 return nil
}

