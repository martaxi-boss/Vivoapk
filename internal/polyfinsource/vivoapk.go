// Native Polyfin source-cache profile used by VivoAPK.
// MIT; upstream internal/source/source.go and persist.go, v0.100.1.
package source

import (
 "errors"
 "log/slog"
 "os"
 "time"
)

// Off is the original 2 GB profile, without cross-start retention or
// replay credits. No warm/preload is ever scheduled by the bridge.
const OffBytes int64 = 2_000_000_000

// NewVivoAPK uses the original cache, reader, block files and eviction
// machinery. The provider allows as little as one connection per account;
// this restricted mode fetches exactly one block, never ahead of a reader.
// A block is its own chunk so quota admission never evicts part of a write.
func NewVivoAPK(dir string, opener Opener, logger *slog.Logger)(*Cache,error){
 return newVivoAPK(dir,OffBytes,opener,logger)
}

func newVivoAPK(dir string,limit int64,opener Opener,logger *slog.Logger)(*Cache,error){
 if limit<blockSize||opener==nil||logger==nil{return nil,errors.New("invalid source cache policy")}
 c,e:=New(dir,func()Policy{return Policy{Limit:limit,Keep:0,Credit:0}},opener,logger)
 if e!=nil{return nil,e}
 c.strictLimit=true
 c.chunkBlocks=1
 c.readahead=0
 c.aheadBudget=func()int64{return 0}
 c.connections=1
 c.linger=0
 c.attachedLinger=0
 return c,nil
}

// Reuse Polyfin's score and evict, but admit the next block before writing.
// The upstream protectedFor rule can exceed a soft quota if all chunks are
// recent. When necessary select the oldest recent chunk as a last resort.
// The writer gate remains held until store accounts for the bytes.
func(c *Cache) admitBlock(s *Source,key chunkKey,n int64)error{
 c.mu.Lock();defer c.mu.Unlock()
 if c.closed||s.ctx.Err()!=nil||c.sources[s.id]!=s{return errDiscarded}
 limit:=c.policy().Limit-c.othersUsed()
 if n<=0||n>limit{return errors.New("source block exceeds cache quota")}
 if _,ok:=c.chunks[key];ok{return nil}
 protected:=c.now().Add(-protectedFor)
 for c.used>limit-n{
  var oldest chunkKey;var found *chunkUse;var score time.Time
  for candidate,use:=range c.chunks{
   if candidate==key||!use.touched.Before(protected){continue}
   if at:=c.score(candidate,use,c.policy().Credit);found==nil||at.Before(score){oldest,found,score=candidate,use,at}
  }
  if found==nil{
   for candidate,use:=range c.chunks{
    if candidate==key{continue}
    if at:=c.score(candidate,use,c.policy().Credit);found==nil||at.Before(score){oldest,found,score=candidate,use,at}
   }
  }
  if found==nil{return errors.New("source cache quota exhausted")}
  folder:=c.sources[oldest.source]
  path:="";if folder!=nil{path=folder.chunkPath(oldest.index)}
  c.evict(oldest,found)
  if path!=""{if _,e:=os.Lstat(path);!os.IsNotExist(e){return errors.New("source cache eviction failed")}}
 }
 return nil
}
