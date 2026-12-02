// Shared HLS negotiation and bounded live HLS output. Polyfin v0.100.1
// playback/remux.go, profile.go and hls/live.go: use only after Direct Play
// fails. FFmpeg reads authorized MPEG-TS on stdin or a plain TS HLS
// source through the restricted private input. Output uses the same
// private loopback HLS sink. No media files on disk.
package bridge

import(
 "context"
 "encoding/binary"
 "fmt"
 "io"
 "math"
 "net"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
 "sync"
 "time"
)

const remuxSegmentMax int64=12<<20
const remuxBudget int64=32<<20
const remuxRing=8
const remuxIdle=30*time.Second
const liveEncodeSegment=3 // Polyfin hls/live.go liveSegment
const livePlaylistWindow=4 // existing RAM window; no disk buffer
const liveStall=20*time.Second // Polyfin hls/live.go
type transcodeProfile struct{
 Container,Type,VideoCodec,AudioCodec,Protocol,Context string
 MaxAudioChannels,MinSegments wireText
 BreakOnNonKeyFrames bool
 Conditions []condition
}
type remuxPlan struct{video,audio,minSegments int;convertAudio bool;channels int;audioCodec string;audioBitrate int64;encode *videoEncoding;container,videoCodec string;burn *int}
func(p remuxPlan) outputContainer()string{if p.container=="mp4"{return "mp4"};return "ts"}
type liveRemux struct{
 mu sync.Mutex
 segments map[string][]byte
 // Initialization belongs to a run. Keep it while retained media
 // references it, in the same budget as segments.
 fmp4 bool
 runInit string
 inits map[string][]byte
 segmentInits map[string]string
 order []string
 bytes int64
 published,pending,offered *remuxPlaylist
 // One viewer per grant. Retain the latest offered, unread window
 // while the player fetches it, within the existing ring and byte cap.
 unread map[string]time.Time
 changed chan struct{}
 running,finished,closed bool
 generation uint64
 restartBoundary bool
 discontinuities int
 last,lastOutput time.Time
}
func newLiveRemux()*liveRemux{return &liveRemux{segments:map[string][]byte{},inits:map[string][]byte{},segmentInits:map[string]string{},changed:make(chan struct{}),last:time.Now(),lastOutput:time.Now()}}
func(l *liveRemux) notify(){close(l.changed);l.changed=make(chan struct{})}
func(b *Bridge) ConfigureRemux(path string)error{
 if path==""{return nil}
 if !filepath.IsAbs(path)||b.media.probePath==""{return ErrOrigin}
 real,e:=filepath.EvalSymlinks(path);if e!=nil{return ErrOrigin}
 st,e:=os.Stat(real);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0111==0{return ErrOrigin}
 b.media.videoCaps=probeVideoConversionCaps(real)
 b.media.remuxPath=real
 return nil
}
func copyVideoPlan(p *deviceProfile,a *analysis,req playbackRequest,cap int64)(remuxPlan,bool){
 return hlsTrackPlan(p,a,req,cap,false,videoConversionCaps{},"ts")
}
func convertVideoPlan(p *deviceProfile,a *analysis,req playbackRequest,cap int64,caps videoConversionCaps)(remuxPlan,bool){
 return hlsTrackPlan(p,a,req,cap,true,caps,"ts")
}
// Polyfin v0.100.1 playback/convert.go: ConvertAudio, audioBitrateFor
// and audioShare. Retain up to 5.1 for AAC when the device takes it.
// This connector currently supports AAC conversion, not the original's
// entire set of encoders/downmix filters.
func audioShare(limit int64)int64{
 for _,share:=range []struct{limit,most int64}{
  {640_000,128_000},{2_000_000,384_000},{3_000_000,448_000},{4_000_000,640_000},{5_000_000,768_000},
  {10_000_000,1_536_000},{15_000_000,2_304_000},{20_000_000,3_584_000},
 }{if limit<=share.limit{return share.most}}
 return 7_168_000
}
func audioBitrateFor(channels int,limit int64)int64{
 bitrate:=int64(384_000)
 switch{
 case channels<2:bitrate=128_000
 case channels>=6:bitrate=640_000
 }
 if limit>0{bitrate=min(bitrate,audioShare(limit))}
 return bitrate
}
// Polyfin v0.100.1 playback/audio.go: hlsAudioCodecs["ts"] and
// StreamCarries. HLS MPEG-TS can carry all four of these codecs.
// A device must also accept the codec and its actual profile conditions.
func hlsTSAudioCarries(codec string)bool{
 switch strings.ToLower(codec){
 case "aac","ac3","eac3","mp3":return true
 }
 return false
}
// Polyfin playback/decide.go appCaps: an HLS codec profile can name
// HLS as container and its segment format as SubContainer.
func hlsOutputProfile(p *deviceProfile,output string)*deviceProfile{
 profile:=*p
 profile.CodecProfiles=nil
 for _,c:=range p.CodecProfiles{
  if strings.EqualFold(c.Container,"hls"){
   if c.SubContainer!=""&&!containerAllows(c.SubContainer,output){continue}
   c.Container=output;c.SubContainer=""
  }
  profile.CodecProfiles=append(profile.CodecProfiles,c)
 }
 profile.ContainerProfiles=nil
 for _,c:=range p.ContainerProfiles{
  if strings.EqualFold(c.Container,"hls"){c.Container=output}
  profile.ContainerProfiles=append(profile.ContainerProfiles,c)
 }
 return &profile
}
// Keep the same track selection, audio conversion and profile checks for
// copied and converted video, for both finite VOD and Live TV.
func hlsTrackPlan(p *deviceProfile,a *analysis,req playbackRequest,cap int64,encode bool,caps videoConversionCaps,output string)(remuxPlan,bool){
 return hlsTrackPlanMode(p,a,req,cap,encode,caps,output,false)
}
func hlsTrackPlanMode(p *deviceProfile,a *analysis,req playbackRequest,cap int64,encode bool,caps videoConversionCaps,output string,copyAudioOnly bool)(remuxPlan,bool){
 if output!="ts"&&(output!="mp4"||!caps.fmp4){return remuxPlan{},false}
 if !profileBounded(p)||!encode&&req.AllowVideoStreamCopy!=nil&&!*req.AllowVideoStreamCopy||req.SubtitleStreamIndex!=nil&&*req.SubtitleStreamIndex>=0{return remuxPlan{},false}
 var video,audio probeStream;haveV,haveA:=false,false
 for _,s:=range a.Streams{
  if s.Type=="video"&&s.Disposition.Attached==0&&!haveV{video=s;haveV=true}
  if s.Type=="audio"{
   if req.AudioStreamIndex!=nil&&*req.AudioStreamIndex>=0{if s.Index==*req.AudioStreamIndex{audio=s;haveA=true}}else if !haveA||s.Disposition.Default==1{audio=s;haveA=true}
  }
 }
 if !haveV||!haveA||!encode&&video.Codec!="h264"&&(output!="mp4"||video.Codec!="hevc")||video.Width<=0||video.Height<=0||audio.Channels<=0{return remuxPlan{},false}
 p=hlsOutputProfile(p,output)
 if req.AudioStreamIndex!=nil&&*req.AudioStreamIndex>=0&&audio.Index!=*req.AudioStreamIndex{return remuxPlan{},false}
 overall:=positive(a.Format.BitRate)
 for _,n:=range []int64{positive(string(p.MaxStreamingBitrate)),positive(string(p.MaxStaticBitrate))}{if n>0&&(cap==0||n<cap){cap=n}}
 // Polyfin counts an unknown rate by its analysed video size. This
 // estimate is only for negotiation, never reported as measured bitrate.
 counted:=countedSourceBitrate(a)
 if !encode&&cap>0&&(counted<=0||counted>cap){return remuxPlan{},false}
 outputCodec:=video.Codec;if encode{outputCodec="h264"}
 for _,pr:=range p.TranscodingProfiles{
  if !strings.EqualFold(pr.Type,"Video")||!strings.EqualFold(pr.Protocol,"hls")||pr.Context!=""&&!strings.EqualFold(pr.Context,"Streaming")||!containerAllows(pr.Container,output)||!csvAllows(pr.VideoCodec,outputCodec){continue}
  channels:=audio.Channels
  maxCh:=positive(string(pr.MaxAudioChannels))
  canCopy:=hlsTSAudioCarries(audio.Codec)&&csvAllows(pr.AudioCodec,audio.Codec)&&(maxCh==0||int64(channels)<=maxCh)&&(req.AllowAudioStreamCopy==nil||*req.AllowAudioStreamCopy)
  // Try the original track first. If codec/profile restrictions reject
  // it, try the already supported AAC conversion within the same profile.
  // Never interpret an unknown or failed condition as permission to copy.
  for _,conversion:=range []bool{false,true}{
   if !conversion&&!canCopy||conversion&&(copyAudioOnly||!csvAllows(pr.AudioCodec,"aac")){continue}
   outAudio:=audio
   plan:=remuxPlan{video:video.Index,audio:audio.Index,minSegments:int(min(positive(string(pr.MinSegments)),int64(livePlaylistWindow))),channels:channels,audioCodec:audio.Codec,container:output,videoCodec:outputCodec}
   if conversion{
    plan.convertAudio=true;plan.audioCodec="aac";plan.channels=min(channels,6)
    if maxCh>0&&int64(plan.channels)>maxCh{plan.channels=int(maxCh)}
    if plan.channels<=0{continue}
    plan.audioBitrate=audioBitrateFor(plan.channels,cap)
    outAudio.Codec="aac";outAudio.Profile="LC";outAudio.Channels=plan.channels;outAudio.SampleRate="48000";outAudio.BitRate=strconv.FormatInt(plan.audioBitrate,10)
    // Keep the existing conservative cap for copied video: budget
    // the replacement audio in addition to the known source total.
    if !encode&&cap>0&&counted>cap-plan.audioBitrate{continue}
   }
   outVideo,outputRate:=video,overall
   if !encode&&plan.convertAudio&&overall>0{
    if overall>math.MaxInt64-plan.audioBitrate{continue}
    outputRate=overall+plan.audioBitrate
   }
   if encode{
    var ok bool
    app:=h264AppCaps(p,pr,video,outAudio,overall,output)
    plan.encode,outVideo,outputRate,ok=newVideoEncoding(video,outAudio,cap,caps,app)
    if !ok{continue}
   }
   // Polyfin RemuxTag: advertise the actual MP4 tag, not the input TS.
   if output=="mp4"{
    outVideo.CodecTag="avc1";outVideo.IsAVC="true"
    if outVideo.Codec=="hevc"{outVideo.CodecTag="hvc1";outVideo.IsAVC=""}
   }else{outVideo.CodecTag=""}
   if ok,_:=conditions(pr.Conditions,outVideo,outAudio,outputRate);!ok{continue}
   // Reuse device restrictions with the negotiated output track selection.
   candidate:=*a;candidate.Streams=[]probeStream{outVideo,outAudio};candidate.Format.Name="mpegts"
   if output=="mp4"{candidate.Format.Name="mov,mp4"}
   if encode||plan.convertAudio&&outputRate>0{candidate.Format.BitRate=strconv.FormatInt(outputRate,10)}
   profile:=*p;profile.DirectPlayProfiles=[]directProfile{{Type:"Video",Container:output,VideoCodec:outVideo.Codec,AudioCodec:outAudio.Codec}}
   profile.MaxStaticBitrate=""
   if !profileAccepts(&profile,&candidate,output,cap,nil,nil){continue}
   return plan,true
  }
 }
 return remuxPlan{},false
}
var segmentName=regexp.MustCompile("^seg[0-9]{9,12}\\.(ts|m4s)$")
var liveInitPattern=regexp.MustCompile("^init[0-9]{9,12}\\.mp4$")
func liveInitName(start int64)string{return fmt.Sprintf("init%09d.mp4",start)}
func liveMapName(line string)(string,bool){
 const prefix="#EXT-X-MAP:URI=\""
 if !strings.HasPrefix(line,prefix)||!strings.HasSuffix(line,"\""){return "",false}
 name:=strings.TrimSuffix(strings.TrimPrefix(line,prefix),"\"")
 return name,liveInitPattern.MatchString(name)
}
func validLiveInit(data []byte)bool{
 haveType,haveMovie:=false,false
 for len(data)>=8{
  n:=uint64(binary.BigEndian.Uint32(data))
  if n<8||n>uint64(len(data)){return false}
  switch string(data[4:8]){
  case "ftyp":if haveType||haveMovie{return false};haveType=true
  case "moov":if !haveType||haveMovie{return false};haveMovie=true
  default:return false
  }
  data=data[n:]
 }
 return len(data)==0&&haveType&&haveMovie
}

