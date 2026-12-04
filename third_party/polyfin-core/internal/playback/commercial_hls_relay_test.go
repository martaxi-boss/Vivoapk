package playback

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
)

// The production relay and physical admission work together, not just
// in isolated unit tests. Rolling playlists and parallel segment requests
// use exactly one authorized upstream HTTP body; original TS bytes,
// byte ranges and the identity of overlapping links survive the relay.
func TestVivoAPKCommercialHLSRelayContinuity(t *testing.T) {
	var reload, active, peak, hits atomic.Int32
	var revoked atomic.Bool
	packets:=make([]byte,188*20)
	for i:=0;i<len(packets);i+=188{packets[i],packets[i+1],packets[i+2],packets[i+3]=0x47,0x1f,0xff,0x10}
	origin:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		n:=active.Add(1)
		defer active.Add(-1)
		for p:=peak.Load();n>p&&!peak.CompareAndSwap(p,n);p=peak.Load(){}
		hits.Add(1)
		if strings.HasSuffix(r.URL.Path,".m3u8"){
			seq:=reload.Add(1)
			w.Header().Set("Content-Type","application/vnd.apple.mpegurl")
			fmt.Fprintf(w,"#EXTM3U\n#EXT-X-TARGETDURATION:2\n#EXT-X-MEDIA-SEQUENCE:%d\n#EXTINF:2,\npart%d.ts\n#EXTINF:2,\npart%d.ts\n",seq,seq,seq+1)
			return
		}
		if !strings.HasSuffix(r.URL.Path,".ts"){http.NotFound(w,r);return}
		// Make overlap of simultaneous player requests observable without
		// relying on a slow real provider or an external stream.
		select{case <-time.After(35*time.Millisecond):case <-r.Context().Done():return}
		w.Header().Set("Content-Type","video/mp2t")
		http.ServeContent(w,r,"part.ts",time.Time{},bytes.NewReader(packets))
	}))
	t.Cleanup(origin.Close)
	s:=newService(t,physicalHTTPFixture{origin.Client()},"ffprobe-not-installed",nil)
	id:=func(n byte)accounts.ID{v:=accounts.ID{n};v[6]=0x80;v[8]=0x80;return v}
	owner:=id(3)
	s.LiveSources(func(context.Context,accounts.ID)(iptv.Limit,error){
		if revoked.Load(){return iptv.Limit{},iptv.ErrLoginRefused}
		return iptv.Limit{Connections:1,Subscription:owner},nil
	},nil)
	v:=library.Version{ID:id(4),URL:origin.URL+"/private/live.m3u8",Origin:library.Origin{Addon:id(1),Type:"tv",ID:iptv.IDPrefix+"fixture"}}
	signer:=s.Signer()
	const grant="fixture-relay-grant"
	link:=func(target,name string)string{
		sealed:=signer.StableLink(grant,target)
		if sealed==""{return ""}
		return "https://relay.example/live/media?"+url.Values{"sealed":{sealed}}.Encode()
	}
	target:=func(uri string)(string,error){
		u,err:=url.Parse(uri)
		if err!=nil{return "",err}
		return signer.OpenLink(grant,u.Query().Get("sealed"))
	}
	serve:=func(version library.Version,at,byteRange string)(int,[]byte,error){
		r:=httptest.NewRequestWithContext(t.Context(),http.MethodGet,"https://relay.example/live/media",nil)
		if byteRange!=""{r.Header.Set("Range",byteRange)}
		w:=httptest.NewRecorder()
		err:=s.ServeLive(w,r,version,at,link)
		return w.Code,w.Body.Bytes(),err
	}
	var previous []string
	for i:=0;i<12;i++{
		status,body,err:=serve(v,v.URL,"")
		if err!=nil||status!=http.StatusOK{t.Fatalf("playlist reload %d: %d %v",i,status,err)}
		if strings.Contains(string(body),origin.URL){t.Fatal("origin address leaked")}
		var current []string
		for _,line:=range strings.Split(string(body),"\n"){
			if strings.HasPrefix(line,"https://relay.example/"){current=append(current,line)}
		}
		if len(current)!=2{t.Fatal("invalid rolling playlist")}
		if len(previous)>0&&previous[1]!=current[0]{t.Fatalf("overlapping segment changed at reload %d",i)}
		var wg sync.WaitGroup
		errs:=make(chan error,len(current))
		for _,uri:=range current{
			wg.Add(1)
			go func(uri string){
				defer wg.Done()
				at,err:=target(uri)
				if err!=nil{errs<-err;return}
				status,data,err:=serve(v,at,"")
				if err!=nil||status!=http.StatusOK||!bytes.Equal(data,packets){errs<-fmt.Errorf("segment delivery %d bytes=%d: %v",status,len(data),err)}
			}(uri)
		}
		wg.Wait()
		close(errs)
		for err:=range errs{t.Fatal(err)}
		previous=current
	}
	at,err:=target(previous[1])
	if err!=nil{t.Fatal(err)}
	status,data,err:=serve(v,at,"bytes=0-1879")
	if status!=http.StatusPartialContent||err!=nil||!bytes.Equal(data,packets[:1880]){
		t.Fatalf("byte range was not preserved: %d bytes=%d %v",status,len(data),err)
	}
	// The preceding logical hold is idle and the physical bodies have
	// closed; the next channel on the other assigned DNS can start.
	next:=v
	next.ID=id(5);next.Origin.Addon=id(2)
	status,_,err=serve(next,v.URL,"")
	if status!=http.StatusOK||err!=nil{t.Fatal("channel switch after idle release",status,err)}
	if peak.Load()>1{t.Fatalf("provider quota exceeded: peak=%d",peak.Load())}
	s.physical.mu.Lock()
	left:=len(s.physical.groups)
	s.physical.mu.Unlock()
	if left!=0{t.Fatal("physical connections retained after response completion")}
	before:=hits.Load()
	revoked.Store(true)
	status,_,err=serve(next,v.URL,"")
	if status!=http.StatusServiceUnavailable||err==nil||hits.Load()!=before{t.Fatal("revocation reached provider",status,err)}
	t.Logf("COMMERCIAL_HLS_RELAY=PASS reloads=12 segments=24 peak_physical=%d range_bytes=1880",peak.Load())
}
