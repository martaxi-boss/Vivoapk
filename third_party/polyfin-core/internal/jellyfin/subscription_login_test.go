package jellyfin

import (
 "context"
 "net/http"
 "sync/atomic"
 "testing"

 "github.com/moodiness/polyfin/internal/accounts"
 "github.com/jackc/pgx/v5/pgxpool"
)

// Only credential validation is replaced with a verified-subscription
// fixture; the original handler, rate limiter, signIn, native token store,
// authenticated routes and logout remain in use.
func TestSubscriptionLoginUsesNativeDeviceSession(t *testing.T) {
 var user accounts.User
 var seen atomic.Bool
 s:=newProbingServer(t,10,"ffprobe-not-installed",func(o *Options,_ *pgxpool.Pool){
  o.SubscriptionLogin=func(_ context.Context,name,password string,d accounts.DeviceInfo,_ string)(accounts.User,error){
   seen.Store(d.DeviceID!="")
   if name!="fixture"||password!="correct horse"{return accounts.User{},accounts.ErrInvalidCredentials}
   return user,nil
  }
 })
 user=s.user("fixture-native",nil)
 token:=s.signIn("fixture","subscription-tv")
 if token==""||!seen.Load(){t.Fatal("native login did not issue device token")}
 if code,_:=s.call(http.MethodGet,"/Users/Me",app("subscription-tv",token),nil);code!=http.StatusOK{t.Fatalf("native authenticated request: %d",code)}
 if code,_:=s.call(http.MethodPost,"/Sessions/Logout",app("subscription-tv",token),nil);code!=http.StatusNoContent{t.Fatalf("native logout: %d",code)}
 if code,_:=s.call(http.MethodGet,"/Users/Me",app("subscription-tv",token),nil);code!=http.StatusUnauthorized{t.Fatalf("native token not revoked: %d",code)}
}
