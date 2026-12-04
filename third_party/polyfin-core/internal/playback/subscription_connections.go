package playback

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/source"
)

// Physical admission is additional to the original version/feed hold. A
// feed shared by clients opens one upstream body; separate Range requests,
// manifests and segments, even of the same version, each take a place.
// Only active upstream operations are held here, never a catalogue, URL
// or persistent connection record.
type subscriptionConnections struct {
	mu sync.Mutex
	groups map[accounts.ID]*physicalGroup
}

type physicalGroup struct {
	active int
	changed chan struct{}
}

const physicalWait = 2 * time.Second

func commercialSource(v library.Version) bool {
	return addons.SubscriptionSourceID(v.Origin.Addon)
}

func possibleCommercialSource(v library.Version) bool {
	return commercialSource(v) || (v.Origin.Addon != (accounts.ID{}) &&
		(v.HoldsConnection || strings.HasPrefix(v.Origin.ID, iptv.IDPrefix)))
}

// Read the authoritative current entitlement before every actual opening,
// including after a wait. Normal and Smart TV share its most restrictive
// positive limit. Waiting never holds either the database or feed lock.
func (s *Service) physicalSlot(ctx context.Context, v library.Version) (iptv.Limit, func(), error) {
	noRelease := func(){}
	if !possibleCommercialSource(v) {
		return iptv.Limit{}, noRelease, nil
	}
	s.feeds.mu.Lock()
	limits := s.feeds.connections
	s.feeds.mu.Unlock()
	if limits == nil {
		if commercialSource(v) { return iptv.Limit{}, nil, iptv.ErrLoginRefused }
		return iptv.Limit{}, noRelease, nil
	}
	wait, cancel := context.WithTimeout(ctx, physicalWait)
	defer cancel()
	for {
		if err:=wait.Err(); err!=nil {
			if ctx.Err()!=nil { return iptv.Limit{}, nil, ctx.Err() }
			return iptv.Limit{}, nil, fmt.Errorf("%w: %w", ErrSlotsInUse, source.ErrConnectionQuota)
		}
		bound, err:=limits(wait, v.Origin.Addon)
		if err!=nil { return iptv.Limit{}, nil, err }
		if bound.Subscription == (accounts.ID{}) {
			if commercialSource(v) { return iptv.Limit{}, nil, iptv.ErrLoginRefused }
			return bound, noRelease, nil
		}
		if bound.Connections<=0 || (bound.ExpiresAt!=nil && !time.Now().Before(*bound.ExpiresAt)) {
			return iptv.Limit{}, nil, iptv.ErrLoginRefused
		}
		if v.SubscriptionEpoch!=nil && *v.SubscriptionEpoch!=bound.Epoch {
			return iptv.Limit{},nil,iptv.ErrLoginRefused
		}
		if epoch,ok:=accounts.SubscriptionMediaEpoch(ctx,bound.Subscription);ok && epoch!=bound.Epoch {
			return iptv.Limit{},nil,iptv.ErrLoginRefused
		}
		q:= &s.physical
		q.mu.Lock()
		if err:=wait.Err();err!=nil{
			q.mu.Unlock()
			if ctx.Err()!=nil{return iptv.Limit{},nil,ctx.Err()}
			return iptv.Limit{},nil,fmt.Errorf("%w: %w", ErrSlotsInUse, source.ErrConnectionQuota)
		}
		if q.groups==nil{q.groups=make(map[accounts.ID]*physicalGroup)}
		g:=q.groups[bound.Subscription]
		if g==nil {
			g=&physicalGroup{changed:make(chan struct{})}
			q.groups[bound.Subscription]=g
		}
		if g.active<bound.Connections {
			g.active++
			q.mu.Unlock()
			var once sync.Once
			return bound,func(){
				once.Do(func(){
					q.mu.Lock()
					defer q.mu.Unlock()
					g.active--
					close(g.changed)
					g.changed=make(chan struct{})
					if g.active==0{delete(q.groups,bound.Subscription)}
				})
			},nil
		}
		changed:=g.changed
		q.mu.Unlock()
		select{
		case <-changed:
		case <-wait.Done():
		}
	}
}

// A response owns its place until the body ends or is closed. Cancelling
// the request closes the upstream body first, then releases admission.
// No place is released merely because headers arrived or a client stopped
// waiting while the opener was still running.
type physicalBody struct {
	io.ReadCloser
	once sync.Once
	finish func()
	err error

	// EOF (including a final nonempty read) releases the physical slot,
	// but remains EOF to all subsequent readers. Buffered sniffing can
	// consume the first EOF before the native relay copies the bytes.
	// Keep Close independent of readMu so cancellation can still unblock
	// an in-flight underlying Read.
	readMu sync.Mutex
	readErr error
}

func (b *physicalBody) Close() error {
	b.once.Do(func(){
		b.err=b.ReadCloser.Close()
		b.finish()
	})
	return b.err
}

func (b *physicalBody) Read(p []byte) (int, error) {
	b.readMu.Lock()
	defer b.readMu.Unlock()
	if b.readErr != nil {
		return 0, b.readErr
	}
	n, err := b.ReadCloser.Read(p)
	if err != nil {
		b.readErr = err
		_ = b.Close()
	}
	return n, err
}

func (s *Service) openVersion(ctx context.Context,v library.Version, method,target string,header http.Header,confined bool)(*http.Response,error){
	bound,release,err:=s.physicalSlot(ctx,v)
	if err!=nil{return nil,err}
	if bound.Subscription==(accounts.ID{}){
		return s.opener.Open(ctx,method,target,header,confined)
	}
	var mediaCtx context.Context
	var cancel context.CancelFunc
	if bound.ExpiresAt!=nil{mediaCtx,cancel=context.WithDeadline(ctx,*bound.ExpiresAt)}else{mediaCtx,cancel=context.WithCancel(ctx)}
	finish:=func(){release();cancel()}
	if err:=mediaCtx.Err();err!=nil{finish();return nil,err}
	// A commercial origin must remain confined even if a stale native
	// version loses its confinement flag. The native opener follows
	// redirects under the same request and checks the final destination.
	response,err:=s.opener.Open(mediaCtx,method,target,header,true)
	if err!=nil {
		if response!=nil && response.Body!=nil{_ = response.Body.Close()}
		finish()
		// Native errors must not carry the full credential-bearing URL.
		var u *url.Error
		if errors.As(err,&u){err=u.Err}
		return nil,err
	}
	if response==nil||response.Body==nil{finish();return nil,source.ErrUnavailable}
	b:=&physicalBody{ReadCloser:response.Body,finish:finish}
	response.Body=b
	context.AfterFunc(mediaCtx,func(){_ = b.Close()})
	if err:=mediaCtx.Err();err!=nil{_ = b.Close();return nil,err}
	return response,nil
}

type versionMediaOpener struct{
	service *Service
	version library.Version
}

func (o versionMediaOpener) Open(ctx context.Context, method,target string,header http.Header,confined bool)(*http.Response,error){
	return o.service.openVersion(ctx,o.version,method,target,header,confined)
}

// The native file cache, range reader, ffprobe and FFmpeg loopback all
// retain their existing handling of bytes and redirects. A renewed link
// gets this same origin-bound admission, not the default cache opener.
func (s *Service) mediaLocation(v library.Version,analyzed int64) source.Location{
	location:=locationOf(v,analyzed)
	if possibleCommercialSource(v){
		location.Opener=versionMediaOpener{service:s,version:v}
		location.Serial=commercialSource(v)
	}
	return location
}
