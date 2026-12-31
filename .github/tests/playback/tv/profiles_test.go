package jellyfin

import (
    "bytes"
    "encoding/binary"
    "encoding/json"
    "math"
    "net/http"
    "net/url"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "strconv"
    "testing"
)

// Exercise the negotiated media URL and external subtitle of the captured TV
// profiles. FFmpeg is an independent decoder, not a TV emulator.
func tvSignals(t *testing.T, s testServer, item, source, kind, token string,
    pt, en, ptAudio, enAudio int, portuguese, english string, original []byte, ffmpeg string) {
    t.Helper()
    for _, target := range []struct{profile, client string}{
        {"webos", "Jellyfin WebOS"}, {"tizen", "Jellyfin Tizen"},
    } {
        t.Run(target.profile+"-signal",func(t *testing.T) {
            profile := playbackSetup{testServer:s}.profile(t,target.profile)
            auth := strings.Replace(app("browser",token),"Test App",target.client,1)
            for _, choice:=range []struct{sub, audio int; expected string; hz int}{
                {pt,ptAudio,portuguese,880},{en,enAudio,english,440},{-1,enAudio,"",440},{pt,ptAudio,portuguese,880},
            } {
                query:=map[string]any{"DeviceProfile":profile,"IsPlayback":true,
                    "MediaSourceId":source,"SubtitleStreamIndex":choice.sub,
                    "AudioStreamIndex":choice.audio,"MaxStreamingBitrate":120000000}
                code,data:=s.call(http.MethodPost,"/Items/"+item+"/PlaybackInfo",auth,query)
                var info playbackInfoResponse
                if code!=200 || json.Unmarshal(data,&info)!=nil || len(info.MediaSources)!=1 {t.Fatalf("TV playback HTTP %d",code)}
                m:=info.MediaSources[0]
                gotSound,gotSub:=-99,-99
                if m.DefaultAudioStreamIndex!=nil {gotSound=*m.DefaultAudioStreamIndex}
                if m.DefaultSubtitleStreamIndex!=nil {gotSub=*m.DefaultSubtitleStreamIndex}
                t.Logf("TV_ROUTE %s %s direct=%t protocol=%s audio=%d sub=%d",kind,target.profile,m.SupportsDirectPlay,m.TranscodingSubProtocol,gotSound,gotSub)
                if m.Id!=source || m.DefaultAudioStreamIndex==nil || *m.DefaultAudioStreamIndex!=choice.audio ||
                    m.DefaultSubtitleStreamIndex==nil || *m.DefaultSubtitleStreamIndex!=choice.sub {t.Fatalf("TV selection changed sub=%d audio=%d",choice.sub,choice.audio)}
                if choice.sub>=0 {
                    found:=false
                    for _,track:=range m.MediaStreams {
                        if track.Type!="Subtitle" || track.Index!=choice.sub || track.DeliveryMethod!="External" {continue}
                        status,body:=s.subtitleText(t,track.DeliveryUrl)
                        if status!=200 || !strings.Contains(body,choice.expected) {t.Fatalf("TV cue failed HTTP %d",status)}
                        found=true
                    }
                    if !found {t.Fatal("no external selected cue")}
                }
                root:=t.TempDir()
                file:=filepath.Join(root,"input")
                audioMap:="0:"+strconv.Itoa(choice.audio)
                if m.SupportsDirectPlay {
                    q:=url.Values{"static":{"true"},"mediaSourceId":{m.Id},"playSessionId":{info.PlaySessionId},"deviceId":{"browser-id"}}
                    code,body:=s.call(http.MethodGet,"/Videos/"+item+"/stream?"+q.Encode(),auth,nil)
                    if code!=200 || !bytes.Equal(body,original) {t.Fatalf("TV media response %d bytes=%d expected=%d",code,len(body),len(original))}
                    if err:=os.WriteFile(file,body,0600);err!=nil {t.Fatal(err)}
                } else {
                    // With a secondary audio stream the TV profile can request
                    // a remux. Read the actual playlist and its segments.
                    base,err:=url.Parse(s.url+m.TranscodingUrl)
                    if err!=nil || base.Hostname()!="127.0.0.1" || m.TranscodingSubProtocol!="hls" {t.Fatal("unexpected TV transport")}
                    status,_,master:=fetchText(t,base.String())
                    if status!=200 {t.Fatalf("TV HLS master HTTP %d",status)}
                    t.Setenv("AV_SAMPLE_DIR",root)
                    archiveAppleTest(t,base,master,"window")
                    file=filepath.Join(root,"window","master.m3u8")
                    audioMap="0:a:0"
                }
                report:=map[string]any{"ItemId":item,"MediaSourceId":m.Id,"PlaySessionId":info.PlaySessionId}
                if code,_:=s.call(http.MethodPost,"/Sessions/Playing/Stopped",auth,report);code!=204 {t.Fatalf("TV stop %d",code)}
                pixels:=filepath.Join(root,"gray")
                cmd:=exec.CommandContext(t.Context(),ffmpeg,"-v","error","-nostdin","-protocol_whitelist","file","-i",file,
                    "-map","0:v:0","-vf","scale=64:36,format=gray","-c:v","rawvideo","-threads:v","1","-f","rawvideo",pixels,
                    "-map",audioMap,"-ac","1","-ar","48000","-f","s16le","-")
                pcm,err:=cmd.Output()
                if err!=nil || len(pcm)<5*48000*2 {t.Fatalf("TV audio decode bytes=%d err=%v",len(pcm),err)}
                frame,err:=os.ReadFile(pixels)
                const stride=64*36
                if err!=nil || len(frame)<140*stride || bytes.Equal(frame[:stride],frame[96*stride:97*stride]) {t.Fatal("TV frames missing or still")}
                var energy float64
                crossings:=0
                var last int16
                for i:=0;i+1<len(pcm);i+=2 {
                    sample:=int16(binary.LittleEndian.Uint16(pcm[i:]))
                    energy+=float64(sample)*float64(sample)
                    if sample>0 && last<=0 {crossings++}
                    last=sample
                }
                hz:=float64(crossings)*96000/float64(len(pcm))
                if math.Sqrt(energy*2/float64(len(pcm)))<250 || math.Abs(hz-float64(choice.hz))>18 {t.Fatalf("unexpected PCM %.1f Hz",hz)}
                t.Logf("TV_SIGNAL kind=%s profile=%s sub=%d audio=%d hz=%.1f frames=%d stop=204",kind,target.profile,choice.sub,choice.audio,hz,len(frame)/stride)
            }
        })
    }
}
