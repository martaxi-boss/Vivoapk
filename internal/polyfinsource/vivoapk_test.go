package source

import (
 "bytes"
 "context"
 "fmt"
 "io"
 "log/slog"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "sync/atomic"
 "testing"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/polyfinaccounts"
)

type strictTestOpener struct{reads atomic.Int32}
func(o *strictTestOpener) Open(ctx context.Context,method,target string,header http.Header,_ bool)(*http.Response,error){
 if ctx.Err()!=nil{return nil,ctx.Err()}
 rg:=header.Get("Range")
 a,b,ok:=strings.Cut(strings.TrimPrefix(rg,"bytes="),"-")
 first,e1:=strconv.ParseInt(a,10,64);last,e2:=strconv.ParseInt(b,10,64)
 const total=3*blockSize
 if method!="GET"||!ok||e1!=nil||e2!=nil||first<0||last!=first+blockSize-1||last>=total{return nil,Final(fmt.Errorf("unbounded fixture request"))}
 o.reads.Add(1)
 data:=bytes.Repeat([]byte{byte(first/blockSize+1)},blockSize)
 u,_:=url.Parse(target)
 return &http.Response{StatusCode:206,ContentLength:blockSize,
  Header:http.Header{"Content-Range":{fmt.Sprintf("bytes %d-%d/%d",first,last,total)},"Content-Type":{"video/mp4"}},
  Body:io.NopCloser(bytes.NewReader(data)),Request:&http.Request{URL:u}},nil
}

func TestVivoAPKStrictQuota(t *testing.T){
 o:=&strictTestOpener{}
 c,e:=newVivoAPK(t.TempDir(),2*blockSize,o,slog.Default());if e!=nil{t.Fatal(e)}
 defer c.Close()
 id:=accounts.ID{1}
 s:=c.Open(id,Location{URL:"http://vivoapk-source.invalid/test",Size:3*blockSize,Analyzed:3*blockSize,Transient:true},nil)
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 for _,block:=range []int{0,0,1,2,2}{
  buf:=make([]byte,16)
  n,e:=s.ReadAt(ctx,buf,int64(block)*blockSize+17)
  if e!=nil||n!=len(buf)||!bytes.Equal(buf,bytes.Repeat([]byte{byte(block+1)},16)){t.Fatal("cached fixture",block,n,e)}
  if u:=c.Usage();u.Used>u.Limit||u.Limit!=2*blockSize{t.Fatal("strict quota overrun",u)}
 }
 if o.reads.Load()!=3{t.Fatal("cache hit or speculative read",o.reads.Load())}
 s.Release();c.Forget(id)
 if u:=c.Usage();u.Used!=0||u.Kept!=0{t.Fatal("forget left chunks",u)}
 t.Log("POLYFIN_ORIGINAL_BLOCK_LRU_STRICT_QUOTA_AND_FORGET=PASS")
}
