package bridge

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestPlaybackOptionBinding(t *testing.T){
 r:=httptest.NewRequest("POST","/Items/test/PlaybackInfo?EnableDirectStream=false&AllowAudioStreamCopy=false&AudioStreamIndex=3&SubtitleStreamIndex=4&MaxStreamingBitrate=5000000&IsPlayback=true&MediaSourceId=old",strings.NewReader("{\"audioStreamIndex\":\"2\",\"SubtitleStreamIndex\":-1,\"IsPlayback\":false,\"StartTimeTicks\":\"123456789012\",\"MediaSourceId\":\"new\",\"MaxStreamingBitrate\":\"7000000\",\"DeviceProfile\":{\"DirectPlayProfiles\":[{\"Type\":\"Video\",\"Container\":\"mp4\"}]}}"))
 v,e:=bindPlaybackRequest(httptest.NewRecorder(),r)
 if e!=nil||enabled(v.EnableDirectStream)||enabled(v.AllowAudioStreamCopy)||v.AudioStreamIndex==nil||*v.AudioStreamIndex!=2||v.SubtitleStreamIndex==nil||*v.SubtitleStreamIndex!=-1||v.StartTimeTicks==nil||*v.StartTimeTicks!=123456789012||v.MediaSourceId!="new"||v.IsPlayback||v.MaxStreamingBitrate!="7000000"||v.DeviceProfile==nil{t.Fatalf("binding failed: %v",e)}
 for _,tc:=range []struct{path,body string}{
  {"/PlaybackInfo?EnableDirectPlay=maybe","{}"},
  {"/PlaybackInfo?AudioStreamIndex=1&audiostreamindex=2","{}"},
  {"/PlaybackInfo","{\"AudioStreamIndex\":\"abc\"}"},
  {"/PlaybackInfo","{\"MaxStreamingBitrate\":2147483648}"},
  {"/PlaybackInfo","{\"SubtitleStreamIndex\":-2}"},
  {"/PlaybackInfo","{\"EnableDirectPlay\":\"false\"}"},
  {"/PlaybackInfo","null"},
  {"/PlaybackInfo","{\"AudioStreamIndex\":1,\"audioStreamIndex\":2}"},
 }{
  r:=httptest.NewRequest("POST",tc.path,strings.NewReader(tc.body))
  if _,e:=bindPlaybackRequest(httptest.NewRecorder(),r);e==nil{t.Fatalf("invalid request accepted: %s %s",tc.path,tc.body)}
 }
 r=httptest.NewRequest("GET","/PlaybackInfo?AudioStreamIndex=0&AllowVideoStreamCopy=false",nil)
 v,e=bindPlaybackRequest(httptest.NewRecorder(),r)
 if e!=nil||v.AudioStreamIndex==nil||*v.AudioStreamIndex!=0||enabled(v.AllowVideoStreamCopy){t.Fatal("query-only playback options")}
 r=httptest.NewRequest("POST","/PlaybackInfo?SubtitleStreamIndex=-1",strings.NewReader("{\"SubtitleStreamIndex\":null}"))
 v,e=bindPlaybackRequest(httptest.NewRecorder(),r)
 if e!=nil||v.SubtitleStreamIndex==nil||*v.SubtitleStreamIndex!=-1{t.Fatal("null body overwrote query")}
}
func TestClientIdentityPolicyAndBitrate(t *testing.T){
 f:=setup(t)
 a:=signIn(t,f,"alice","d1");other:=signIn(t,f,"bob","d2")
 w:=call(f.b,"GET","/System/Info/Public","","","")
 var info map[string]any
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&info)!=nil||info["ProductName"]!="Jellyfin Server"||info["ServerName"]!="VivoAPK"{t.Fatal("wrong protocol identity")}
 w=call(f.b,"POST","/System/Ping","","","")
 if w.Code!=200||w.Body.String()!="\"Jellyfin Server\"\n"{t.Fatal("ping")}
 w=call(f.b,"GET","/Users/Me","","",a.AccessToken)
 // The rest of the user includes other types. Inspect just the policy flags.
 var doc struct{Policy map[string]any}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&doc)!=nil||doc.Policy["EnableMediaPlayback"]!=false||doc.Policy["EnableVideoPlaybackTranscoding"]!=false||doc.Policy["EnablePlaybackRemuxing"]!=false{t.Fatal("unconfigured tools advertised")}
 f.b.media.probePath="/fixture/ffprobe";f.b.media.remuxPath="/fixture/ffmpeg"
 w=call(f.b,"GET","/Users/Me","","",a.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&doc)!=nil||doc.Policy["EnableMediaPlayback"]!=true||doc.Policy["EnableAudioPlaybackTranscoding"]!=true||doc.Policy["EnablePlaybackRemuxing"]!=true||doc.Policy["EnableVideoPlaybackTranscoding"]!=false{t.Fatal("wrong configured policy")}
 f.b.media.videoCaps.h264=true
 w=call(f.b,"GET","/Users/Me","","",a.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&doc)!=nil||doc.Policy["EnableVideoPlaybackTranscoding"]!=true{t.Fatal("verified video conversion not advertised")}
 if w=call(f.b,"POST","/Items/"+strings.Repeat("1",32)+"/PlaybackInfo","{\"UserId\":\""+other.User.Id+"\"}","",a.AccessToken);w.Code!=403{t.Fatalf("foreign body UserId: %d",w.Code)}
 if w=call(f.b,"GET","/System/Endpoint","","",a.AccessToken);w.Code!=200||!strings.Contains(w.Body.String(),"\"IsInNetwork\":false"){t.Fatal("public proxy claimed local")}
 if call(f.b,"GET","/Playback/BitrateTest?Size=500000","","","").Code!=401{t.Fatal("anonymous bitrate test")}
 w=call(f.b,"GET","/Playback/BitrateTest?Size=500000","","",a.AccessToken)
 if w.Code!=200||w.Body.Len()!=524288||w.Header().Get("Content-Length")!="524288"{t.Fatal("wrong bitrate test size")}
 if w=call(f.b,"HEAD","/Playback/BitrateTest?Size=1000000","","",a.AccessToken);w.Code!=200||w.Body.Len()!=0||w.Header().Get("Content-Length")!="1048576"{t.Fatal("bitrate HEAD")}
 for _,q:=range []string{"0","100000001","invalid"}{if call(f.b,"GET","/Playback/BitrateTest?Size="+q,"","",a.AccessToken).Code!=400{t.Fatal("invalid bitrate size")}}
}
func TestClientPlaybackPingAndEncoderStopIsolation(t *testing.T){
 f:=mediaFixture(t,func(w http.ResponseWriter,r *http.Request){w.WriteHeader(404)})
 a:=signIn(t,f,"alice","d1");other:=signIn(t,f,"bob","d2");s:=fixtureSession(t,f.b,a)
 item:=strings.Repeat("1",32)
 u,e:=f.b.provider.mediaURL(s.account,"TvChannel","1","ts");if e!=nil{t.Fatal(e)}
 g,e:=f.b.media.issue(s,item,"m3u8",u,f.b.now(),playMeta{kind:"TvChannel",remux:&remuxPlan{}});if e!=nil{t.Fatal(e)}
 ping:="/Sessions/Playing/Ping?PlaySessionId="+g.id
 stop:="/Videos/ActiveEncodings?PlaySessionId="+g.id
 if call(f.b,"POST",ping,"","",other.AccessToken).Code!=404||call(f.b,"DELETE",stop,"","",other.AccessToken).Code!=404{t.Fatal("foreign playback control")}
 if call(f.b,"POST",ping,"","",a.AccessToken).Code!=204||g.ctx.Err()!=nil{t.Fatal("valid keepalive")}
 if call(f.b,"DELETE",stop,"","",a.AccessToken).Code!=204||g.ctx.Err()==nil{t.Fatal("encoder not released")}
 if call(f.b,"GET","/Videos/"+item+"/stream.m3u8?PlaySessionId="+g.id,"","","").Code!=401{t.Fatal("stopped media still served")}
 g,e=f.b.media.issue(s,item,"ts",u,f.b.now(),playMeta{kind:"TvChannel"});if e!=nil{t.Fatal(e)}
 if call(f.b,"DELETE","/Videos/ActiveEncodings?PlaySessionId="+g.id,"","",a.AccessToken).Code!=204||g.ctx.Err()!=nil{t.Fatal("encoder stop canceled direct source")}
}
