package bridge

import(
 "bytes"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)
func TestPersistentDeviceSessionsAndRevocation(t *testing.T){
 f:=setup(t);dir:=t.TempDir();if e:=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 a:=signIn(t,f,"alice","d1");bob:=signIn(t,f,"bob","d2")
 raw,e:=os.ReadFile(filepath.Join(dir,sessionStoreName));if e!=nil{t.Fatal(e)}
 for _,secret:=range []string{"correct-password",a.AccessToken,bob.AccessToken,"alice","bob"}{if bytes.Contains(raw,[]byte(secret)){t.Fatal("plaintext session record")}}
 restart:=func()*Bridge{
  t.Helper();b,e:=New(f.b.provider,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
  if e=b.ConfigureState(dir);e!=nil{t.Fatal(e)};return b
 }
 b:=restart();calls:=f.calls.Load()
 if call(b,"GET","/Users/Me","","",a.AccessToken).Code!=200||f.calls.Load()!=calls+1{t.Fatal("restored token not revalidated")}
 if call(b,"GET","/Users/Me","",strings.Replace(deviceHeader,"d1","other",1),a.AccessToken).Code!=401{t.Fatal("restored token usable from wrong device")}
 if call(b,"POST","/Sessions/Logout","","",a.AccessToken).Code!=204{t.Fatal("durable logout")}
 b=restart()
 if call(b,"GET","/Users/Me","","",a.AccessToken).Code!=401||call(b,"GET","/Users/Me","","",bob.AccessToken).Code!=200{t.Fatal("logout resurrected or another account lost")}
 f.revoked.Store(true);now:=time.Now().Add(2*time.Minute);b.now=func()time.Time{return now}
 if call(b,"GET","/Users/Me","","",bob.AccessToken).Code!=401{t.Fatal("provider revocation")}
 f.revoked.Store(false);b=restart()
 if call(b,"GET","/Users/Me","","",bob.AccessToken).Code!=401{t.Fatal("revoked session resurrected")}
 wrong,e:=New(f.b.provider,[]byte(strings.Repeat("y",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 if wrong.ConfigureState(dir)==nil{t.Fatal("encrypted state readable with another key")}
 if e=os.WriteFile(filepath.Join(dir,sessionStoreName),[]byte("corrupt"),0600);e!=nil{t.Fatal(e)}
 wrong,e=New(f.b.provider,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 if wrong.ConfigureState(dir)==nil{t.Fatal("corrupt encrypted state accepted")}
}
func TestConfigurableCapacity(t *testing.T){
 f:=setup(t)
 if f.b.ConfigureCapacity(256,512,80)!=nil||f.b.sessionLimit!=256||f.b.state.accountLimit!=512||f.b.media.originLimit!=80||f.b.media.grantLimit!=512||cap(f.b.socketGate)!=256*clientSocketsPerSession{t.Fatal("capacity not applied")}
 if f.b.ConfigureCapacity(4097,512,80)==nil{t.Fatal("unbounded capacity")}
}
