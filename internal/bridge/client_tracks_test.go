package bridge

import(
 "encoding/json"
 "net/http"
 "os"
 "strings"
 "testing"

 "github.com/martaxi-boss/Vivoapk/internal/clientprefs"
)
func trackIndex(i int)*int{return &i}
func expectTrack(t *testing.T,got *int,want int){
 t.Helper();if got==nil||*got!=want{t.Fatalf("track=%v want=%d",got,want)}
}
func TestPolyfinTrackModes(t *testing.T){
 c:=clientprefs.DefaultConfiguration()
 c.AudioLanguagePreference=new(string);*c.AudioLanguagePreference="pt-PT"
 c.PlayDefaultAudioTrack=false
 c.SubtitleLanguagePreference="fre"
 streams:=[]clientprefs.MediaStream{
  {Index:1,Type:"Audio",Language:"eng",IsDefault:true},
  {Index:2,Type:"Audio",Language:"por",Title:"Portuguese Brazil"},
  {Index:3,Type:"Audio",Language:"por",Title:"Portuguese Portugal"},
  {Index:4,Type:"Subtitle",Language:"fra",IsForced:true,IsDefault:true,IsTextSubtitleStream:true},
  {Index:5,Type:"Subtitle",Language:"fr",IsTextSubtitleStream:true},
  {Index:6,Type:"Subtitle",Language:"eng",IsTextSubtitleStream:true},
 }
 for _,tc:=range []struct{mode string;want int}{{"Default",4},{"Always",5},{"OnlyForced",4},{"Smart",4},{"None",-1}}{
  c.SubtitleMode=tc.mode
  prefs:=clientprefs.NewTrackPreferences(c,clientprefs.TrackChoice{})
  audio:=prefs.Audio(streams);expectTrack(t,audio,3)
  expectTrack(t,prefs.Subtitle(streams,audio),tc.want)
 }
 c.PlayDefaultAudioTrack=true
 c.SubtitleMode="Smart"
 prefs:=clientprefs.NewTrackPreferences(c,clientprefs.TrackChoice{})
 expectTrack(t,prefs.Audio(streams),1)
 // Choice is stored by language, not by a numbered stream.
 c.RememberAudioSelections,c.RememberSubtitleSelections=true,true
 c.SubtitleMode="Always"
 prefs=clientprefs.NewTrackPreferences(c,clientprefs.TrackChoice{})
 choice:=prefs.Chosen(streams,trackIndex(3),trackIndex(-1))
 if choice.AudioLanguage!="por"||!choice.Subtitle.Off{t.Fatal("remembered choice",choice)}
 changed:=append([]clientprefs.MediaStream(nil),streams...)
 for i:=range changed{changed[i].Index+=10}
 prefs=clientprefs.NewTrackPreferences(c,choice)
 expectTrack(t,prefs.Audio(changed),13)
 expectTrack(t,prefs.Subtitle(changed,trackIndex(13)),-1)
}
func TestTrackChoicePrivateStateAndGrant(t *testing.T){
 f:=setup(t)
 dir:=t.TempDir();if e:=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 if e:=f.b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 a:=signIn(t,f,"alice","d1");other:=signIn(t,f,"bob","d2")
 s:=fixtureSession(t,f.b,a)
 title:=strings.Repeat("a",32);item:=strings.Repeat("b",32)
 streams:=[]clientprefs.MediaStream{
  {Index:1,Type:"Audio",Language:"eng",IsDefault:true},
  {Index:2,Type:"Audio",Language:"por"},
  {Index:3,Type:"Subtitle",Language:"eng",IsDefault:true,IsTextSubtitleStream:true},
 }
 u,e:=f.b.provider.mediaURL(s.account,"Episode","1","mp4");if e!=nil{t.Fatal(e)}
 g,e:=f.b.media.issue(s,item,"mp4",u,f.b.now(),playMeta{kind:"Episode",tracks:makeTrackReport(title,streams)})
 if e!=nil{t.Fatal(e)}
 payload,_:=json.Marshal(map[string]any{"PlaySessionId":g.id,"ItemId":item,"MediaSourceId":item,"AudioStreamIndex":2,"SubtitleStreamIndex":-1})
 report:=func(token string)int{return call(f.b,"POST","/Sessions/Playing/Progress",string(payload),"",token).Code}
 if report(a.AccessToken)!=204{t.Fatal("inactive report")}
 expectTrack(t,f.b.state.trackPreferences(s.scope,title).Audio(streams),1)
 if e=f.b.media.admit(g,1,f.b.now());e!=nil{t.Fatal(e)}
 if report(other.AccessToken)!=404{t.Fatal("foreign report")}
 if report(a.AccessToken)!=204{t.Fatal("active report")}
 prefs:=f.b.state.trackPreferences(s.scope,title)
 expectTrack(t,prefs.Audio(streams),2)
 expectTrack(t,prefs.Subtitle(streams,trackIndex(2)),-1)
 if !f.b.state.entries[s.scope].Tracks[title].Subtitle.Off{t.Fatal("choice not kept")}
 entries,e:=readMarkFiles(dir);if e!=nil||len(entries)!=1{t.Fatal("track storage not unified",e)}
 f.b,e=New(f.b.provider,[]byte(strings.Repeat("x",32)),"https://bridge.invalid")
 if e!=nil{t.Fatal(e)}
 if e=f.b.ConfigureState(dir);e!=nil{t.Fatal(e)}
 a=signIn(t,f,"alice","d3");other=signIn(t,f,"bob","d4")
 s=fixtureSession(t,f.b,a)
 for i:=range streams{streams[i].Index+=20}
 prefs=f.b.state.trackPreferences(s.scope,title)
 expectTrack(t,prefs.Audio(streams),22)
 expectTrack(t,prefs.Subtitle(streams,trackIndex(22)),-1)
 expectTrack(t,f.b.state.trackPreferences(fixtureSession(t,f.b,other).scope,title).Audio(streams),21)
 // Original language table powers the actual Jellyfin language choices.
 w:=call(f.b,"GET","/Localization/Cultures","","",a.AccessToken)
 if w.Code!=200||!strings.Contains(w.Body.String(),"Portuguese")||!strings.Contains(w.Body.String(),"\"ThreeLetterISOLanguageNames\":[\"fre\",\"fra\"]"){t.Fatal("culture contract",w.Code)}
 if call(f.b,"GET","/Localization/Cultures","","","").Code!=401{t.Fatal("anonymous cultures")}
}
func TestPlaybackInfoUsesAudioPreference(t *testing.T){
 f:=setup(t);a:=signIn(t,f,"alice","d1");s:=fixtureSession(t,f.b,a)
 var channels struct{Items []struct{Id string}}
 w:=call(f.b,"GET","/LiveTv/Channels","","",a.AccessToken)
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&channels)!=nil||len(channels.Items)!=1{t.Fatal("channel")}
 id:=channels.Items[0].Id
 // Inject verified analysis fixture to test negotiation, not decoding.
 f.b.media.probePath="fixture-analysis"
 var info analysis
 info.Format.Name="mpegts";info.Format.BitRate="1000000"
 info.Streams=[]probeStream{
  {Index:0,Type:"video",Codec:"h264",Width:320,Height:180},
  {Index:1,Type:"audio",Codec:"aac",Channels:2},
  {Index:2,Type:"audio",Codec:"aac",Channels:2},
 }
 info.Streams[1].Tags.Language="eng";info.Streams[1].Disposition.Default=1
 info.Streams[2].Tags.Language="por"
 f.b.media.analysis[analysisKey{s.scope,id,"ts"}]=cachedAnalysis{v:&info,until:f.b.now().Add(cacheTTL)}
 c:=clientprefs.DefaultConfiguration();c.PlayDefaultAudioTrack=false;c.AudioLanguagePreference=new(string);*c.AudioLanguagePreference="pt"
 if e:=f.b.state.setConfiguration(s.scope,c);e!=nil{t.Fatal(e)}
 req:=playbackRequest{DeviceProfile:&deviceProfile{DirectPlayProfiles:[]directProfile{{Type:"Video",Container:"ts",VideoCodec:"h264",AudioCodec:"aac"}}}}
 check:=func(want int){
  t.Helper();body,_:=json.Marshal(req)
  w:=call(f.b,http.MethodPost,"/Items/"+id+"/PlaybackInfo",string(body),"",a.AccessToken)
  var reply struct{MediaSources []struct{DefaultAudioStreamIndex int;SupportsDirectPlay bool}}
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&reply)!=nil||len(reply.MediaSources)!=1||!reply.MediaSources[0].SupportsDirectPlay||reply.MediaSources[0].DefaultAudioStreamIndex!=want{t.Fatal("audio negotiation",w.Code,w.Body.String())}
 }
 check(2)
 req.AudioStreamIndex=trackIndex(1);check(1)
}

