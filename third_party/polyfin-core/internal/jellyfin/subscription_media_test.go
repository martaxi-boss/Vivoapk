package jellyfin

import (
 "net/http"
 "net/http/httptest"
 "testing"

 "github.com/moodiness/polyfin/internal/accounts"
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
