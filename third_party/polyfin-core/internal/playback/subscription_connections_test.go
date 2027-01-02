package playback

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/source"
)

type physicalHTTPFixture struct{ client *http.Client }
func (f physicalHTTPFixture) Open(ctx context.Context,method,target string,header http.Header,confined bool)(*http.Response,error){
	if !confined{return nil,errors.New("commercial origin not confined")}
	r,err:=http.NewRequestWithContext(ctx,method,target,nil)
	if err!=nil{return nil,err}
	r.Header=header.Clone()
	return f.client.Do(r)
}

// Count actual in-flight HTTP handlers across two distinct origin servers.
// Keep the first response open after its headers, try independent opens
// of the same version, a cache Range and the Smart TV origin. No request
// may reach either server until its physical place is available.
func TestSubscriptionPhysicalConnections(t *testing.T){
	var active,peak,calls atomic.Int32
	firstRelease:=make(chan struct{})
	started:=make(chan struct{},8)
	handler:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		n:=active.Add(1)
		defer active.Add(-1)
		for p:=peak.Load();n>p&&!peak.CompareAndSwap(p,n);p=peak.Load(){}
		calls.Add(1)
		started<-struct{}{}
		w.Header().Set("Content-Type","video/mp2t")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		if strings.Contains(r.URL.Path,"hold"){
			select{case <-firstRelease:case <-r.Context().Done():return}
		}
		_,_=io.WriteString(w,"media")
	})
	normal:=httptest.NewServer(handler)
	defer normal.Close()
	smart:=httptest.NewServer(handler)
	defer smart.Close()
	s:=&Service{opener:physicalHTTPFixture{normal.Client()}}
	id:=func(n byte)accounts.ID{v:=accounts.ID{n};v[6]=0x80;v[8]=0x80;return v}
	normalID,smartID,sub,other:=id(1),id(2),id(3),id(4)
	var revoked atomic.Bool
	s.LiveSources(func(_ context.Context,sourceID accounts.ID)(iptv.Limit,error){
		if revoked.Load()||sourceID==id(9){return iptv.Limit{},iptv.ErrLoginRefused}
		group:=sub
		if sourceID==other{group=other}
		return iptv.Limit{Connections:1,Subscription:group},nil
	},nil)
	v:=library.Version{ID:id(5),URL:normal.URL+"/hold",Origin:library.Origin{Addon:normalID,Type:"movie",ID:iptv.IDPrefix+"fixture"}}
	tv:=v
	tv.ID=id(6);tv.Origin.Addon=smartID;tv.URL=smart.URL+"/segment.ts"
	ctx,cancel:=context.WithTimeout(t.Context(),10*time.Second)
	defer cancel()
	resp,err:=s.openVersion(ctx,v,http.MethodGet,v.URL,nil,false)
	if err!=nil{t.Fatal(err)}
	defer resp.Body.Close()
	<-started
	location:=s.mediaLocation(v,0)
	if location.Opener==nil||!location.Serial{t.Fatal("native cache did not get serial commercial opener")}
	for _,open:=range []func(context.Context)(*http.Response,error){
		func(ctx context.Context)(*http.Response,error){return s.openVersion(ctx,v,http.MethodGet,normal.URL+"/same",nil,true)},
		func(ctx context.Context)(*http.Response,error){return location.Opener.Open(ctx,http.MethodGet,normal.URL+"/range",http.Header{"Range":{"bytes=0-9"}},true)},
		func(ctx context.Context)(*http.Response,error){return s.openVersion(ctx,tv,http.MethodGet,tv.URL,nil,true)},
	}{
		short,stop:=context.WithTimeout(ctx,80*time.Millisecond)
		got,err:=open(short)
		stop()
		if got!=nil{got.Body.Close();t.Fatal("another body opened while quota occupied")}
		if !errors.Is(err,context.DeadlineExceeded){t.Fatalf("expected cancelled wait, got %v",err)}
	}
	if r,err:=s.openVersion(ctx,tv,http.MethodGet,tv.URL,nil,true);!errors.Is(err,source.ErrConnectionQuota)||!errors.Is(err,ErrSlotsInUse){
		if r!=nil{r.Body.Close()}
		t.Fatalf("bounded quota wait did not return retryable admission pressure: %v",err)
	}
	if calls.Load()!=1||peak.Load()!=1{t.Fatal("quota was exceeded at upstream HTTP servers")}
	// Independent subscriptions are admitted even while this one is full.
	independent:=tv;independent.Origin.Addon=other
	r,err:=s.openVersion(ctx,independent,http.MethodGet,tv.URL,nil,true)
	if err!=nil{t.Fatal(err)}
	_,err=io.ReadAll(r.Body);_ = r.Body.Close()
	if err!=nil{t.Fatal(err)}
	<-started
	// Release by EOF, without relying on caller's deferred Close.
	close(firstRelease)
	if _,err=io.ReadAll(resp.Body);err!=nil{t.Fatal(err)}
	peak.Store(0)
	r,err=s.openVersion(ctx,tv,http.MethodGet,tv.URL,nil,true)
	if err!=nil{t.Fatal("EOF did not release physical place",err)}
	_,err=io.ReadAll(r.Body);_ = r.Body.Close()
	if err!=nil{t.Fatal(err)}
	<-started
	// A canceled response must release admission even if the caller never
	// calls Close. Use a separate blocked handler for this case.
	cancelStarted:=make(chan struct{})
	cancelEnded:=make(chan struct{})
	cancelServer:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		defer close(cancelEnded)
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		close(cancelStarted)
		<-r.Context().Done()
	}))
	defer cancelServer.Close()
	bodyCtx,cancelBody:=context.WithCancel(ctx)
	defer cancelBody()
	cancelled,err:=s.openVersion(bodyCtx,v,http.MethodGet,cancelServer.URL,nil,true)
	if err!=nil{cancelBody();t.Fatal(err)}
	<-cancelStarted
	cancelBody()
	select{case <-cancelEnded:case <-ctx.Done():t.Fatal("cancelled upstream stayed open")}
	r,err=s.openVersion(ctx,tv,http.MethodGet,tv.URL,nil,true)
	if err!=nil{t.Fatal("cancelled body did not release physical place",err)}
	_,err=io.ReadAll(r.Body);_ = r.Body.Close()
	if err!=nil{t.Fatal(err)}
	<-started
	// Repeated Close must not release another active response.
	_ = cancelled.Body.Close()
	_ = cancelled.Body.Close()
	// A failed opening must also release its place.
	if bad,err:=s.openVersion(ctx,v,http.MethodGet,"://invalid",nil,true);err==nil{bad.Body.Close();t.Fatal("invalid HTTP request succeeded")}
	r,err=s.openVersion(ctx,tv,http.MethodGet,tv.URL,nil,true)
	if err!=nil{t.Fatal("failed opening retained quota",err)}
	_,err=io.ReadAll(r.Body);_ = r.Body.Close()
	if err!=nil{t.Fatal(err)}
	<-started
	// Revocation or deletion refuses the physical opener before any request.
	revoked.Store(true)
	if r,err:=location.Opener.Open(ctx,http.MethodGet,normal.URL+"/range",nil,true);err==nil{r.Body.Close();t.Fatal("revoked source reopened")}
	revoked.Store(false)
	deleted:=tv;deleted.Origin.Addon=id(9)
	if r,err:=s.openVersion(ctx,deleted,http.MethodGet,tv.URL,nil,true);err==nil{r.Body.Close();t.Fatal("deleted source reopened")}
	s.physical.mu.Lock()
	left:=len(s.physical.groups)
	s.physical.mu.Unlock()
	if left!=0{t.Fatal("physical admission retained idle groups")}
	t.Log("PHYSICAL_MEDIA_HTTP_QUOTA=PASS")
}

