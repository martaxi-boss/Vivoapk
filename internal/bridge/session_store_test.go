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
 profile:=`{"PlayableMediaTypes":["Video"],"SupportsPersistentIdentifier":false,"DeviceProfile":{"Name":"Jellyfin for Android","DirectPlayProfiles":[{"Type":"Video","Container":"ts","VideoCodec":"h264","AudioCodec":"aac"}]}}`
 if call(f.b,"POST","/Sessions/Capabilities/Full",profile,"",a.AccessToken).Code!=204{t.Fatal("save profile")}
 b:=restart();calls:=f.calls.Load()
 if call(b,"GET","/Users/Me","","",a.AccessToken).Code!=200||f.calls.Load()!=calls+1{t.Fatal("restored token not revalidated")}
 s:=fixtureSession(t,b,a);s.mu.Lock();ready:=s.profile!=nil&&s.profile.Name=="Jellyfin for Android"&&s.caps!=nil&&!s.caps.persistent&&len(s.caps.mediaTypes)==1;s.mu.Unlock();if !ready{t.Fatal("device profile lost")}
 if w:=call(b,"GET","/Users/Me","",strings.Replace(deviceHeader,"d1","other",1),strings.ToUpper(a.AccessToken));w.Code!=200||!strings.Contains(w.Body.String(),a.User.Id){t.Fatal("restored token lost on client/device header change")}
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

func TestSessionRevocationFailedReplacementCannotResurrect(t *testing.T){
 f:=setup(t);dir:=t.TempDir();if e:=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 a:=signIn(t,f,"alice","d1");_ = signIn(t,f,"bob","d2")
 // Force the replacement writer to reject a snapshot. The filesystem
 // can still atomically retire the old snapshot; simulate restart
 // between retiring it and successfully writing a replacement.
 f.b.sessionLimit=0
 if call(f.b,"POST","/Sessions/Logout","","",a.AccessToken).Code!=503{t.Fatal("failed durable logout reported success")}
 if _,e:=os.Stat(filepath.Join(dir,sessionStoreName));!os.IsNotExist(e){t.Fatal("revoked snapshot still active")}
 if _,e:=os.Stat(filepath.Join(dir,sessionQuarantineName));e!=nil{t.Fatal("old snapshot not quarantined")}
 b,e:=New(f.b.provider,[]byte(strings.Repeat("x",32)),"https://bridge.invalid");if e!=nil{t.Fatal(e)}
 if e=b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 if call(b,"GET","/Users/Me","","",a.AccessToken).Code!=401{t.Fatal("revoked token resurrected")}
 if _,e=os.Stat(filepath.Join(dir,sessionQuarantineName));!os.IsNotExist(e){t.Fatal("retired snapshot not cleaned")}
}
