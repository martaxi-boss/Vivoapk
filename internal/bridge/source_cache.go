package bridge

import (
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "log/slog"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfinaccounts"
 "github.com/martaxi-boss/Vivoapk/internal/polyfinsource"
)

func sourceIDZero()accounts.ID{return accounts.ID{}}
func grantSourceID(token string)accounts.ID{
 // Never reveal the playback grant or upstream URL in a cache filename.
 digest:=sha256.Sum256([]byte("vivoapk-source-grant-v1:"+token))
 var id accounts.ID;copy(id[:],digest[:16]);return id
}

// Cache contents are exclusively original block directories, in a distinct
// owner-only directory outside encrypted user state. Never recurse into
// a symlink, other cache, arbitrary directory or protected state.
func checkSourceCacheDir(dir string)error{
 if !filepath.IsAbs(dir)||dir!=filepath.Clean(dir)||dir=="/"{return ErrOrigin}
 real,e:=filepath.EvalSymlinks(dir);if e!=nil||real!=dir{return ErrOrigin}
 st,e:=os.Lstat(dir);if e!=nil||!st.IsDir()||st.Mode().Perm()!=0700{return ErrOrigin}
 entries,e:=os.ReadDir(dir);if e!=nil{return ErrOrigin}
 for _,entry:=range entries{
  name:=entry.Name();id:=strings.TrimSuffix(name,".blocks")
  if !strings.HasSuffix(name,".blocks")||!validID(id)||id!=strings.ToLower(id){return ErrOrigin}
  i,e:=entry.Info();if e!=nil||!i.IsDir()||i.Mode().Perm()!=0700{return ErrOrigin}
  folder:=filepath.Join(dir,name)
  if real,e:=filepath.EvalSymlinks(folder);e!=nil||real!=folder{return ErrOrigin}
  files,e:=os.ReadDir(folder);if e!=nil{return ErrOrigin}
  for _,file:=range files{
   n,e:=strconv.ParseInt(file.Name(),10,64)
   if file.Name()!="state"&&(e!=nil||n<0||strconv.FormatInt(n,10)!=file.Name()){return ErrOrigin}
   i,e:=file.Info();if e!=nil||!i.Mode().IsRegular()||i.Mode().Perm()!=0600{return ErrOrigin}
  }
 }
 return nil
}

type closedSourceOpener struct{}
func(closedSourceOpener) Open(context.Context,string,string,http.Header,bool)(*http.Response,error){
 return nil,source.Final(ErrDenied)
}

// Configure once before serving. The dedicated directory must be prepared
// by the existing installation gate; startup itself uses original load()
// to erase only the checked *.blocks from a previous process.
func(b *Bridge) ConfigureSourceCache(dir string)error{
 if b.media.sourceCache!=nil||b.state.dir!=""&&(dir==b.state.dir||strings.HasPrefix(dir,b.state.dir+"/")||strings.HasPrefix(b.state.dir,dir+"/")){return ErrOrigin}
 if e:=checkSourceCacheDir(dir);e!=nil{return e}
 cache,e:=source.NewVivoAPK(dir,closedSourceOpener{},slog.Default());if e!=nil{return ErrOrigin}
 b.media.sourceCache=cache
 return nil
}
func(b *Bridge) CloseSourceCache(){
 if c:=b.media.sourceCache;c!=nil{if e:=c.Close();e!=nil{slog.Error("source cache cleanup failed")}}
}

// The original cache can never open a provider link directly. Its location
// is an opaque per-grant placeholder; only this existing media path knows
// the authorized URL. It returns one fully verified block, closes the
// upstream body, and releases its subscription connection before serving
// from the original cache. No speculative next-file/episode request.
type grantCacheOpener struct{b *Bridge;g *playGrant}
func(o grantCacheOpener) Open(parent context.Context,method,target string,header http.Header,_ bool)(*http.Response,error){
 b,g:=o.b,o.g
 expected:="http://vivoapk-source.invalid/"+g.cacheID.String()
 if method!="GET"||target!=expected||g.ctx.Err()!=nil{return nil,source.Final(ErrDenied)}
 span,ok:=requestedSpan(header.Get("Range"),g.meta.size)
 if !ok||span.length()>probeRequest{return nil,source.Final(errMediaFormat)}
 ctx,cancel:=context.WithTimeout(parent,mediaStall);defer cancel()
 stop:=context.AfterFunc(g.ctx,cancel);defer stop()
 s,e:=b.validateSession(ctx,g.owner);if e!=nil{return nil,source.Final(e)}
 s.mu.Lock();limit:=s.auth.connections;s.mu.Unlock()
 if limit<=0||b.media.overLimit(s.uid,limit){return nil,source.Final(errMediaLimit)}
 release,e:=b.media.acquire(ctx,s,g,limit);if e!=nil{return nil,source.Final(e)};defer release()
 buf:=make([]byte,span.length())
 actual,typ,e:=b.sourceFor(s).readRangeBlock(ctx,g.source,header.Get("Range"),g.meta.size,buf)
 if e!=nil||actual!=span{if e==nil{e=ErrOrigin};return nil,source.Final(e)}
 if ctx.Err()!=nil||g.ctx.Err()!=nil{return nil,source.Final(ErrDenied)}
 u,_:=url.Parse(expected)
 return &http.Response{StatusCode:206,ContentLength:span.length(),
  Header:http.Header{"Content-Range":{fmt.Sprintf("bytes %d-%d/%d",span.start,span.end,span.total)},"Content-Type":{typ},"Content-Length":{strconv.FormatInt(span.length(),10)}},
  Body:io.NopCloser(bytes.NewReader(buf)),Request:&http.Request{URL:u}},nil
}

func(b *Bridge) openGrantSource(g *playGrant)(*source.Source,func(),error){
 m:=b.media;m.mu.Lock();defer m.mu.Unlock()
 if m.sourceCache==nil||m.grants[g.id]!=g||g.ctx.Err()!=nil||g.cacheID==sourceIDZero()||g.meta.size<=0{return nil,nil,errMediaGrant}
 // Two bounded blocks cover the original worker and the verified adapter.
 const cost=2*probeRequest
 if !b.budget.reserve(cost){return nil,nil,ErrLimit}
 loc:=source.Location{URL:"http://vivoapk-source.invalid/"+g.cacheID.String(),Size:g.meta.size,Analyzed:g.meta.size,
  Opener:grantCacheOpener{b,g},Confined:true,Transient:true}
 src:=m.sourceCache.Open(g.cacheID,loc,nil)
 g.inFlight++;g.touched=time.Now()
 var once sync.Once
 release:=func(){once.Do(func(){
  src.Release()
  b.budget.release(cost)
  m.mu.Lock();g.inFlight--;g.touched=time.Now();m.signal();m.mu.Unlock()
 })}
 return src,release,nil
}

func readCachedBlock(ctx context.Context,s *source.Source,buf []byte,off int64)error{
 if ctx.Err()!=nil{return ErrDenied}
 n,e:=s.ReadAt(ctx,buf,off)
 if ctx.Err()!=nil{return ErrDenied}
 if e!=nil{return e}
 if n!=len(buf){return ErrOrigin}
 return nil
}