// Polyfin v0.100.1 internal/hls/live.go uses temp_file, and livebuffer.go
// takes in only segments already present. Our existing HTTP PUT sink needs
// the same publication invariant: independent HTTP requests may complete
// in a different order than the muxer sends them. Never publish partial media.
// Track the original Polyfin livebuffer.go discontinuity accounting in
// the same bounded RAM window. A child process may reset its timestamps,
// but a client must never see its advertised sequence number go backwards.
type livePlaylistSegment struct{
 name string
 init string
 number int64
 duration float64
 discontinuity bool
 discontinuities int
}
type remuxPlaylist struct{
 data []byte
 items []livePlaylistSegment
 first,last,muxFirst int64
 target int
 independent,end bool
}
func liveSegmentNumber(name string)(int64,bool){
 if !segmentName.MatchString(name){return 0,false}
 n,e:=strconv.ParseInt(strings.TrimSuffix(strings.TrimPrefix(name,"seg"),filepath.Ext(name)),10,64)
 return n,e==nil
}
func parseRemuxPlaylist(data []byte)*remuxPlaylist{
 if len(data)>65536||!strings.HasPrefix(string(data),"#EXTM3U\n"){return nil}
 p:=&remuxPlaylist{first:-1,last:-1}
 var duration float64
 init:=""
 for _,line:=range strings.Split(strings.TrimSpace(string(data)),"\n"){
  line=strings.TrimSpace(line)
  if line==""{continue}
  if strings.HasPrefix(line,"#"){
   if strings.HasPrefix(line,"#EXT-X-MAP:"){
    name,ok:=liveMapName(line);if !ok||duration!=0{return nil}
    init=name;continue
   }
   if strings.Contains(line,"URI=")||strings.Contains(line,"://"){return nil}
   switch{
   case strings.HasPrefix(line,"#EXTINF:"):
    value,_,_:=strings.Cut(strings.TrimPrefix(line,"#EXTINF:"),",")
    n,e:=strconv.ParseFloat(value,64)
    if e!=nil||!(n>0&&n<=float64(math.MaxInt32)){return nil}
    duration=n
   case strings.HasPrefix(line,"#EXT-X-TARGETDURATION:"):
    n,e:=strconv.Atoi(strings.TrimPrefix(line,"#EXT-X-TARGETDURATION:"))
    if e!=nil||n<1||int64(n)>math.MaxInt32{return nil}
    p.target=max(p.target,n)
   case line=="#EXT-X-INDEPENDENT-SEGMENTS":p.independent=true
   case line=="#EXT-X-ENDLIST":p.end=true
   case line=="#EXTM3U",strings.HasPrefix(line,"#EXT-X-VERSION:"),strings.HasPrefix(line,"#EXT-X-MEDIA-SEQUENCE:"),line=="#EXT-X-DISCONTINUITY":
   default:return nil
   }
   continue
  }
  // FFmpeg can use absolute loopback paths in its own manifest.
  name:=filepath.Base(line)
  n,ok:=liveSegmentNumber(name)
  if !ok||duration<=0||p.last>=0&&n!=p.last+1{return nil}
  if strings.HasSuffix(name,".m4s")!=(init!=""){return nil}
  if p.first<0{p.first=n};p.last=n
  p.items=append(p.items,livePlaylistSegment{name:name,init:init,number:n,duration:duration})
  p.target=max(p.target,int(math.Round(duration)),1)
  duration=0
  if len(p.items)>remuxRing{return nil}
 }
 if len(p.items)==0||duration!=0{return nil}
 p.muxFirst=p.first
 return p
}
func(p *remuxPlaylist) contains(name string)bool{
 if p!=nil{for _,s:=range p.items{if s.name==name{return true}}};return false
}
func(p *remuxPlaylist) newerThan(old *remuxPlaylist)bool{
 if old==nil{return true}
 if p.last!=old.last{return p.last>old.last}
 if p.end!=old.end{return p.end}
 return p.first>=old.first
}
// Original livebuffer.go playlist(): preserve the discontinuity count
// after the boundary segment slides out, and never decrease target duration.
func(p *remuxPlaylist) render()[]byte{
 var out strings.Builder
 version:=6;if p.items[0].init!=""{version=7}
 fmt.Fprintf(&out,"#EXTM3U\n#EXT-X-VERSION:%d\n#EXT-X-TARGETDURATION:%d\n#EXT-X-MEDIA-SEQUENCE:%d\n",version,p.target,p.first)
 first:=p.items[0];before:=first.discontinuities
 if first.discontinuity{before--}
 if before>0{fmt.Fprintf(&out,"#EXT-X-DISCONTINUITY-SEQUENCE:%d\n",before)}
 if p.independent{out.WriteString("#EXT-X-INDEPENDENT-SEGMENTS\n")}
 init:=""
 for _,s:=range p.items{
  if s.discontinuity{out.WriteString("#EXT-X-DISCONTINUITY\n")}
  if s.init!=""&&s.init!=init{fmt.Fprintf(&out,"#EXT-X-MAP:URI=\"%s\"\n",s.init);init=s.init}
  fmt.Fprintf(&out,"#EXTINF:%.6f,\n%s\n",s.duration,s.name)
 }
 if p.end{out.WriteString("#EXT-X-ENDLIST\n")}
 return []byte(out.String())
}
// Accumulate the bounded metadata for not-yet-published uploads. The
// newest muxer manifest can arrive before earlier segment PUTs finish.
// Retain overlapping descriptions, never a second copy of media.
func(l *liveRemux) queuePendingLocked(p *remuxPlaylist){
 if !p.newerThan(l.published)||!p.newerThan(l.pending){return}
 if q:=l.pending;q!=nil&&q.first<p.first&&q.last+1>=p.first{
  var prefix []livePlaylistSegment
  for _,s:=range q.items{if s.number<p.first{prefix=append(prefix,s)}}
  p.items=append(prefix,p.items...)
  if len(p.items)>remuxRing{p.items=p.items[len(p.items)-remuxRing:]}
  p.first=p.items[0].number
  p.target=max(p.target,q.target)
 }
 l.pending=p;l.publishPendingLocked()
}
// As in Polyfin livebuffer.go takeIn, publish complete media as it
// becomes available. Do not require the entire latest muxer window to
// arrive before making room for the rest: old window + pending uploads
// otherwise exhaust the ring after a restart.
func(l *liveRemux) publishPendingLocked(){
 p:=l.pending;if p==nil{return}
 old:=l.published
 first:=0
 for first<len(p.items)&&old!=nil&&p.items[first].number<=old.last{first++}
 end:=first
 for end<len(p.items)&&l.segments[p.items[end].name]!=nil{
  s:=p.items[end]
  if s.init!=""&&(l.inits[s.init]==nil||l.segmentInits[s.name]!=s.init){break}
  end++
 }
 if end==first&&first<len(p.items){return}
 if end==first&&old==nil{return}
 next:=&remuxPlaylist{target:p.target,independent:p.independent,end:p.end&&end==len(p.items)}
 var items []livePlaylistSegment
 if old!=nil{
  next.target=max(next.target,old.target)
  // Carry the previous complete window across a restart. If a
  // delayed muxer playlist actually skipped media, mark the gap too.
  if first==end||p.items[first].number<=old.last+1{
   items=append(items,old.items...)
   next.independent=next.independent&&old.independent
  }else{l.restartBoundary=true}
 }
 for _,s:=range p.items[first:end]{
  if l.restartBoundary{
   s.discontinuity=true;l.discontinuities++;l.restartBoundary=false
  }
  s.discontinuities=l.discontinuities
  items=append(items,s)
 }
 if len(items)==0{return}
 // Keep the advertised window size and immutable publication.
 if len(items)>livePlaylistWindow{items=items[len(items)-livePlaylistWindow:]}
 next.items=append([]livePlaylistSegment(nil),items...)
 next.first=next.items[0].number;next.last=next.items[len(next.items)-1].number
 next.data=next.render()
 if old==nil||next.last>old.last{l.lastOutput=time.Now()}
 l.published=next
 if end==len(p.items){l.pending=nil}else{
  p.items=append([]livePlaylistSegment(nil),p.items[end:]...)
  p.first=p.items[0].number
 }
 l.notify()
}
// If a missing upload has fallen out of the newest muxer manifest and
// prevents progress under the ring cap, it can no longer pin the buffer.
// Only metadata is dropped here; the next complete window marks any gap.
func(l *liveRemux) discardObsoletePendingLocked()bool{
 p:=l.pending;if p==nil||p.first>=p.muxFirst{return false}
 i:=0
 for i<len(p.items)&&p.items[i].number<p.muxFirst{i++}
 if i==0||i==len(p.items){return false}
 p.items=append([]livePlaylistSegment(nil),p.items[i:]...)
 p.first=p.items[0].number
 l.publishPendingLocked()
 return true
}
// The generation token invalidates in-flight PUTs from a terminated child.
// Restart only after its sink/source/slot have been closed.
func(l *liveRemux) beginRun()(uint64,int64,bool){
 l.mu.Lock();defer l.mu.Unlock()
 if l.closed{return 0,0,false}
 l.generation++
 start:=int64(0)
 if l.published!=nil{start=l.published.last+1;l.restartBoundary=true}
 if l.fmp4{l.runInit=liveInitName(start)}
 l.lastOutput=time.Now()
 return l.generation,start,true
}
func(l *liveRemux) endRun(generation uint64){
 l.mu.Lock();defer l.mu.Unlock()
 if l.generation!=generation||l.closed{return}
 l.generation++
 l.pending=nil
 last:=int64(-1);if l.published!=nil{last=l.published.last}
 // The next child can reuse only unadvertised numbers. Already published
 // data and still-retained old segments remain available during recovery.
 kept:=l.order[:0]
 for _,name:=range l.order{
  n,_:=liveSegmentNumber(name)
  if n>last{l.bytes-=int64(len(l.segments[name]));delete(l.segments,name);delete(l.segmentInits,name)}else{kept=append(kept,name)}
 }
 l.order=kept;l.runInit="";l.pruneInitsLocked();l.notify()
}
// Polyfin livebuffer.go keeps removed files for a further publication
// because a viewer may still request them. With a fixed RAM ring, protect
// the most recent window actually sent to this viewer instead of increasing
// the buffer. A newer GET supersedes the older window, and a completed
// segment GET releases its lease. Do not renew leases on playlist polling.
func(l *liveRemux) offerLocked(p *remuxPlaylist,now time.Time){
 if p==nil||l.offered==p{return}
 seconds:=float64(p.target)
 for _,s:=range p.items{seconds+=s.duration}
 until:=now.Add(time.Duration(min(seconds,remuxIdle.Seconds())*float64(time.Second)))
 unread:=make(map[string]time.Time,len(p.items))
 for _,s:=range p.items{
  if previous,ok:=l.unread[s.name];ok{unread[s.name]=previous}else{unread[s.name]=until}
 }
 l.offered=p;l.unread=unread;l.notify()
}
func(l *liveRemux) readComplete(name string){
 l.mu.Lock();defer l.mu.Unlock()
 if until,ok:=l.unread[name];ok&&!until.IsZero(){
  // Retain a zero entry so a later overlapping manifest does not
  // re-pin a segment the same viewer has already downloaded.
  l.unread[name]=time.Time{};l.notify()
 }
}
// Account init bytes in the same ring budget, releasing a run's init
// once its last retained fragment leaves the buffer.
func(l *liveRemux) pruneInitsLocked(){
 for init,data:=range l.inits{
  if init==l.runInit{continue}
  used:=false
  for _,name:=range l.segmentInits{if name==init{used=true;break}}
  if !used{l.bytes-=int64(len(data));delete(l.inits,init)}
 }
}
func(l *liveRemux) store(ctx context.Context,generation uint64,name string,data []byte)bool{
 if name=="index.m3u8"{
  l.mu.Lock();defer l.mu.Unlock()
  if ctx.Err()!=nil||l.closed||l.finished||l.generation!=generation{return false}
  p:=parseRemuxPlaylist(data);if p==nil{return false}
  for _,s:=range p.items{
   if strings.HasSuffix(s.name,".m4s")!=l.fmp4||s.init!=l.runInit{return false}
  }
  l.queuePendingLocked(p);return true
 }
 isInit:=liveInitPattern.MatchString(name)
 if len(data)==0||int64(len(data))>remuxSegmentMax{return false}
 if isInit{
  if !l.fmp4||!validLiveInit(data){return false}
 }else if !segmentName.MatchString(name)||strings.HasSuffix(name,".m4s")!=l.fmp4{return false}
 for{
  l.mu.Lock()
  if ctx.Err()!=nil||l.closed||l.finished||l.generation!=generation||l.segments[name]!=nil||isInit&&(name!=l.runInit||l.inits[name]!=nil){l.mu.Unlock();return false}
  var waitUntil time.Time
  for !isInit&&len(l.order)>=remuxRing||l.bytes+int64(len(data))>remuxBudget{
   victim:=-1
   now:=time.Now()
   for i,old:=range l.order{
    if l.published.contains(old)||l.pending.contains(old){continue}
    // Keep an unadvertised upload while it can still be published.
    // Once the pending window has moved beyond it, it is obsolete.
    number,_:=liveSegmentNumber(old)
    if (l.published==nil||number>l.published.last)&&(l.pending==nil||number>=l.pending.first){continue}
    if until:=l.unread[old];until.After(now){
     if waitUntil.IsZero()||until.Before(waitUntil){waitUntil=until}
     continue
    }
    victim=i;break
   }
   if victim<0{
    if l.discardObsoletePendingLocked(){waitUntil=time.Time{};continue}
    break
   }
   old:=l.order[victim];l.order=append(l.order[:victim],l.order[victim+1:]...)
   l.bytes-=int64(len(l.segments[old]));delete(l.segments,old);delete(l.unread,old);delete(l.segmentInits,old);l.pruneInitsLocked()
  }
  if (isInit||len(l.order)<remuxRing)&&l.bytes+int64(len(data))<=remuxBudget{
   if isInit{l.inits[name]=data}else{
    l.order=append(l.order,name);l.segments[name]=data
    if l.fmp4{l.segmentInits[name]=l.runInit}
   }
   l.bytes+=int64(len(data))
   l.publishPendingLocked();l.notify();l.mu.Unlock();return true
  }
  changed:=l.changed;l.mu.Unlock()
  // Backpressure is needed only if a reader's outstanding lease is
  // the limiting factor. Never exceed the ring or retained-byte cap,
  // and do not hold the mutex while the viewer reads the old segment.
  if waitUntil.IsZero(){return false}
  timer:=time.NewTimer(max(time.Until(waitUntil),0))
  select{
  case <-ctx.Done():timer.Stop();return false
  case <-changed:timer.Stop()
  case <-timer.C:
  }
 }
}
func(l *liveRemux) sink(ctx context.Context,generation uint64)(string,func(),error){
 listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return "",nil,ErrOrigin}
 token,e:=randomToken();if e!=nil{listener.Close();return "",nil,ErrOrigin}
 base,closeSink:=l.startSink(ctx,generation,listener,token)
 return base,closeSink,nil
}
func(l *liveRemux) startSink(ctx context.Context,generation uint64,listener net.Listener,token string)(string,func()){
 base:="http://"+listener.Addr().String()+"/"+token+"/"
 activity:=&liveSinkActivity{busy:map[net.Conn]struct{}{},changed:make(chan struct{})}
 srv:=&http.Server{ReadHeaderTimeout:3*time.Second,ReadTimeout:15*time.Second,WriteTimeout:5*time.Second,IdleTimeout:5*time.Second,MaxHeaderBytes:8192,ConnState:activity.state}
 // At most one media upload waits for ring space; allow the small
 // playlist PUT independently so out-of-order publication still works.
 uploading:=make(chan struct{},1)
 initUpload:=make(chan struct{},1)
 srv.Handler=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if ctx.Err()!=nil||r.Host!=listener.Addr().String()||!strings.HasPrefix(r.URL.Path,"/"+token+"/")||r.URL.RawQuery!=""{w.WriteHeader(403);return}
  name:=strings.TrimPrefix(r.URL.Path,"/"+token+"/")
  // The muxer never requests this private barrier. The closing side
  // uses it after the child exits, to pass the completed PUT connections
  // already waiting in the same listener's accept queue.
  if name=="drain"&&r.Method==http.MethodHead{w.WriteHeader(204);return}
  if r.Method!="PUT"{w.WriteHeader(403);return}
  limit:=remuxSegmentMax
  if name=="index.m3u8"{limit=65536}else if !segmentName.MatchString(name)&&!liveInitPattern.MatchString(name){w.WriteHeader(404);return}
  if r.ContentLength>limit{w.WriteHeader(413);return}
  if name!="index.m3u8"{
   gate:=uploading
   if liveInitPattern.MatchString(name){gate=initUpload}
   select{
   case gate<-struct{}{}:defer func(){<-gate}()
   case <-ctx.Done():w.WriteHeader(503);return
   }
  }
  data,e:=io.ReadAll(io.LimitReader(r.Body,limit+1))
  if e!=nil||int64(len(data))>limit{w.WriteHeader(413);return}
  // A complete PUT is an object handed to the live buffer. FFmpeg may
  // close its HTTP connection without waiting for the response, which
  // cancels r.Context even though every byte arrived successfully.
  // Only the child/session lifetime, generation and storage deadline
  // may cancel publication after successful body receipt.
  wait,stop:=context.WithTimeout(ctx,remuxIdle);defer stop()
  // Stop, child cancellation and the watchdog still bound the wait.
  _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(remuxIdle+time.Second))
  if !l.store(wait,generation,name,data){
   if wait.Err()!=nil{w.WriteHeader(503)}else{w.WriteHeader(413)}
   return
  }
  w.WriteHeader(200)
 })
 go func(){_ = srv.Serve(listener)}()
 var once sync.Once
 return base,func(){once.Do(func(){l.drainLiveSink(ctx,generation,srv,base,activity)})}
}

