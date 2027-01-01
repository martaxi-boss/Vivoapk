package jellyfin

import (
 "net/http"
 "net/http/httptest"
 "testing"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/moodiness/polyfin/internal/playback"
)

func TestSubscriptionRequestRevocation(t *testing.T){
 var m subscriptionMedia
 r,done:=m.begin(httptest.NewRequest(http.MethodGet,"/stream",nil))
 defer done()
 lease:=r.Context().Value(subscriptionLeaseKey{}).(*subscriptionLease)
 device:=accounts.ID{1}
 m.mu.Lock()
 m.requests=map[accounts.ID]map[*subscriptionLease]struct{}{device:{lease:{}}}
 lease.device,lease.bound=device,true
 m.mu.Unlock()
 m.revoke(device)
 if r.Context().Err()==nil{t.Fatal("revocation did not cancel in-flight media request")}
 done()
 if len(m.requests)!=0{t.Fatal("request lease retained")}
}

// Revoking a native media lease also stops writes of already cached
// bytes: the source opener may not be involved in such a response.
func TestVivoAPKRevocationStopsMeteredCachedBytes(t *testing.T) {
 var m subscriptionMedia
 r,done:=m.begin(httptest.NewRequest(http.MethodGet,"/stream",nil))
 defer done()
 lease:=r.Context().Value(subscriptionLeaseKey{}).(*subscriptionLease)
 device:=accounts.ID{2}
 m.mu.Lock()
 m.requests=map[accounts.ID]map[*subscriptionLease]struct{}{device:{lease:{}}}
 lease.device,lease.bound=device,true
 m.mu.Unlock()
 out:=httptest.NewRecorder()
 w:=&meteredWriter{ResponseWriter:out,r:r,started:true}
 if n,err:=w.Write([]byte("before"));n!=6||err!=nil{t.Fatalf("before revoke: %d %v",n,err)}
 m.revoke(device)
 if n,err:=w.Write([]byte("after"));n!=0||err==nil{t.Fatalf("after revoke: %d %v",n,err)}
 if got:=out.Body.String();got!="before"{t.Fatalf("sent after revocation: %q",got)}
}

// A token replacement and a repeated logout may have no title entry.
// Clearing the device must still stop NowPlaying and preserve other devices.
func TestSubscriptionPlaybackCleanup(t *testing.T) {
	tr := newTracking(t)
	h := tr.handler
	device, user, err := tr.store.DeviceByToken(t.Context(), tr.token, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	out := accounts.SignedOutDevice{ID: device.ID, UserID: user.ID}
	other := device.ID
	other[0] ^= 1
	state := playback.PlayState{Item: mustID(t, tr.movie)}
	h.sessions.Start(other, user.ID, state)
	defer h.sessions.Stop(other)
	check := func() {
		t.Helper()
		h.stopSubscriptionPlayback(out)
		h.titles.mu.Lock()
		_, retained := h.titles.plays[device.ID]
		h.titles.mu.Unlock()
		if _, active := h.sessions.Playing(device.ID); active || retained {
			t.Fatal("signed-out device still has playback state")
		}
		if _, active := h.sessions.Playing(other); !active {
			t.Fatal("sign-out stopped another device")
		}
	}
	check()
	h.sessions.Start(device.ID, user.ID, state)
	check()
	tr.report(t, "/Sessions/Playing", map[string]any{"ItemId": tr.movie, "PlaySessionId": "movie"})
	if _, active := h.sessions.Playing(device.ID); !active {
		t.Fatal("fixture did not start a playback")
	}
	check()
	check()
}