func TestSubscriptionStaleEpoch(t *testing.T) {
	owner:=accounts.ID{1}
	origin:=accounts.ID{2}
	origin[6]=0x80
	origin[8]=0x80
	s:=&Service{}
	s.LiveSources(func(context.Context,accounts.ID)(iptv.Limit,error){
		return iptv.Limit{Connections:1,Subscription:owner,Epoch:2},nil
	},nil)
	old:=int64(1)
	v:=library.Version{Origin:library.Origin{Addon:origin},SubscriptionEpoch:&old}
	if _,release,err:=s.physicalSlot(t.Context(),v);!errors.Is(err,iptv.ErrLoginRefused){
		if release!=nil{release()}
		t.Fatalf("stale version: %v",err)
	}
	v.SubscriptionEpoch=nil
	if _,release,err:=s.physicalSlot(accounts.WithSubscriptionMediaEpoch(t.Context(),owner,1),v);!errors.Is(err,iptv.ErrLoginRefused){
		if release!=nil{release()}
		t.Fatalf("stale request: %v",err)
	}
	_,release,err:=s.physicalSlot(accounts.WithSubscriptionMediaEpoch(t.Context(),owner,2),v)
	if err!=nil{t.Fatal(err)}
	release()
}


// A real HTTP body rejects reads after Close. Simulate its final read
// returning data and a terminal error together, exactly the sequence
// that native relay sniffing (Peek followed by Copy) may encounter.
type physicalTerminalFixture struct {
	data string
	terminal error
	closed bool
	reads int
}