// Track accepted sockets, including StateNew: a later barrier can
// complete before an earlier PUT has even parsed its request headers.
// Idle keep-alive sockets do not count as outstanding uploads.
type liveSinkActivity struct{
 mu sync.Mutex
 busy map[net.Conn]struct{}
 changed chan struct{}
}
func(a *liveSinkActivity) state(conn net.Conn,state http.ConnState){
 a.mu.Lock();defer a.mu.Unlock()
 _,wasBusy:=a.busy[conn]
 busy:=state==http.StateNew||state==http.StateActive
 if busy==wasBusy{return}
 if busy{a.busy[conn]=struct{}{}}else{delete(a.busy,conn)}
 close(a.changed);a.changed=make(chan struct{})
}
func(a *liveSinkActivity) snapshot()(bool,<-chan struct{}){
 a.mu.Lock();defer a.mu.Unlock()
 return len(a.busy)>0,a.changed
}
// FFmpeg's nonpersistent PUTs may finish writing before Go accepts or
// handles their sockets. The barrier drains the original accept backlog,
// but does not establish that the final manifest has been published.
// Keep the listener open while accepted uploads remain outstanding OR
// a complete segment still lacks published metadata. Never synthesize
// a manifest or advertise a segment with an unknown duration.
// Bound the whole drain by the original three seconds; cancellation
// still closes immediately and a failed mux retains its last valid window.
func(l *liveRemux) drainLiveSink(ctx context.Context,generation uint64,srv *http.Server,base string,activity *liveSinkActivity){
 drain,stop:=context.WithTimeout(ctx,3*time.Second);defer stop()
 if drain.Err()==nil{
  transport:=&http.Transport{DisableKeepAlives:true}
  req,e:=http.NewRequestWithContext(drain,http.MethodHead,base+"drain",nil)
  if e==nil{if res,e:=transport.RoundTrip(req);e==nil{_=res.Body.Close()}}
  transport.CloseIdleConnections()
 }
 // Shutdown closes the listener before waiting for handlers. Defer
 // that step until the actual complete-media invariant is satisfied.
 l.awaitSinkDrain(drain,generation,activity)
 if srv.Shutdown(drain)!=nil{_=srv.Close()}
}
func(l *liveRemux) awaitSinkDrain(ctx context.Context,generation uint64,activity *liveSinkActivity){
 for ctx.Err()==nil{
  busy,connectionsChanged:=activity.snapshot()
  l.mu.Lock()
  if l.closed||l.finished||l.generation!=generation{l.mu.Unlock();return}
  last:=int64(-1)
  if l.published!=nil{last=l.published.last}
  unpublished:=false
  for _,name:=range l.order{
   number,ok:=liveSegmentNumber(name)
   if ok&&number>last{unpublished=true;break}
  }
  mediaChanged:=l.changed
  l.mu.Unlock()
  if !busy&&!unpublished{return}
  select{
  case <-ctx.Done():return
  case <-connectionsChanged:
  case <-mediaChanged:
  }
 }
}
func(l *liveRemux) clear(){l.mu.Lock();defer l.mu.Unlock();l.closed=true;l.segments=map[string][]byte{};l.inits=nil;l.segmentInits=nil;l.runInit="";l.order=nil;l.published=nil;l.pending=nil;l.offered=nil;l.unread=nil;l.bytes=0;l.notify()}
func(l *liveRemux) finish(){l.mu.Lock();defer l.mu.Unlock();l.finished=true;l.pending=nil;l.notify()}
// Shared track mapping and audio options. VOD and Live TV supply their
// timing-specific video arguments through the same encoder.
func remuxOutputArgs(plan remuxPlan)[]string{return remuxTrackArgs(plan,false)}
func remuxTrackArgs(plan remuxPlan,finite bool)[]string{
 video:="0:"+strconv.Itoa(plan.video)
 if plan.burn!=nil{video="[video]"}
 args:=[]string{"-map",video,"-map","0:"+strconv.Itoa(plan.audio),"-sn","-dn"}
 if plan.encode==nil{args=append(args,"-c:v","copy")}
 if plan.convertAudio{args=append(args,"-c:a",plan.audioCodec,"-b:a",strconv.FormatInt(plan.audioBitrate,10),"-ac",strconv.Itoa(plan.channels),"-ar","48000")}else{args=append(args,"-c:a","copy")}
 if plan.outputContainer()=="mp4"{
  tag:="avc1";if plan.videoCodec=="hevc"{tag="hvc1"}
  args=append(args,"-tag:v",tag)
  // Polyfin audioFilters: AAC framing changes, not its samples.
  // A finite job also removes audio priming before source time zero.
  var filters []string
  if !plan.convertAudio&&plan.audioCodec=="aac"{filters=append(filters,"aac_adtstoasc")}
  if finite{filters=append(filters,"noise=drop=lt(pts\\,0)")}
  if len(filters)>0{args=append(args,"-bsf:a",strings.Join(filters,","))}
 }
 return args
}
func(l *liveRemux) watched()bool{
 l.mu.Lock();defer l.mu.Unlock()
 return !l.closed&&time.Since(l.last)<=remuxIdle
}

