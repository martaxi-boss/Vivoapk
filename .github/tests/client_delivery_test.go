package jellyfin

import (
 "encoding/json"
 "fmt"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "testing"
)

// Run after the multi-track test has checked content, order, bytes and decoding.
// Use the captured profiles and the documented client simulations, unchanged.
func clientDelivery(t *testing.T, s testServer, item, source, kind, token string, pt int, caption string) {
 for _,c:=range []struct{profile, client string}{
  {"jellyfin-expo-native","Jellyfin iOS"},
  {"jellyfin-expo-native-fmp4","Jellyfin iPadOS"},
  {"swiftfin-native","Swiftfin"},
  {"swiftfin","Swiftfin"},
  {"android-tv-exoplayer","Android TV"},
  {"androidtv","Jellyfin Android TV"},
  {"jellyfin-web-12.4-chrome","Jellyfin Web"},
  {"desktop","Jellyfin Desktop"},
  {"webos","Jellyfin WebOS"},
  {"tizen","Jellyfin Tizen"},
  {"safari","Jellyfin Web"},
 }{
  t.Run(c.profile,func(t *testing.T) {
   p:=playbackSetup{testServer:s}
   auth:=strings.Replace(app("browser",token),"Test App",c.client,1)
   for _,index:=range []int{-1,pt} {
    query:=map[string]any{"DeviceProfile":p.profile(t,c.profile), "IsPlayback":true,"MediaSourceId":source,"SubtitleStreamIndex":index,"MaxStreamingBitrate":120000000}
    status,body:=s.call(http.MethodPost,"/Items/"+item+"/PlaybackInfo",auth,query)
    var result playbackInfoResponse
    if status!=200 || json.Unmarshal(body,&result)!=nil || len(result.MediaSources)!=1 {t.Errorf("PlaybackInfo HTTP %d sources=%d",status,len(result.MediaSources));continue}
    m:=result.MediaSources[0]
    direct:=m.SupportsDirectPlay
    hls:=strings.Contains(m.TranscodingUrl,"master.m3u8")
    n,available,selected:=0,0,-2
    if m.DefaultSubtitleStreamIndex!=nil {selected=*m.DefaultSubtitleStreamIndex}
    delivery:="absent"
    text:=false
    for _,track:=range m.MediaStreams {
     if track.Type!="Subtitle" {continue}
     n++
     if track.DeliveryMethod!="" {available++}
     if track.Index!=pt {continue}
     delivery=track.DeliveryMethod
     if index<0 && delivery!="Hls" { continue }
     switch delivery {
     case "External":
      code,b:=s.subtitleText(t,track.DeliveryUrl)
      text=code==200 && strings.Contains(b,caption)
     case "Embed":
      // The parent test already demuxed this exact track from the original.
      text=direct && !track.IsExternal
     case "Hls":
      if !hls {continue}
      base,err:=url.Parse(s.url+m.TranscodingUrl)
      if err!=nil {t.Error("bad HLS URL");continue}
      code,_,master:=fetchText(t,base.String())
      if code!=200 || strings.Count(master,"TYPE=SUBTITLES")!=12 {t.Error("missing selectable HLS tracks");continue}
      if index<0 && strings.HasPrefix(c.profile,"jellyfin-expo-native") && os.Getenv("AV_SAMPLE_DIR")!="" {
       archiveAppleTest(t,base,master,kind+"-"+c.profile)
      }
      for _,line:=range strings.Split(master,"\n"){
       if strings.Contains(line,"TYPE=SUBTITLES") && strings.Contains(line,"DEFAULT=YES") && index<0 {t.Error("forced a default track while off")}
      }
      for _,line:=range strings.Split(master,"\n") {
       if !strings.Contains(line,fmt.Sprintf("subtitles%d/main.m3u8",pt)){continue}
       _,part,_:=strings.Cut(line,"URI=\"")
       path,_,_:=strings.Cut(part,"\"")
       playlist,err:=base.Parse(path)
       if err!=nil||playlist.Host!=base.Host {continue}
       code,_,pl:=fetchText(t,playlist.String())
       if code!=200 {continue}
       for _,v:=range strings.Split(pl,"\n") {
        if strings.HasPrefix(v,"#")||!strings.Contains(v,".vtt"){continue}
        segment,err:=playlist.Parse(v)
        if err!=nil || segment.Host!=base.Host {continue}
        code,_,b:=fetchText(t,segment.String())
        if code==200 && strings.Contains(b,"WEBVTT") && strings.Contains(b,caption){text=true;break}
       }
      }
     }
    }
    t.Logf("CLIENT_MATRIX kind=%s profile=%s request=%d selected=%d tracks=%d delivery=%d pt=%s direct=%t hls=%t cue=%t",kind,c.profile,index,selected,n,available,delivery,direct,hls,text)
    if index<0 && (c.client=="Jellyfin iOS" || c.client=="Jellyfin iPadOS" || delivery=="Hls") && (delivery!="Hls" || !text) {
     t.Error("Apple HLS must keep the menu and actual cues available when initially disabled")
    }
    if n!=12 || selected!=index || delivery=="" || delivery=="Drop" || index>=0 && !text {t.Error("selected track not verifiable")}
    report:=map[string]any{"ItemId":item,"MediaSourceId":m.Id,"PlaySessionId":result.PlaySessionId}
    if stop,_:=s.call(http.MethodPost,"/Sessions/Playing/Stopped",auth,report);stop!=204 {t.Errorf("stop %d",stop)}
   }
  })
 }
}

