package bridge

import(
 "bytes"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestPolyfinNativePlayerProfiles(t *testing.T){
 for _,tc:=range []struct{client,version,profile string;integrated,tokenless,ios bool}{
  {nativeAndroidApp,"2.7.3",nativeAndroidApp,true,false,false},
  {nativeAndroidBefore27,"2.6.4",nativeAndroidBefore27,true,false,false},
  {nativeAndroidBefore27,"2.4.0",nativeAndroidBefore27,true,true,false},
  {nativeAndroidBefore27,"2.3.9",nativeAndroidBefore27,false,false,false},
  {nativeAndroidApp,"2.7.3","",false,false,false},
  {nativeAndroidApp,"2.7.3","Jellyfin for Android External Player",false,false,false},
  {"Jellyfin Web","12.4.0",nativeAndroidApp,false,false,false},
  {"Jellyfin iOS","1.8.0.5","iOS 13+ Native Profile + fMP4",false,false,true},
  {"Jellyfin iPadOS","1.8.0.5","iOS 11+ Native Profile",false,false,true},
  {"Jellyfin iOS","1.8.0.5","Download Profile",false,false,false},
  {"Jellyfin Web","12.4.0","iOS 13+ Native Profile",false,false,false},
 }{
  r:=httptest.NewRequest("POST","/Items/test/PlaybackInfo",nil)
  r.Header.Set("Authorization","MediaBrowser Client=\""+tc.client+"\", Version=\""+tc.version+"\"")
  p:=&deviceProfile{Name:tc.profile}
  got,tokenless:=nativeAndroidPlayer(r,p)
  if got!=tc.integrated||tokenless!=tc.tokenless||nativeIOSPlayer(r,p)!=tc.ios{t.Fatalf("profile mismatch %s %s",tc.client,tc.profile)}
  protocol:="Http";if tc.integrated{protocol="File"}
  if nativeDirectProtocol(r,p,"Movie","mp4",1000,10000000)!=protocol||
   nativeDirectProtocol(r,p,"TvChannel","ts",1000,10000000)!="Http"||
   nativeDirectProtocol(r,p,"Movie","m3u8",1000,10000000)!="Http"||
   nativeDirectProtocol(r,p,"Movie","mp4",0,10000000)!="Http"{t.Fatal("wrong native protocol")}
 }
 p:=&deviceProfile{Name:"iOS 13+ Native Profile + fMP4",TranscodingProfiles:[]transcodeProfile{
  {Type:"Video",Protocol:"hls",Container:"mp4",AudioCodec:"aac",VideoCodec:"h264",MinSegments:"3",BreakOnNonKeyFrames:true},
  {Type:"Video",Protocol:"http",Container:"mp4",AudioCodec:"aac,eac3",VideoCodec:"h264"},
  {Type:"Video",Protocol:"http",Container:"mp4",Context:"Static",AudioCodec:"aac"},
 }}
 copy:=iosNativeHLSProfile(p)
 if p.TranscodingProfiles[1].Protocol!="http"||copy.TranscodingProfiles[1].Protocol!="hls"||copy.TranscodingProfiles[1].Container!="mp4"||copy.TranscodingProfiles[1].AudioCodec!="aac,eac3"||copy.TranscodingProfiles[1].MinSegments!="3"||!copy.TranscodingProfiles[1].BreakOnNonKeyFrames||copy.TranscodingProfiles[2].Protocol!="http"{t.Fatal("iOS profile translation or original mutated")}
}

func TestPhase3RootSessionAndGUIDContracts(t *testing.T){
 f:=setup(t)
 a:=signIn(t,f,"alice","d1");other:=signIn(t,f,"bob","d2")
 dashed:=func(id string)string{return id[:8]+"-"+id[8:12]+"-"+id[12:16]+"-"+id[16:20]+"-"+id[20:]}
 root:=f.b.rootID()
 w:=call(f.b,"GET","/jellyfin/Users/"+dashed(a.User.Id)+"/Items/Root","","",a.AccessToken)
 var dto struct{Id,Type string;ChildCount int}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&dto)!=nil||dto.Id!=root||dto.Type!="UserRootFolder"||dto.ChildCount!=3{t.Fatal("root contract",w.Code,w.Body.String())}
 w=call(f.b,"GET","/Items?ParentId="+dashed(root)+"&Limit=2&StartIndex=1","","",a.AccessToken)
 var page struct{Items []struct{ParentId string};TotalRecordCount,StartIndex int}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&page)!=nil||len(page.Items)!=2||page.TotalRecordCount!=3||page.StartIndex!=1||page.Items[0].ParentId!=root{t.Fatal("root paging")}
 if call(f.b,"GET","/Users/"+dashed(other.User.Id)+"/Items/Root","","",a.AccessToken).Code!=403{t.Fatal("foreign root")}
 if call(f.b,"GET","/Branding/Configuration","","","").Code!=200||call(f.b,"GET","/Branding/Css.css","","","").Code!=200{t.Fatal("branding probes")}
 w=call(f.b,"POST","/Sessions/Capabilities?PlayableMediaTypes=Video&PlayableMediaTypes=Audio&SupportsPersistentIdentifier=false","","",a.AccessToken)
 if w.Code!=204{t.Fatal("query capabilities",w.Code)}
 w=call(f.b,"POST","/Sessions/Capabilities/Full","{\"PlayableMediaTypes\":[\"Video\"],\"SupportedCommands\":[\"Play\"],\"SupportsMediaControl\":true,\"DeviceProfile\":{\"Name\":\"Jellyfin for Android\"}}","",a.AccessToken)
 if w.Code!=204{t.Fatal("full capabilities",w.Code)}
 w=call(f.b,"GET","/Sessions","","",a.AccessToken)
 var sessions []struct{UserId string;PlayableMediaTypes []string;SupportsRemoteControl bool}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&sessions)!=nil||len(sessions)!=1||sessions[0].UserId!=a.User.Id||len(sessions[0].PlayableMediaTypes)!=1||sessions[0].PlayableMediaTypes[0]!="Video"||sessions[0].SupportsRemoteControl{t.Fatal("session isolation/capabilities",w.Code,w.Body.String())}
 if call(f.b,"GET","/Sessions?ControllableByUserId="+dashed(other.User.Id),"","",a.AccessToken).Code!=403{t.Fatal("foreign controller")}
 if call(f.b,"GET","/Sessions","","","").Code!=401{t.Fatal("anonymous sessions")}
 if call(f.b,"POST","/Sessions/Capabilities/Full","{\"PlayableMediaTypes\":[\""+strings.Repeat("x",65)+"\"]}","",a.AccessToken).Code!=400{t.Fatal("oversize capabilities")}
 if clientGUID(dashed(a.User.Id))!=a.User.Id||clientGUID("invalid")!="invalid"{t.Fatal("GUID normalization")}
 header:="MediaBrowser Client=\"Jellyfin Web\", Device=\"Browser\", DeviceId=\""+strings.Repeat("x",300)+"\", Version=\"12.4.0\""
 r:=httptest.NewRequest("GET","/",nil);r.Header.Set("Authorization",header)
 if !readCredentials(r).complete(){t.Fatal("official browser's long device ID refused")}
}
func TestPhase3MasterWithoutSubtitles(t *testing.T){
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){w.WriteHeader(404)})
 a:=signIn(t,f,"alice","d1");other:=signIn(t,f,"bob","d2");s:=fixtureSession(t,f.b,a)
 item:=strings.Repeat("1",32)
 u,e:=f.b.provider.mediaURL(s.account,"TvChannel","1","ts");if e!=nil{t.Fatal(e)}
 g,e:=f.b.media.issue(s,item,"m3u8",u,f.b.now(),playMeta{kind:"TvChannel",remux:&remuxPlan{},master:&hlsVariant{bandwidth:1000000,average:900000,width:320,height:240,fps:25}});if e!=nil{t.Fatal(e)}
 var out bytes.Buffer
 if e=writeVODMaster(&out,g);e!=nil||!strings.Contains(out.String(),"#EXT-X-STREAM-INF:BANDWIDTH=1000000")||strings.Contains(out.String(),"SUBTITLES=")||!strings.Contains(out.String(),vodHLSURL(g,"stream.m3u8")){t.Fatal("single variant master",e,out.String())}
 master:=vodHLSURL(g,"master.m3u8")
 w:=call(f.b,"GET",master,"","","")
 if w.Code!=200||w.Body.String()!=out.String(){t.Fatal("live master",w.Code,w.Body.String())}
 if call(f.b,"GET",master,"","",other.AccessToken).Code!=401{t.Fatal("foreign master")}
 if call(f.b,"GET",vodHLSURL(g,"hls1/subtitles0/main.m3u8"),"","","").Code!=404{t.Fatal("invented subtitles")}
 if call(f.b,"POST","/Sessions/Logout","","",a.AccessToken).Code!=204||call(f.b,"GET",master,"","","").Code!=401{t.Fatal("master revocation")}
}