func (f *physicalTerminalFixture) Read(p []byte) (int, error) {
	f.reads++
	if f.closed {
		return 0, errors.New("read on closed response body")
	}
	n := copy(p, f.data)
	f.data = f.data[n:]
	if len(f.data) == 0 {
		return n, f.terminal
	}
	return n, nil
}

func (f *physicalTerminalFixture) Close() error {
	f.closed = true
	return nil
}

func TestVivoAPKPhysicalBodyTerminalReads(t *testing.T) {
	const payload = "complete media segment"
	for _, terminal := range []error{io.EOF, io.ErrUnexpectedEOF} {
		t.Run(terminal.Error(), func(t *testing.T) {
			f := &physicalTerminalFixture{data: payload, terminal: terminal}
			releases := 0
			body := &physicalBody{ReadCloser: f, finish: func(){ releases++ }}
			buffer := bufio.NewReaderSize(body, 64)
			head, err := buffer.Peek(len(payload)+1)
			if string(head) != payload || !errors.Is(err, terminal) {
				t.Fatalf("sniff: %q, %v", head, err)
			}
			if !f.closed || releases != 1 {
				t.Fatal("terminal read did not release physical slot")
			}
			got, err := io.ReadAll(buffer)
			if terminal == io.EOF {
				if err != nil { t.Fatalf("valid segment ended with error: %v", err) }
			} else if !errors.Is(err, terminal) {
				t.Fatalf("truncated stream error was masked: %v", err)
			}
			if string(got) != payload { t.Fatalf("payload changed: %q", got) }
			for i := 0; i < 3; i++ {
				var p [16]byte
				if n, err := body.Read(p[:]); n != 0 || !errors.Is(err, terminal) {
					t.Fatalf("subsequent read: %d %v", n, err)
				}
			}
			if err := body.Close(); err != nil { t.Fatal(err) }
			if f.reads != 1 || releases != 1 {
				t.Fatalf("closed origin read again or slot released twice: reads=%d releases=%d", f.reads, releases)
			}
		})
	}
}

// A counted source must return before even opening a cache for speculative
// reads. The chosen play retains the native Hold/physical admission path.
func TestVivoAPKCountedSourcesDoNotPreload(t *testing.T) {
	s := &Service{}
	sealed := accounts.ID{1}
	sealed[6],sealed[8]=0x80,0x80
	for _,version:=range []library.Version{
		{HoldsConnection:true},
		{Origin:library.Origin{Addon:sealed,Type:"movie",ID:iptv.IDPrefix+"fixture"}},
	} {
		if fetchVideoHashAhead(version) {
			t.Fatal("counted source used for a background video hash")
		}
		n,err:=s.Preload(t.Context(),version,true,source.Preloading{})
		if err!=nil||n!=0{t.Fatalf("counted preload: %d %v",n,err)}
		if err:=s.WarmAhead(t.Context(),version,0,func(int64)bool{t.Fatal("counted warm touched cache");return false});err!=nil{
			t.Fatal(err)
		}
	}
	if fetchVideoHashAhead(library.Version{Torrent: &library.Torrent{}}) {
		t.Fatal("a video hash must not join a torrent")
	}
	if !fetchVideoHashAhead(library.Version{Origin: library.Origin{Addon: accounts.ID{1}}}) {
		t.Fatal("ordinary subtitle addons lost the background read")
	}
}