func(b *Bridge) runRemux(g *playGrant,l *liveRemux){
 defer l.finish()
 var retry liveRetryState
 for g.ctx.Err()==nil&&l.watched(){
  // Reuse the normal authenticated session check (including TTL/expiry)
  // and current subscription limit before every new origin connection.
  check,stop:=context.WithTimeout(g.ctx,25*time.Second)
  _,e:=b.validateSession(check,g.owner);stop()
  if e!=nil{return}
  g.owner.mu.Lock();limit:=g.owner.auth.connections;g.owner.mu.Unlock()
  if limit<=0||b.media.overLimit(g.owner.uid,limit){return}
  generation,start,ok:=l.beginRun();if !ok{return}
  started:=time.Now()
  again:=b.runRemuxAttempt(g,l,limit,generation,start)
  l.endRun(generation)
  if !again||g.ctx.Err()!=nil||!l.watched(){return}
  delay,ok:=retry.next(started,time.Now())
  if !ok||!waitLiveRestart(g.ctx,delay){return}
 }
}
// One child and one authorized source at a time; the deferred cleanup
// completes before the retry loop can acquire another slot.
func(b *Bridge) runRemuxAttempt(g *playGrant,l *liveRemux,limit int,generation uint64,start int64)bool{
 ctx,cancel:=context.WithCancel(g.ctx);defer cancel()
 var source io.ReadCloser
 var e error
 hls:=g.meta.sourceHLS||strings.HasSuffix(strings.ToLower(g.source.Path),".m3u8")
 if !hls{source=b.media.takePrepared(ctx,g)}
 release:=func(){}
 if source==nil{release,e=b.media.acquire(ctx,g.owner,g,limit);if e!=nil{return false}}
 defer release()
 var input []string
 closeInput:=func(){}
 if hls{
  input,closeInput,e=b.openPrivateLiveHLS(b.withSource(ctx,g.owner),g.source,g.meta.sourceFMP4)
  if e!=nil{return true}
 }else if source!=nil{
  closeInput=func(){_=source.Close()}
  input=[]string{"-protocol_whitelist","pipe","-f","mpegts","-i","pipe:0"}
 }else{
  res,e:=b.openAfterLiveClose(ctx,g.owner,g.source);if e!=nil{return true}
  source=res.Body;closeInput=func(){_=source.Close()}
  if res.StatusCode!=200{closeInput();return retryLiveStatus(res.StatusCode)}
  if res.Header.Get("Content-Encoding")!=""&&res.Header.Get("Content-Encoding")!="identity"{closeInput();return false}
  if typ:=res.Header.Get("Content-Type");typ!=""&&(validMediaType(typ)==""||manifestType(validMediaType(typ))){closeInput();return false}
  input=[]string{"-protocol_whitelist","pipe","-f","mpegts","-i","pipe:0"}
 }
 defer closeInput()
 base,closeSink,e:=l.sink(ctx,generation);if e!=nil{return false};defer closeSink()
 // No provider URL, credentials or user-controlled arguments enter argv.
 args:=[]string{"-hide_banner","-loglevel","error","-nostdin","-probesize","2000000","-analyzeduration","3000000"}
 args=append(args,input...)
 args=append(args,remuxOutputArgs(g.remux)...)
 segmentSeconds:="2" // retain the validated copied-video path
 flags:="omit_endlist" // a live interruption is never a finite VOD end
 if g.remux.encode!=nil{
  args=append(args,g.remux.encode.liveArgs()...)
  segmentSeconds=strconv.Itoa(liveEncodeSegment)
  // Match the source implementation's first-segment request and
  // independently decodable converted segments. The existing bounded
  // RAM sink takes the place of temp_file, not an extra relay.
  args=append(args,"-hls_init_time","1")
  flags+="+independent_segments"
 }
 args=append(args,"-map_metadata","-1","-map_chapters","-1","-f","hls","-hls_time",segmentSeconds,"-hls_list_size",strconv.Itoa(livePlaylistWindow),"-hls_flags",flags,"-start_number",strconv.FormatInt(start,10))
 suffix:=".ts"
 if l.fmp4{
  args=append(args,"-hls_segment_type","fmp4","-hls_fmp4_init_filename",liveInitName(start))
  suffix=".m4s"
 }else{args=append(args,"-hls_segment_type","mpegts")}
 args=append(args,"-method","PUT","-http_persistent","0","-hls_segment_filename",base+"seg%09d"+suffix,base+"index.m3u8")
 cmd:=exec.CommandContext(ctx,b.media.remuxPath,args...)
 cmd.Env=[]string{"LANG=C","LC_ALL=C"}
 var stdin io.WriteCloser
 if source!=nil{stdin,e=cmd.StdinPipe();if e!=nil{return false}}
 cmd.Stdout=io.Discard;cmd.Stderr=io.Discard;cmd.WaitDelay=time.Second
 if e=cmd.Start();e!=nil{if stdin!=nil{_=stdin.Close()};return false}
 inputDone:=make(chan struct{})
 if stdin!=nil{go func(){defer close(inputDone);defer stdin.Close();_,_=io.CopyBuffer(stdin,source,make([]byte,64<<10))}()}else{close(inputDone)}
 watchdog:=make(chan struct{})
 retryable:=true // only the watchdog writes; read after its completion
 go func(){
  defer close(watchdog)
  t:=time.NewTicker(5*time.Second);defer t.Stop()
  for{select{case <-ctx.Done():return;case <-t.C:
   l.mu.Lock();idle:=time.Since(l.last)>remuxIdle||l.closed;stalled:=time.Since(l.lastOutput)>liveStall;l.mu.Unlock()
   if idle{retryable=false;cancel();return}
   if stalled{cancel();return}
   check,stop:=context.WithTimeout(ctx,25*time.Second);_,e:=b.validateSession(check,g.owner);stop()
   if e!=nil{retryable=false;cancel();return}
   g.owner.mu.Lock();n:=g.owner.auth.connections;g.owner.mu.Unlock()
   if n<=0||b.media.overLimit(g.owner.uid,n){retryable=false;cancel();return}
  }}
 }()
 e=cmd.Wait()
 // The muxer may exit before the HTTP handlers finish processing the final
 // PUTs. Drain on success before cancelling the sink context.
 if e==nil{closeSink()}
 cancel();closeInput();if stdin!=nil{_=stdin.Close()}
 <-inputDone;<-watchdog
 // Both EOF and a stalled/failed child can be transient. Never discard
 // the last completed window just because the current child exited.
 return retryable&&g.ctx.Err()==nil
}
// Polyfin waits for the requested initial window. Bound it to the
// existing RAM window; do not make every later refresh wait again.
// A default request still starts on the first complete segment.
func(l *liveRemux) readyForViewer(minimum int)bool{
 return l.published!=nil&&(l.offered!=nil||len(l.published.items)>=max(1,minimum))
}
func(b *Bridge) remuxStream(w http.ResponseWriter,r *http.Request,g *playGrant,limit int){
 file:=query(r,"segment")
 if file!=""&&!segmentName.MatchString(file)&&!liveInitPattern.MatchString(file){w.WriteHeader(404);return}
 if r.Header.Get("Range")!=""{w.WriteHeader(416);return}
 l:=g.live
 l.mu.Lock()
 if l.closed{l.mu.Unlock();w.WriteHeader(502);return}
 l.last=time.Now()
 if !l.running{
  if file!=""||r.Method=="HEAD"{l.mu.Unlock();w.WriteHeader(404);return}
  l.running=true;go b.runRemux(g,l)
 }
 l.mu.Unlock()
 // Wait for the first actual segment, not a fictional placeholder.
 ctx,cancel:=context.WithTimeout(r.Context(),20*time.Second);defer cancel()
 for{
  if g.ctx.Err()!=nil{w.WriteHeader(401);return}
  l.mu.Lock();var data []byte
  if file==""{
   if l.readyForViewer(g.remux.minSegments){
    data=l.published.data
    if r.Method=="GET"&&!l.finished&&!l.closed{l.offerLocked(l.published,time.Now())}
   }
  }else if liveInitPattern.MatchString(file){data=l.inits[file]}else{data=l.segments[file]}
  finished,changed:=l.finished||l.closed,l.changed;l.mu.Unlock()
  // Once the bounded retry budget is exhausted, do not serve an
  // eternally frozen live manifest. A new play creates a new grant.
  if file==""&&finished{w.WriteHeader(502);return}
  if len(data)>0{
   if file==""{
    var out strings.Builder
    for _,line:=range strings.Split(strings.TrimSpace(string(data)),"\n"){
     path:="/Videos/"+g.item+"/stream.m3u8?PlaySessionId="+g.id+"&segment="
     if segmentName.MatchString(line){line=path+line}else if name,ok:=liveMapName(line);ok{line="#EXT-X-MAP:URI=\""+path+name+"\""}
     out.WriteString(line);out.WriteByte('\n')
    }
    data=[]byte(out.String())
   }
   sandbox(w)
   typ:="video/mp2t";if file==""{typ="application/vnd.apple.mpegurl"}else if l.fmp4{typ="video/mp4"}
   w.Header().Set("Content-Type",typ);w.Header().Set("Content-Length",strconv.Itoa(len(data)))
   if r.Method=="HEAD"{return}
   n,e:=w.Write(data)
   if file!=""&&e==nil&&n==len(data){l.readComplete(file)}
   return
  }
  if file!=""{w.WriteHeader(404);return}
  if finished{w.WriteHeader(502);return}
  select{case <-ctx.Done():w.WriteHeader(503);return;case <-g.ctx.Done():w.WriteHeader(401);return;case <-changed:}
 }
}