func TestPreferredBurnCandidateIsOnlyAVerificationRequest(t *testing.T){
 var a analysis;a.fileSize=1000
 a.Streams=[]probeStream{{Index:1,Type:"audio",Codec:"aac"},{Index:2,Type:"subtitle",Codec:"hdmv_pgs_subtitle"},{Index:3,Type:"subtitle",Codec:"unknown"}}
 a.Streams[1].Tags.Language="por";a.Streams[1].Disposition.Forced=1
 a.Streams[2].Tags.Language="por";a.Streams[2].Disposition.Default=1
 c:=clientprefs.DefaultConfiguration();c.SubtitleMode="OnlyForced";c.SubtitleLanguagePreference="pt"
 prefs:=clientprefs.NewTrackPreferences(c,clientprefs.TrackChoice{})
 caps:=videoConversionCaps{h264:true,pgsTrackBurn:true}
 if got:=preferredBurnCandidate(prefs,&a,"mkv",&deviceProfile{},trackIndex(1),caps);got==nil||*got!=2{t.Fatal("forced image candidate")}
 if got:=preferredBurnCandidate(prefs,&a,"mkv",&deviceProfile{},trackIndex(1),videoConversionCaps{});got!=nil{t.Fatal("unavailable encoder advertised")}
 if got:=preferredBurnCandidate(prefs,&a,"m3u8",&deviceProfile{},trackIndex(1),caps);got!=nil{t.Fatal("unverified HLS picture candidate")}
 c.SubtitleMode="None";prefs=clientprefs.NewTrackPreferences(c,clientprefs.TrackChoice{})
 if got:=preferredBurnCandidate(prefs,&a,"mkv",&deviceProfile{},trackIndex(1),caps);got!=nil{t.Fatal("subtitle disabled")}
}
