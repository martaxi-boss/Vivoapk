package bridge
import(
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestLoginProtectionAddressAndFailureWindow(t *testing.T){
 f:=setup(t);b:=f.b
 r:=httptest.NewRequest("POST","/Users/AuthenticateByName",nil)
 r.RemoteAddr="198.51.100.9:1234";r.Header.Set("X-Real-IP","203.0.113.1")
 if b.loginAddress(r)!="198.51.100.9"{t.Fatal("untrusted header")}
 b.ConfigureLoopbackProxy(true)
 if b.loginAddress(r)!="198.51.100.9"{t.Fatal("non-proxy trusted")}
 r.RemoteAddr="127.0.0.1:1234";if b.loginAddress(r)!="203.0.113.1"{t.Fatal("trusted proxy ignored")}
 r.Header.Add("X-Real-IP","203.0.113.2");if b.loginAddress(r)!="127.0.0.1"{t.Fatal("ambiguous proxy header trusted")}
 r.Header.Set("X-Real-IP","2001:db8:1:2::1");first:=b.loginAddress(r)
 r.Header.Set("X-Real-IP","2001:db8:1:2::f");if b.loginAddress(r)!=first{t.Fatal("IPv6 /64 split")}
 now:=time.Now()
 for i:=0;i<10;i++{if !b.admitLogin("client-a",now){t.Fatal("premature refusal")};b.failedLogin("client-a",now)}
 if b.admitLogin("client-a",now)||!b.admitLogin("client-b",now){t.Fatal("one address exhausted all logins")}
 if b.admitLogin("client-a",now.Add(2*time.Minute)){t.Fatal("failure window reset too early")}
 if !b.admitLogin("client-a",now.Add(16*time.Minute)){t.Fatal("failure window never expired")}
}

func TestLoginProtectionActualRequests(t *testing.T){
 f:=setup(t)
 attempt:=func(addr,password string)int{
  r:=httptest.NewRequest("POST","/Users/AuthenticateByName",strings.NewReader("{\"Username\":\"alice\",\"Pw\":\""+password+"\"}"))
  r.RemoteAddr=addr;r.Header.Set("Authorization",deviceHeader)
  w:=httptest.NewRecorder();f.b.ServeHTTP(w,r);return w.Code
 }
 for i:=0;i<10;i++{if got:=attempt("198.51.100.1:1234","bad");got!=401{t.Fatal("failure",got)}}
 if got:=attempt("198.51.100.1:5678","correct-password");got!=429{t.Fatal("blocked address",got)}
 if got:=attempt("198.51.100.2:1234","correct-password");got!=200{t.Fatal("unrelated address",got)}
}
