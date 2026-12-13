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
