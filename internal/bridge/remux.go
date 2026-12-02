// Optional, bounded live HLS fallback. Polyfin v0.100.1 remux.go,
// profile.go and docs/playback.md motivate selection only after Direct Play
// fails. FFmpeg reads only authorized MPEG-TS bytes on stdin and writes
// only to its own private loopback HLS sink. No media files on disk.
package bridge

import(
 "context"
 "io"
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
type transcodeProfile struct{
 Container,Type,VideoCodec,AudioCodec,Protocol,Context string
 MaxAudioChannels wireText
 Conditions []condition
}
type remuxPlan struct{video,audio int;convertAudio bool;channels int;audioCodec string}
type liveRemux struct{
 mu sync.Mutex
 segments map[string][]byte
 order []string
 bytes int64
 playlist []byte
 changed chan struct{}
 running,finished,closed bool
 last,lastOutput time.Time
}
func newLiveRemux()*liveRemux{return &liveRemux{segments:map[string][]byte{},changed:make(chan struct{}),last:time.Now(),lastOutput:time.Now()}}
func(l *liveRemux) notify(){close(l.changed);l.changed=make(chan struct{})}
func(b *Bridge) ConfigureRemux(path string)error{
 if path==""{return nil}
 if !filepath.IsAbs(path)||b.media.probePath==""{return ErrOrigin}
 real,e:=filepath.EvalSymlinks(path);if e!=nil{return ErrOrigin}
 st,e:=os.Stat(real);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0111==0{return ErrOrigin}
 b.media.remuxPath=real
 return nil
}
func liveRemuxPlan(p *deviceProfile,a *analysis,req playbackRequest,cap int64)(remuxPlan,bool){
 if !profileBounded(p)||req.EnableDirectStream!=nil&&!*req.EnableDirectStream||req.AllowVideoStreamCopy!=nil&&!*req.AllowVideoStreamCopy||req.SubtitleStreamIndex!=nil&&*req.SubtitleStreamIndex>=0{return remuxPlan{},false}
 var video,audio probeStream;haveV,haveA:=false,false
 for _,s:=range a.Streams{
  if s.Type=="video"&&s.Disposition.Attached==0&&!haveV{video=s;haveV=true}
  if s.Type=="audio"{
   if req.AudioStreamIndex!=nil&&*req.AudioStreamIndex>=0{if s.Index==*req.AudioStreamIndex{audio=s;haveA=true}}else if !haveA||s.Disposition.Default==1{audio=s;haveA=true}
  }
 }
 if !haveV||!haveA||video.Codec!="h264"||video.Width<=0||video.Height<=0||audio.Channels<=0{return remuxPlan{},false}
 if req.AudioStreamIndex!=nil&&*req.AudioStreamIndex>=0&&audio.Index!=*req.AudioStreamIndex{return remuxPlan{},false}
 overall:=positive(a.Format.BitRate)
 for _,n:=range []int64{positive(string(p.MaxStreamingBitrate)),positive(string(p.MaxStaticBitrate))}{if n>0&&(cap==0||n<cap){cap=n}}
 // No claim that an unknown input rate satisfies a finite bitrate cap.
 if cap>0&&(overall<=0||overall>cap){return remuxPlan{},false}
 for _,pr:=range p.TranscodingProfiles{
  if !strings.EqualFold(pr.Type,"Video")||!strings.EqualFold(pr.Protocol,"hls")||pr.Context!=""&&!strings.EqualFold(pr.Context,"Streaming")||!containerAllows(pr.Container,"ts")||!csvAllows(pr.VideoCodec,video.Codec){continue}
  channels:=audio.Channels
  maxCh:=positive(string(pr.MaxAudioChannels))
  canCopy:=audio.Codec=="aac"&&csvAllows(pr.AudioCodec,audio.Codec)&&(maxCh==0||int64(channels)<=maxCh)&&(req.AllowAudioStreamCopy==nil||*req.AllowAudioStreamCopy)
  outAudio:=audio
  plan:=remuxPlan{video:video.Index,audio:audio.Index,channels:channels,audioCodec:audio.Codec}
  if !canCopy{
   if !csvAllows(pr.AudioCodec,"aac"){continue}
   plan.convertAudio=true;plan.audioCodec="aac";plan.channels=min(channels,2)
   if maxCh>0&&int64(plan.channels)>maxCh{plan.channels=int(maxCh)}
   if plan.channels<=0{continue}
   outAudio.Codec="aac";outAudio.Profile="LC";outAudio.Channels=plan.channels;outAudio.SampleRate="48000";outAudio.BitRate="128000"
   // Include the new audio bitrate conservatively in the limit.
   if cap>0&&overall>cap-128000{continue}
  }
  if ok,_:=conditions(pr.Conditions,video,outAudio,overall);!ok{continue}
  // Reuse device restrictions with the actual output track selection.
  candidate:=*a;candidate.Streams=[]probeStream{video,outAudio};candidate.Format.Name="mpegts"
  profile:=*p;profile.DirectPlayProfiles=[]directProfile{{Type:"Video",Container:"ts",VideoCodec:video.Codec,AudioCodec:outAudio.Codec}}
  profile.MaxStaticBitrate=""
  if !profileAccepts(&profile,&candidate,"ts",cap,nil,nil){continue}
  return plan,true
 }
 return remuxPlan{},false
}
var segmentName=regexp.MustCompile("^seg[0-9]{9,12}\\.ts$")
func(l *liveRemux) store(name string,data []byte)bool{
 l.mu.Lock();defer l.mu.Unlock()
 if l.closed{return false}
 if name=="index.m3u8"{
  if !strings.HasPrefix(string(data),"#EXTM3U\n"){return false}
  // The muxer is trusted to produce normal HLS tags, but never expose
  // its loopback destination or any unrecognized URI.
  var clean strings.Builder
  for _,line:=range strings.Split(strings.TrimSpace(string(data)),"\n"){
   line=strings.TrimSpace(line)
   if line==""{continue}
   if strings.HasPrefix(line,"#"){
    if strings.Contains(line,"URI=")||strings.Contains(line,"://"){return false}
   }else{
    // FFmpeg normally writes a basename. Accept its own HTTP output
    // path only by reducing it to an existing, strictly named segment.
    line=filepath.Base(line)
    if !segmentName.MatchString(line)||l.segments[line]==nil{return false}
   }
   clean.WriteString(line);clean.WriteByte('\n')
  }
  l.playlist=[]byte(clean.String());l.lastOutput=time.Now();l.notify();return true
 }
 if !segmentName.MatchString(name)||len(data)==0||int64(len(data))>remuxSegmentMax||l.segments[name]!=nil{return false}
 // Never evict a segment still advertised by the current playlist:
 // cancel explicitly if the bounded ring cannot contain the next one.
 for len(l.order)>=remuxRing||l.bytes+int64(len(data))>remuxBudget{
  if len(l.order)==0||strings.Contains(string(l.playlist),l.order[0]){return false}
  old:=l.order[0];l.order=l.order[1:];l.bytes-=int64(len(l.segments[old]));delete(l.segments,old)
 }
 l.order=append(l.order,name);l.segments[name]=data;l.bytes+=int64(len(data));l.lastOutput=time.Now();l.notify();return true
}
func(l *liveRemux) sink(ctx context.Context)(string,func(),error){
 listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return "",nil,ErrOrigin}
 token,e:=randomToken();if e!=nil{listener.Close();return "",nil,ErrOrigin}
 base:="http://"+listener.Addr().String()+"/"+token+"/"
 srv:=&http.Server{ReadHeaderTimeout:3*time.Second,ReadTimeout:15*time.Second,WriteTimeout:5*time.Second,IdleTimeout:5*time.Second,MaxHeaderBytes:8192}
 srv.Handler=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if ctx.Err()!=nil||r.Host!=listener.Addr().String()||r.Method!="PUT"||!strings.HasPrefix(r.URL.Path,"/"+token+"/")||r.URL.RawQuery!=""{w.WriteHeader(403);return}
  name:=strings.TrimPrefix(r.URL.Path,"/"+token+"/")
  limit:=remuxSegmentMax
  if name=="index.m3u8"{limit=65536}else if !segmentName.MatchString(name){w.WriteHeader(404);return}
  if r.ContentLength>limit{w.WriteHeader(413);return}
  data,e:=io.ReadAll(io.LimitReader(r.Body,limit+1))
  if e!=nil||int64(len(data))>limit||!l.store(name,data){w.WriteHeader(413);return}
  w.WriteHeader(200)
 })
 go func(){_ = srv.Serve(listener)}()
 return base,func(){_ = srv.Close()},nil
}
func(l *liveRemux) clear(){l.mu.Lock();defer l.mu.Unlock();l.closed=true;l.segments=map[string][]byte{};l.order=nil;l.playlist=nil;l.bytes=0;l.notify()}
func(l *liveRemux) finish(){l.mu.Lock();defer l.mu.Unlock();l.finished=true;l.notify()}
func(b *Bridge) runRemux(g *playGrant,l *liveRemux,limit int){
 defer l.finish()
 ctx,cancel:=context.WithCancel(g.ctx);defer cancel()
 select{case b.media.remuxGate<-struct{}{}:defer func(){<-b.media.remuxGate}();default:return}
 release,e:=b.media.acquire(ctx,g.owner,g,limit);if e!=nil{return};defer release()
 res,e:=b.provider.openMedia(ctx,"GET",g.source,"");if e!=nil{return};defer res.Body.Close()
 if res.StatusCode!=200||res.Header.Get("Content-Encoding")!=""&&res.Header.Get("Content-Encoding")!="identity"{return}
 base,closeSink,e:=l.sink(ctx);if e!=nil{return};defer closeSink()
 // Kill the child and close source immediately on session cancellation.
 // No provider URL, credentials or user-controlled arguments enter argv.
 plan:=g.remux
 args:=[]string{"-hide_banner","-loglevel","error","-nostdin","-protocol_whitelist","pipe","-f","mpegts","-probesize","2000000","-analyzeduration","3000000","-i","pipe:0","-map","0:"+strconv.Itoa(plan.video),"-map","0:"+strconv.Itoa(plan.audio),"-c:v","copy","-sn","-dn"}
 if plan.convertAudio{args=append(args,"-c:a","aac","-b:a","128k","-ac",strconv.Itoa(plan.channels),"-ar","48000")}else{args=append(args,"-c:a","copy")}
 args=append(args,"-f","hls","-hls_time","2","-hls_list_size","4","-hls_segment_type","mpegts","-method","PUT","-http_persistent","0","-hls_segment_filename",base+"seg%09d.ts",base+"index.m3u8")
 cmd:=exec.CommandContext(ctx,b.media.remuxPath,args...)
 cmd.Env=[]string{"LANG=C","LC_ALL=C"}
 stdin,e:=cmd.StdinPipe();if e!=nil{return}
 cmd.Stdout=io.Discard;cmd.Stderr=io.Discard;cmd.WaitDelay=time.Second
 if e=cmd.Start();e!=nil{stdin.Close();return}
 inputDone:=make(chan struct{})
 go func(){defer close(inputDone);defer stdin.Close();_,_=io.CopyBuffer(stdin,res.Body,make([]byte,64<<10))}()
 watchdog:=make(chan struct{})
 go func(){
  defer close(watchdog)
  t:=time.NewTicker(5*time.Second);defer t.Stop()
  for{select{case <-ctx.Done():return;case <-t.C:
   l.mu.Lock();idle:=time.Since(l.last)>remuxIdle||time.Since(l.lastOutput)>mediaStall;l.mu.Unlock()
   if idle{cancel();return}
   check,stop:=context.WithTimeout(ctx,25*time.Second);_,e:=b.validateSession(check,g.owner);stop()
   if e!=nil{cancel();return}
   g.owner.mu.Lock();n:=g.owner.auth.connections;g.owner.mu.Unlock()
   if n<=0||b.media.overLimit(g.owner.uid,n){cancel();return}
  }}
 }()
 e=cmd.Wait()
 cancel();_=res.Body.Close();_=stdin.Close()
 <-inputDone;<-watchdog
 if e!=nil{l.clear()}
}
func(b *Bridge) remuxStream(w http.ResponseWriter,r *http.Request,g *playGrant,limit int){
 file:=query(r,"segment")
 if file!=""&&!segmentName.MatchString(file){w.WriteHeader(404);return}
 if r.Header.Get("Range")!=""{w.WriteHeader(416);return}
 l:=g.live
 l.mu.Lock()
 if l.closed{l.mu.Unlock();w.WriteHeader(502);return}
 l.last=time.Now()
 if !l.running{
  if file!=""||r.Method=="HEAD"{l.mu.Unlock();w.WriteHeader(404);return}
  l.running=true;go b.runRemux(g,l,limit)
 }
 l.mu.Unlock()
 // Wait for the first actual segment, not a fictional placeholder.
 ctx,cancel:=context.WithTimeout(r.Context(),20*time.Second);defer cancel()
 for{
  if g.ctx.Err()!=nil{w.WriteHeader(401);return}
  l.mu.Lock();var data []byte
  if file==""{data=l.playlist}else{data=l.segments[file]}
  finished,changed:=l.finished||l.closed,l.changed;l.mu.Unlock()
  if len(data)>0{
   if file==""{
    var out strings.Builder
    for _,line:=range strings.Split(strings.TrimSpace(string(data)),"\n"){
     if segmentName.MatchString(line){line="/Videos/"+g.item+"/stream.m3u8?PlaySessionId="+g.id+"&segment="+line}
     out.WriteString(line);out.WriteByte('\n')
    }
    data=[]byte(out.String())
   }
   sandbox(w)
   typ:="video/mp2t";if file==""{typ="application/vnd.apple.mpegurl"}
   w.Header().Set("Content-Type",typ);w.Header().Set("Content-Length",strconv.Itoa(len(data)))
   if r.Method=="HEAD"{return};_,_=w.Write(data);return
  }
  if file!=""{w.WriteHeader(404);return}
  if finished{w.WriteHeader(502);return}
  select{case <-ctx.Done():w.WriteHeader(503);return;case <-g.ctx.Done():w.WriteHeader(401);return;case <-changed:}
 }
}