// Keep the actual local synthetic HLS, including the original timestamps,
// names, languages and selection flags. Discard every query, token and host.
// This helper runs only in the isolated integration test.
func archiveAppleTest(t *testing.T, master *url.URL, playlist, name string) {
 t.Helper()
 root:=filepath.Join(os.Getenv("AV_SAMPLE_DIR"),name)
 if master.Scheme!="http" || master.Hostname()!="127.0.0.1" {t.Fatal("expected local synthetic source")}
 uri:=regexp.MustCompile("URI=\"([^\"]+)\"")
 safe:=regexp.MustCompile("^[A-Za-z0-9_/-]+[.][a-z0-9]+$")
 seen:=map[string]bool{}
 var write func(*url.URL,string,string)
 write=func(base *url.URL,path,content string) {
  if len(seen)>240 || !safe.MatchString(path) || strings.HasPrefix(path,"/") {t.Fatal("unexpected HLS path")}
  if seen[path] {return}
  seen[path]=true
  if strings.HasSuffix(path,".m3u8") {
   if !strings.HasPrefix(content,"#EXTM3U") {t.Fatal("invalid playlist")}
   lines:=strings.Split(content,"\n")
   for i,line:=range lines {
    ref:=line
    if line=="" {continue}
    if strings.HasPrefix(line,"#") {
     match:=uri.FindStringSubmatch(line)
     if match==nil {continue}
     ref=match[1]
    }
    target,err:=base.Parse(ref)
    relative,_,_:=strings.Cut(ref,"?")
    if err!=nil || target.Host!=master.Host || target.Scheme!="http" || !safe.MatchString(relative) || strings.HasPrefix(relative,"/") {t.Fatal("expected relative synthetic URI")}
    lines[i]=strings.Replace(line,ref,relative,1)
    code,_,data:=fetchText(t,target.String())
    if code!=200 || len(data)==0 {t.Fatalf("HLS fixture %s returned HTTP %d (%d bytes)",relative,code,len(data))}
    write(target,filepath.Join(filepath.Dir(path),relative),data)
   }
   content=strings.Join(lines,"\n")
   if strings.ContainsAny(content,"?&") || strings.Contains(content,"://") {t.Fatal("unexpected URL component")}
  }
  file:=filepath.Join(root,path)
  if err:=os.MkdirAll(filepath.Dir(file),0700);err!=nil {t.Fatal(err)}
  if err:=os.WriteFile(file,[]byte(content),0600);err!=nil {t.Fatal(err)}
 }
 write(master,"master.m3u8",playlist)
 t.Logf("AVPLAYER_SYNTHETIC sample=%s files=%d",name,len(seen))
}
