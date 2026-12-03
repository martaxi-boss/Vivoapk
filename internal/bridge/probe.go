// Device-profile direct-play negotiation with actual ffprobe analysis.
// Polyfin v0.100.1 internal/media/probe.go and internal/playback/profile.go
// are the reference: bounded private Range reads for files, pipe for Live TV.
package bridge

import(
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "io"
 "math"
 "net/http"
 "log"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "time"
)
const maxLiveProbeBytes int64=8<<20
const probeEntries="format=format_name,bit_rate,duration,size:stream=index,id,codec_type,codec_name,profile,level,codec_tag_string,width,height,channels,sample_rate,bit_rate,bits_per_raw_sample,avg_frame_rate,r_frame_rate,pix_fmt,field_order,color_transfer,color_range,color_space,color_primaries,is_avc:stream_disposition=default,attached_pic,forced,hearing_impaired:stream_tags=language,title,filename,mimetype,comment:stream_side_data=side_data_type,dv_profile,dv_bl_signal_compatibility_id"
type probeStream struct{
 Index int
 TrackID string `json:"id"`
 Type string `json:"codec_type"`
 Codec string `json:"codec_name"`
 Profile string
 CodecTag string `json:"codec_tag_string"`
 Level,Width,Height,Channels int
 SampleRate string `json:"sample_rate"`
 BitRate string `json:"bit_rate"`
 Bits string `json:"bits_per_raw_sample"`
 FPS string `json:"avg_frame_rate"`
 RealFPS string `json:"r_frame_rate"`
 Pixel string `json:"pix_fmt"`
 FieldOrder string `json:"field_order"`
 Transfer string `json:"color_transfer"`
 ColorRange string `json:"color_range"`
 ColorSpace string `json:"color_space"`
 ColorPrimaries string `json:"color_primaries"`
 SideData []struct{
  Type string `json:"side_data_type"`
  DVProfile int `json:"dv_profile"`
  DVCompatibility int `json:"dv_bl_signal_compatibility_id"`
 } `json:"side_data_list"`
 IsAVC string `json:"is_avc"`
 Disposition struct{Default,Forced int;Attached int `json:"attached_pic"`;HearingImpaired int `json:"hearing_impaired"`}
 Tags struct{Language,Title,Filename,Mimetype,Comment string}
}
type analysis struct{
 Format struct{
  Name string `json:"format_name"`
  BitRate string `json:"bit_rate"`
  Duration string
  Size string
 }
 Streams []probeStream
 fileSize int64 // verified by the private Range reader, never a catalogue estimate
 generation *byte // server-side identity of this verified analysis, not a client key
 hlsSource *url.URL // private media playlist selected and verified for this analysis
 hlsFMP4 bool // verified fragmented MP4 initialization and media
 hlsRuntime int64 // duration of complete finite manifest, never a segment duration
}
type analysisKey struct{scope,item,ext string}
type cachedAnalysis struct{v *analysis;until time.Time}
type directProfile struct{Container,AudioCodec,VideoCodec,Type string}
type condition struct{Condition,Property string;Value wireText;IsRequired bool}
type codecProfile struct{Type,Codec,Container,SubContainer string;Conditions,ApplyConditions []condition}
type containerProfile struct{Type,Container string;Conditions []condition}
type deviceProfile struct{
 Name string
 DirectPlayProfiles []directProfile
 TranscodingProfiles []transcodeProfile
 CodecProfiles []codecProfile
 ContainerProfiles []containerProfile
 SubtitleProfiles []subtitleProfile
 MaxStreamingBitrate,MaxStaticBitrate wireText
}
type playbackRequest struct{
 DeviceProfile *deviceProfile
 MediaSourceId,UserId string
 EnableDirectPlay,EnableDirectStream,EnableTranscoding,AllowAudioStreamCopy,AllowVideoStreamCopy *bool
 IsPlayback bool
 MaxStreamingBitrate wireText
 AudioStreamIndex,SubtitleStreamIndex,SecondarySubtitleStreamIndex *int
 StartTimeTicks *int64
}
func decodeRequest(w http.ResponseWriter,r *http.Request,v any,max int64)error{
 d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,max))
 if e:=d.Decode(v);e!=nil{return e}
 var extra json.RawMessage
 if d.Decode(&extra)!=io.EOF{return ErrOrigin};return nil
}
func(b *Bridge) ConfigureProbe(path string)error{
 if path==""{return nil}
 if !filepath.IsAbs(path){return ErrOrigin}
 real,e:=filepath.EvalSymlinks(path);if e!=nil{return ErrOrigin}
 st,e:=os.Stat(real);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0111==0{return ErrOrigin}
 b.media.probePath=real
 return nil
}
type limitedOutput struct{buf bytes.Buffer;left int}
func(l *limitedOutput) Write(p []byte)(int,error){if len(p)>l.left{return 0,ErrLimit};n,e:=l.buf.Write(p);l.left-=n;return n,e}
func positive(s string)int64{n,e:=strconv.ParseInt(s,10,64);if e!=nil||n<=0{return 0};return n}
func frameRate(s string)float64{
 x,y,ok:=strings.Cut(s,"/");if !ok{return 0}
 a,e:=strconv.ParseFloat(x,64);b,e2:=strconv.ParseFloat(y,64)
 if e!=nil||e2!=nil||!(a>0&&a<=math.MaxFloat64&&b>0&&b<=math.MaxFloat64){return 0}
 rate:=a/b
 if !(rate>0&&rate<=math.MaxFloat64){return 0}
 return rate
}
// Polyfin playback/convert.go knownRate: prefer the average, then the
// reference rate. A time-base reciprocal is not a usable frame rate.
// Unlike the original conversion default of 30, retain the connector's
// conservative refusal when neither rate can be analyzed.
func(s probeStream) sourceFrameRate()float64{
 for _,raw:=range []string{s.FPS,s.RealFPS}{
  if rate:=frameRate(raw);rate>0&&rate<=240{return rate}
 }
 return 0
}
func bitDepth(s probeStream)int64{
 if n:=positive(s.Bits);n>0{return n}
 switch s.Pixel{case "yuv420p","yuvj420p","yuv422p","yuv444p","nv12":return 8;case "yuv420p10le","yuv422p10le","yuv444p10le","p010le":return 10;case "yuv420p12le","yuv422p12le","yuv444p12le":return 12}
 return 0
}
func(s probeStream) dolbyVision()bool{
 for _,side:=range s.SideData{if side.Type=="DOVI configuration record"{return true}}
 return false
}
func rangeType(s probeStream)string{
 for _,side:=range s.SideData{
  if side.Type=="DOVI configuration record"{
   switch side.DVCompatibility{case 1:return "DOVIWithHDR10";case 2:return "DOVIWithSDR";case 4:return "DOVIWithHLG"}
   return "DOVI"
  }
 }
 switch s.Transfer{
 case "bt709","smpte170m","bt470bg","iec61966-2-1","smpte240m","bt2020-10","bt2020-12":return "SDR"
 case "arib-std-b67":return "HLG"
 case "smpte2084":return "HDR10"
 }
 return ""
}
func(s probeStream) dto()map[string]any{
 typ:=strings.ToUpper(s.Type[:1])+s.Type[1:]
 v:=map[string]any{"Index":s.Index,"Type":typ,"Codec":s.Codec,"IsDefault":s.Disposition.Default==1,"IsExternal":false}
 if s.Type=="audio"{
  if lang:=subtitleLanguage(s);lang!=""{v["Language"]=lang}
  title:=strings.ToValidUTF8(strings.TrimSpace(s.Tags.Title),"");title=strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(title,"\x00",""),"\r"," "),"\n"," ")
  if len(title)>1024{title=strings.ToValidUTF8(title[:1024],"")}
  if title!=""{v["Title"]=title;v["DisplayTitle"]=title}else{
   label:=strings.ToUpper(s.Codec);if lang:=subtitleLanguage(s);lang!=""{label=lang+" - "+label}
   if s.Channels>0{label+=" - "+strconv.Itoa(s.Channels)+" ch"};v["DisplayTitle"]=label
  }
 }
 if s.Profile!=""{v["Profile"]=s.Profile};if s.Level>0{v["Level"]=s.Level};if s.Width>0{v["Width"]=s.Width};if s.Height>0{v["Height"]=s.Height}
 if s.Channels>0{v["Channels"]=s.Channels};if n:=positive(s.SampleRate);n>0{v["SampleRate"]=n}
 if n:=positive(s.BitRate);n>0{v["BitRate"]=n};if n:=bitDepth(s);n>0{v["BitDepth"]=n};if n:=frameRate(s.FPS);n>0&&n<=240{v["AverageFrameRate"]=n};if n:=frameRate(s.RealFPS);n>0&&n<=240{v["RealFrameRate"]=n}
 if s.Pixel!=""{v["PixelFormat"]=s.Pixel}
 if r:=rangeType(s);r!=""{v["VideoRangeType"]=r;if r=="SDR"{v["VideoRange"]="SDR"}else{v["VideoRange"]="HDR"}}
 return v
}
func containerFor(ext string)string{switch ext{case "ts","m2ts":return "mpegts";case "m3u8":return "hls";case "mpg","mpeg":return "mpeg";case "mov":return "mov"};return ext}
func formatMatches(a *analysis,ext string)bool{
 f:=a.Format.Name
 switch ext{
 case "ts","m2ts":return containsCSV(f,"mpegts")
 case "m3u8":if a.hlsFMP4{return a.hlsSource!=nil&&(containsCSV(f,"mov")||containsCSV(f,"mp4"))};return containsCSV(f,"mpegts")
 case "mp4","mov":return containsCSV(f,"mov")||containsCSV(f,"mp4")
 case "mkv":return containsCSV(f,"matroska")
 case "webm":return containsCSV(f,"webm")
 case "mpg","mpeg":return containsCSV(f,"mpeg")
 default:return containsCSV(f,ext)
 }
}
func csvAllows(list,value string)bool{return list==""||containsCSV(list,value)}
func containerAllows(list,ext string)bool{
 if list==""||containsCSV(list,ext)||containsCSV(list,containerFor(ext)){return true}
 return ext=="m3u8"&&containsCSV(list,"hls")
}
func profileBounded(p *deviceProfile)bool{
 if p==nil||len(p.Name)>256||len(p.DirectPlayProfiles)>256||len(p.CodecProfiles)>256||len(p.ContainerProfiles)>256||len(p.TranscodingProfiles)>256||len(p.SubtitleProfiles)>256{return false}
 for _,c:=range p.TranscodingProfiles{if len(c.Conditions)>64{return false}}
 for _,c:=range p.CodecProfiles{if len(c.Conditions)>64||len(c.ApplyConditions)>64{return false}}
 for _,c:=range p.ContainerProfiles{if len(c.Conditions)>64{return false}}
 return true
}
func property(name string,v,a probeStream,overall int64)(string,bool){
 num:=func(n int64)(string,bool){if n<=0{return "",false};return strconv.FormatInt(n,10),true}
 switch strings.ToLower(name){
 case "width","videowidth":return num(int64(v.Width))
 case "height","videoheight":return num(int64(v.Height))
 case "videobitdepth":return num(bitDepth(v))
 case "videolevel":return num(int64(v.Level))
 case "videoprofile":return v.Profile,v.Profile!=""
 case "videocodec":return v.Codec,v.Codec!=""
 case "videocodectag":return v.CodecTag,v.CodecTag!=""
 case "videoframerate":if n:=v.sourceFrameRate();n>0{return strconv.FormatFloat(n,'f',3,64),true}
 case "videobitrate":return num(positive(v.BitRate))
 case "audiobitrate":return num(positive(a.BitRate))
 case "audiochannels":return num(int64(a.Channels))
 case "audiosamplerate":return num(positive(a.SampleRate))
 case "audioprofile":return a.Profile,a.Profile!=""
 case "audiocodec":return a.Codec,a.Codec!=""
 case "bitrate":return num(overall)
 case "videorangetype":r:=rangeType(v);return r,r!=""
 case "videorange":r:=rangeType(v);if r=="SDR"{return "SDR",true};if r!=""{return "HDR",true}
 case "isinterlaced":
  switch v.FieldOrder{case "progressive":return "false",true;case "tt","bb","tb","bt":return "true",true}
 case "isavc":if v.IsAVC=="true"||v.IsAVC=="false"{return v.IsAVC,true}
 }
 return "",false
}
func conditions(cs []condition,v,a probeStream,overall int64)(bool,bool){
 for _,c:=range cs{
  val,known:=property(c.Property,v,a,overall)
  if !known{if c.IsRequired{return false,false};continue}
  want:=string(c.Value);ok:=false
  equal:=strings.EqualFold
  if strings.EqualFold(c.Property,"VideoProfile")&&strings.EqualFold(v.Codec,"h264"){equal=h264ProfileMatches}
  // FPS is a number, including when a client sends Equals rather than
  // LessThanEqual. Do not reject 25.000 merely because it is written 25.
  if strings.EqualFold(c.Property,"VideoFramerate"){
   equal=func(x,y string)bool{
    a,e:=strconv.ParseFloat(strings.TrimSpace(x),64);b,e2:=strconv.ParseFloat(strings.TrimSpace(y),64)
    return e==nil&&e2==nil&&a>0&&a<=240&&a==b
   }
  }
  switch c.Condition{
  case "Equals":ok=equal(val,want)
  case "NotEquals":ok=!equal(val,want)
  case "EqualsAny":for _,w:=range strings.Split(want,"|"){if equal(val,w){ok=true}}
  case "LessThanEqual","GreaterThanEqual":
   x,e:=strconv.ParseFloat(val,64);y,e2:=strconv.ParseFloat(want,64);if e!=nil||e2!=nil{return false,false}
   if c.Condition=="LessThanEqual"{ok=x<=y}else{ok=x>=y}
  default:return false,false
  }
  if !ok{return false,true}
 }
 return true,true
}
func profileAccepts(p *deviceProfile,a *analysis,ext string,requestedCap int64,videoAudioIndex *int,subtitleIndex *int)bool{
 if !profileBounded(p)||!formatMatches(a,ext){return false}
 if subtitleIndex!=nil&&*subtitleIndex>=0{
  found:=false
  for _,st:=range a.Streams{if st.Index==*subtitleIndex&&st.Type=="subtitle"&&embeddedSubtitle(p,st,ext){found=true;break}}
  if !found{return false}
 }
 var videos,audios []probeStream
 for _,s:=range a.Streams{if s.Codec==""{continue};switch s.Type{case "video":if s.Disposition.Attached==0{videos=append(videos,s)};case "audio":audios=append(audios,s)}}
 if len(videos)==0||len(audios)==0{return false}
 if videoAudioIndex!=nil&&*videoAudioIndex>=0{ok:=false;for _,s:=range audios{if s.Index==*videoAudioIndex{ok=true}};if !ok{return false}}
 accepted:=false
 for _,d:=range p.DirectPlayProfiles{
  if !strings.EqualFold(d.Type,"Video")||!containerAllows(d.Container,ext){continue}
  ok:=true;for _,s:=range videos{if !csvAllows(d.VideoCodec,s.Codec){ok=false}};for _,s:=range audios{if !csvAllows(d.AudioCodec,s.Codec){ok=false}}
  if ok{accepted=true;break}
 }
 if !accepted{return false}
 overall:=positive(a.Format.BitRate)
 cap:=requestedCap
 for _,n:=range []int64{positive(string(p.MaxStreamingBitrate)),positive(string(p.MaxStaticBitrate))}{if n>0&&(cap==0||n<cap){cap=n}}
 if cap>0{counted:=countedSourceBitrate(a);if counted<=0||counted>cap{return false}}
 // Conservatively validate every actual video/audio combination. Unknown
 // required conditions cannot be treated as a supported codec.
 for _,v:=range videos{for _,audio:=range audios{
  for _,c:=range p.ContainerProfiles{
   if strings.EqualFold(c.Type,"Video")&&containerAllows(c.Container,ext){if ok,_:=conditions(c.Conditions,v,audio,overall);!ok{return false}}
  }
  for _,c:=range p.CodecProfiles{
   var codec string
   switch strings.ToLower(c.Type){case "video":codec=v.Codec;case "videoaudio","audio":codec=audio.Codec;default:continue}
   if !csvAllows(c.Codec,codec)||!containerAllows(c.Container,ext){continue}
   if c.SubContainer!=""{return false}
   applies,known:=conditions(c.ApplyConditions,v,audio,overall);if !known{return false};if !applies{continue}
   if ok,_:=conditions(c.Conditions,v,audio,overall);!ok{return false}
  }
 }}
 return true
}
// Analyze the selected media playlist, not a different variant of its
// master. Initialization and media are fetched sequentially under one lease.
func(p *Provider) liveProbePlaylist(ctx context.Context,u *url.URL)(liveSourcePlaylist,*url.URL,error){
 raw,base,selected,e:=p.resolveLiveHLS(ctx,u);if e!=nil{return liveSourcePlaylist{},nil,e}
 n:=0
 playlist,e:=parseLiveSourcePlaylist(raw,base,p.allowedMedia,func(part liveSourcePart)string{n++;return "/probe/"+strconv.Itoa(n)})
 if e!=nil{return liveSourcePlaylist{},nil,e}
 return playlist,selected,nil
}
func(b *Bridge) analyze(ctx context.Context,s *session,item,kind,ext string,u *url.URL,limit int,handoff ...**preparedLive)(*analysis,error){
 var warm **preparedLive
 if len(handoff)>0{warm=handoff[0]}
 if warm!=nil&&*warm!=nil&&(*warm).address!=u.String(){(*warm).close();*warm=nil}
 k:=analysisKey{s.scope,item,ext}
 get:=func()*analysis{m:=b.media;m.mu.Lock();defer m.mu.Unlock();v:=m.analysis[k];if b.now().Before(v.until){return v.v};return nil}
 if a:=get();a!=nil{return a,nil}
 select{case b.media.probeGate<-struct{}{}:defer func(){<-b.media.probeGate}();case <-ctx.Done():return nil,ErrOrigin;case <-s.ctx.Done():return nil,ErrDenied}
 if a:=get();a!=nil{return a,nil}
 release,e:=b.media.acquire(ctx,s,nil,limit);if e!=nil{return nil,e}
 kept:=false;defer func(){if !kept{release()}}()
 ctx,cancel:=context.WithTimeout(ctx,12*time.Second);defer cancel()
 stop:=context.AfterFunc(s.ctx,cancel);defer stop()
 var a *analysis
 if (kind=="Movie"||kind=="Episode")&&ext!="m3u8"{
  a,e=b.probeFile(b.withSource(ctx,s),u,ext)
 }else if warm!=nil&&kind=="TvChannel"&&ext=="ts"{
  var ready *preparedLive
  a,ready,e=b.probePreparedLive(ctx,s,u,release)
  if ready!=nil{*warm=ready;kept=true}
 }else{
  a,e=b.probeLive(ctx,u,ext,s)
 }
 if e!=nil{return nil,e}
 if a==nil||len(a.Streams)==0||len(a.Streams)>64||!formatMatches(a,ext){return nil,errMediaFormat}
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 m:=b.media;m.mu.Lock();defer m.mu.Unlock();m.pruneLocked(b.now())
 if len(m.analysis)>=128{var oldest analysisKey;var at time.Time;for key,v:=range m.analysis{if at.IsZero()||v.until.Before(at){oldest,at=key,v.until}};delete(m.analysis,oldest)}
 // Polyfin retains a channel analysis for a week. Keep rotating HLS
 // signed URLs short-lived; raw TS metadata is scoped to its exact item.
 ttl:=10*time.Minute;if kind=="TvChannel"&&ext=="ts"{ttl=7*24*time.Hour}else if ext=="m3u8"{ttl=2*time.Minute}
 if s.ctx.Err()!=nil{return nil,ErrDenied}
 a.generation=new(byte)
 m.analysis[k]=cachedAnalysis{a,b.now().Add(ttl)}
 return a,nil
}
// Keep the already validated live input path. File analysis must be seekable.
func(b *Bridge) probeLive(ctx context.Context,u *url.URL,ext string,owners ...*session)(*analysis,error){
 upstream:=b.sourceIn(ctx);if len(owners)>0{upstream=b.sourceFor(owners[0])}
 var e error
 var selected *url.URL
 var body io.ReadCloser
 var init []byte
 fragmented:=false
 var hlsRuntime int64
 if ext=="m3u8"{
  playlist,source,err:=upstream.liveProbePlaylist(ctx,u);if err!=nil{return nil,err}
  selected,fragmented,hlsRuntime=source,playlist.fmp4,playlist.runtime
  if fragmented{
   rd,err:=upstream.openLiveSourcePart(ctx,playlist.init);if err!=nil{return nil,err}
   init,err=io.ReadAll(rd);rd.Close();if err!=nil{return nil,err}
  }
  body,e=upstream.openLiveSourcePart(ctx,playlist.last);if e!=nil{return nil,e}
 }else{
  var res *http.Response
  var err error
  if ext=="ts"&&len(owners)>0{res,err=b.openAfterLiveClose(ctx,owners[0],u)}else{res,err=upstream.openMedia(ctx,"GET",u,"")}
  if err!=nil{return nil,err}
  body=res.Body
  if res.StatusCode!=200&&res.StatusCode!=206{body.Close();return nil,ErrOrigin}
  if typ:=res.Header.Get("Content-Type");typ!=""&&validMediaType(typ)==""{body.Close();return nil,errMediaFormat}
  if enc:=res.Header.Get("Content-Encoding");enc!=""&&enc!="identity"{body.Close();return nil,errMediaFormat}
 }
 a,e:=b.probeLiveReader(ctx,body,init);if e!=nil{return nil,e}
 a.hlsSource=selected;a.hlsFMP4=fragmented;a.hlsRuntime=hlsRuntime
 return a,nil
}
func(b *Bridge) probeLiveReader(ctx context.Context,body io.ReadCloser,init []byte)(*analysis,error){
 defer body.Close()
 cmd:=exec.CommandContext(ctx,b.media.probePath,"-v","error","-protocol_whitelist","pipe","-probesize","2000000","-analyzeduration","3000000","-show_entries",probeEntries,"-of","json","-i","pipe:0")
 stdin,e:=cmd.StdinPipe();if e!=nil{return nil,ErrOrigin}
 cmd.Env=[]string{"LANG=C","LC_ALL=C"}
 out:=&limitedOutput{left:256<<10};cmd.Stdout=out;cmd.Stderr=io.Discard;cmd.WaitDelay=time.Second
 if e=cmd.Start();e!=nil{stdin.Close();return nil,errMediaFormat}
 done:=make(chan struct{})
 go func(){defer close(done);defer stdin.Close();_,_=io.CopyBuffer(stdin,io.LimitReader(io.MultiReader(bytes.NewReader(init),body),maxLiveProbeBytes),make([]byte,64<<10))}()
 e=cmd.Wait();_=body.Close();_=stdin.Close();<-done
 if e!=nil{return nil,errMediaFormat}
 var a analysis
 if json.Unmarshal(out.buf.Bytes(),&a)!=nil{return nil,errMediaFormat}
 return &a,nil
}
func(b *Bridge) playable(r *http.Request,s *session,id string)(catalogItem,error){
 if d,c,e:=b.resolveChild(r,s,id);e==nil{
  if c.season{return catalogItem{},errMediaFormat}
  ep:=d.episodes[c.index];return catalogItem{id:ep.id,key:ep.key,kind:"Episode",name:ep.name,extension:ep.extension},nil
 }else if e!=errNotFound{return catalogItem{},e}
 if _,channel,airing,e:=b.resolveProgram(r,s,id);e==nil{if !airing{return catalogItem{},errMediaFormat};return channel,nil}else if e!=errNotFound{return catalogItem{},e}
 x,release,e:=b.findItem(r,s,id,false);if e!=nil{return catalogItem{},e};defer release()
 if x.kind=="Movie"&&mediaExt(x.extension)==""{d,e:=b.getDetails(r,s,x);if e!=nil{return catalogItem{},e};x.extension=d.info.extension}
 if x.kind!="Movie"&&x.kind!="TvChannel"{return catalogItem{},errMediaFormat}
 return cloneCatalogItem(x),nil
}
func(b *Bridge) playbackInfo(w http.ResponseWriter,r *http.Request,s *session,id string){
 if b.media.probePath==""{w.WriteHeader(501);return}
 v,e:=bindPlaybackRequest(w,r)
 if e!=nil{w.WriteHeader(400);return}
 if v.UserId!=""&&!strings.EqualFold(clientGUID(v.UserId),s.uid){w.WriteHeader(403);return}
 if v.MediaSourceId!=""&&!strings.EqualFold(clientGUID(v.MediaSourceId),id){w.WriteHeader(404);return}
 if v.SecondarySubtitleStreamIndex!=nil&&*v.SecondarySubtitleStreamIndex>=0{mediaFailure(w,errMediaFormat);return}
 if v.DeviceProfile!=nil{
  if !profileBounded(v.DeviceProfile){w.WriteHeader(400);return}
  if e:=b.saveDeviceProfile(s,v.DeviceProfile,nil);e!=nil{failure(w,e);return}
 }else{s.mu.Lock();v.DeviceProfile=s.profile;s.mu.Unlock()}
 if !profileBounded(v.DeviceProfile){log.Print("native playback: missing_or_invalid_profile");mediaFailure(w,errMediaFormat);return}
 nativeAndroid,_:=nativeAndroidPlayer(r,v.DeviceProfile)
 nativeIOS:=nativeIOSPlayer(r,v.DeviceProfile)
 if nativeIOS{v.DeviceProfile=iosNativeHLSProfile(v.DeviceProfile)}
 allowDirect:=enabled(v.EnableDirectPlay)&&enabled(v.AllowAudioStreamCopy)&&enabled(v.AllowVideoStreamCopy)
 // An HLS fallback is advertised as Transcoding, not DirectStream.
 // The original Polyfin can choose HLS with both direct flags disabled.
 allowRemux:=b.media.remuxPath!=""&&enabled(v.EnableTranscoding)
 x,e:=b.playable(r,s,id);if e!=nil{log.Printf("native playback: item_%s",mediaDiagnostic(e));mediaFailure(w,e);return}
 title:=b.trackTitle(r,s,x)
 preferences:=b.state.trackPreferences(s.stateScope(),title)
 s.mu.Lock();limit:=s.auth.connections;formats:=append([]string(nil),s.auth.formats...);s.mu.Unlock()
 if limit<=0{mediaFailure(w,errMediaLimit);return}
 exts:=[]string{mediaExt(x.extension)}
 if x.kind=="TvChannel"{
  exts=nil
  if len(formats)==0||containsCSV(strings.Join(formats,","),"ts"){exts=append(exts,"ts")}
  if containsCSV(strings.Join(formats,","),"m3u8"){exts=append(exts,"m3u8")}
 }
 cap:=positive(string(v.MaxStreamingBitrate))
 var prepared *preparedLive
 defer func(){if prepared!=nil{prepared.close()}}()
 var handoff **preparedLive
 if v.IsPlayback{b.media.stopOther(s,id);if x.kind=="TvChannel"{handoff=&prepared}}
 last:=errMediaFormat
 // Always try all direct provider formats before considering remux.
 for _,ext:=range exts{
  if ext==""||!allowDirect{continue}
  // QueueManager.kt (Jellyfin Android v2.7.3) interprets HTTP Direct
  // Play as HLS, regardless of the advertised container. Raw live TS
  // is not a finite File: let the existing HLS copy/remux path handle it.
  if nativeAndroid&&x.kind=="TvChannel"&&ext!="m3u8"{continue}
  has:=false;for _,d:=range v.DeviceProfile.DirectPlayProfiles{if strings.EqualFold(d.Type,"Video")&&containerAllows(d.Container,ext){has=true}}
  if !has{continue}
  u,e:=b.sourceFor(s).mediaURL(s.account,x.kind,x.key,ext);if e!=nil{last=e;continue}
  a,e:=b.analyze(r.Context(),s,id,x.kind,ext,u,limit,handoff);if e!=nil{log.Printf("native playback: %s probe_%s",x.kind,mediaDiagnostic(e));last=e;if errors.Is(e,ErrDenied)||errors.Is(e,errMediaLimit){break};continue}
  if a.hlsSource!=nil{u=a.hlsSource}
  if ext=="m3u8"&&x.kind!="TvChannel"&&a.hlsRuntime<=0{continue}
  // Use a fresh request for each source; a previous format's indices
  // must never be imposed on a different stream layout.
  v:=v
  audioTracks:=trackStreams(a,nil)
  if v.AudioStreamIndex==nil||*v.AudioStreamIndex<0{v.AudioStreamIndex=preferences.Audio(audioTracks)}
  if !profileAccepts(v.DeviceProfile,a,ext,cap,v.AudioStreamIndex,nil){continue}
  var runtime int64
  if x.kind!="TvChannel"{
   if ext=="m3u8"{runtime=a.hlsRuntime}else if n,e:=strconv.ParseFloat(a.Format.Duration,64);e==nil&&n>0&&n<86400000{runtime=int64(n*10000000)}
  }
  protocol:=nativeDirectProtocol(r,v.DeviceProfile,x.kind,ext,a.fileSize,runtime)
  // A non-manifest that cannot honestly be described as a finite File
  // must not be handed to the native Android HLS reader either.
  if nativeAndroid&&ext!="m3u8"&&protocol!="File"{continue}
  subs:=b.prepareSubtitles(r.Context(),s,u,ext,a,v.DeviceProfile,false,x.kind!="TvChannel",limit,nil)
  if x.kind!="TvChannel"{
   subs=b.promoteCompleteSubtitles(s,id,u,a,v.DeviceProfile,subs,false,nil)
   subs=b.scanSelectedText(r.Context(),s,u,ext,a,v.DeviceProfile,subs,false,limit,v.SubtitleStreamIndex,nil)
  }
  offered:=trackStreams(a,subs)
  // Automatic selection considers only verified deliverable subtitles.
  // An explicit choice still requires delivery, without silent fallback.
  if v.SubtitleStreamIndex==nil{v.SubtitleStreamIndex=preferences.Subtitle(offered,v.AudioStreamIndex)}
  if !subtitleSelected(subs,v.SubtitleStreamIndex){continue}
  g,e:=b.media.issue(s,id,ext,u,b.now(),playMeta{kind:x.kind,runtime:runtime,size:a.fileSize,subtitles:subs,fonts:offeredFonts(a,ext,x.kind!="TvChannel"),generation:a.generation,tracks:makeTrackReport(title,offered),sourceHLS:a.hlsSource!=nil,sourceFMP4:a.hlsFMP4});if e!=nil{mediaFailure(w,e);return}
  if prepared!=nil&&ext=="ts"{b.media.attachPrepared(g,prepared);prepared=nil}
  streams:=[]map[string]any{};audio:=-1
  for _,st:=range a.Streams{if st.Type!="video"&&st.Type!="audio"{continue};if st.Disposition.Attached!=0{continue};streams=append(streams,st.dto());if st.Type=="audio"&&(audio<0||st.Disposition.Default==1){audio=st.Index}}
  streams=appendSubtitleDTOs(streams,g)
  if v.AudioStreamIndex!=nil&&*v.AudioStreamIndex>=0{audio=*v.AudioStreamIndex}
  path:=b.publicURL+"/Videos/"+id+"/stream."+ext+"?PlaySessionId="+g.id
  source:=map[string]any{"Id":id,"Name":x.name,"Path":path,"Protocol":"Http","Type":"Default","Container":containerFor(ext),"IsRemote":true,"IsInfiniteStream":x.kind=="TvChannel","SupportsDirectPlay":true,"SupportsDirectStream":enabled(v.EnableDirectStream),"SupportsTranscoding":false,"SupportsProbing":true,"RequiresOpening":false,"RequiresClosing":false,"MediaStreams":streams,"DefaultAudioStreamIndex":audio,"DefaultSubtitleStreamIndex":selectedSubtitleIndex(v.SubtitleStreamIndex),"MediaAttachments":fontDTOs(g),"Formats":[]string{},"RequiredHttpHeaders":map[string]string{},"VideoType":"VideoFile"}
  source["Protocol"]=protocol
  if n:=positive(a.Format.BitRate);n>0{source["Bitrate"]=n}
  if a.fileSize>0{source["Size"]=a.fileSize}
  if x.kind!="TvChannel"&&runtime>0{source["RunTimeTicks"]=runtime}
  log.Printf("native playback: %s direct_offered",x.kind)
  writeJSON(w,200,map[string]any{"MediaSources":[]any{source},"PlaySessionId":g.id});return
 }
 if allowRemux{
  for _,ext:=range exts{
   if x.kind=="TvChannel"&&ext!="ts"&&ext!="m3u8"||x.kind!="TvChannel"&&!vodFileExtension(ext){continue}
   u,e:=b.sourceFor(s).mediaURL(s.account,x.kind,x.key,ext);if e!=nil{last=e;continue}
   a,e:=b.analyze(r.Context(),s,id,x.kind,ext,u,limit,handoff);if e!=nil{log.Printf("native playback: %s probe_%s",x.kind,mediaDiagnostic(e));last=e;if errors.Is(e,ErrDenied)||errors.Is(e,errMediaLimit){break};continue}
   if a.hlsSource!=nil{u=a.hlsSource}
   v:=v
   if v.AudioStreamIndex==nil||*v.AudioStreamIndex<0{v.AudioStreamIndex=preferences.Audio(trackStreams(a,nil))}
   var plan remuxPlan
   var ok bool
   // A/V planning must not mistake an unverified selected subtitle for
   // a deliverable one. Check its actual delivery before issuing a grant.
   av:=v;av.SubtitleStreamIndex=nil
   // A grid or selected subtitle burn-in requires encoded video.
   // First verify subtitle delivery, then choose the single A/V plan.
   live:=x.kind=="TvChannel"
   var burnIndex *int
   if !live&&b.media.videoCaps.h264{
    burnIndex=v.SubtitleStreamIndex
    if burnIndex==nil{if _,canEncode:=phase3PreferredHLS(v.DeviceProfile,a,av,cap,true,b.media.videoCaps,nativeIOS);canEncode{burnIndex=preferredBurnCandidate(preferences,a,ext,v.DeviceProfile,v.AudioStreamIndex,b.media.videoCaps)}}
   }
   subs:=b.prepareSubtitles(r.Context(),s,u,ext,a,v.DeviceProfile,true,!live,limit,burnIndex)
   if !live{
    subs=b.promoteCompleteSubtitles(s,id,u,a,v.DeviceProfile,subs,true,burnIndex)
    selected:=v.SubtitleStreamIndex;if selected==nil{selected=burnIndex}
    subs=b.scanSelectedText(r.Context(),s,u,ext,a,v.DeviceProfile,subs,true,limit,selected,burnIndex)
   }
   offered:=trackStreams(a,subs)
   if v.SubtitleStreamIndex==nil{v.SubtitleStreamIndex=preferences.Subtitle(offered,v.AudioStreamIndex)}
   if !subtitleSelected(subs,v.SubtitleStreamIndex){continue}
   burn,burns:=subs.burnOffer(v.SubtitleStreamIndex)
   if !burns&&(live||!gridFileExtension(ext)){
    plan,ok=phase3PreferredHLS(v.DeviceProfile,a,av,cap,false,b.media.videoCaps,nativeIOS)
   }
   if !ok{plan,ok=phase3PreferredHLS(v.DeviceProfile,a,av,cap,true,b.media.videoCaps,nativeIOS)}
   if !ok{continue}
   if burns{if plan.encode==nil{continue};index:=burn.index;plan.burn=&index}
   meta:=playMeta{kind:x.kind,remux:&plan,subtitles:subs,generation:a.generation,tracks:makeTrackReport(title,offered),sourceHLS:ext=="m3u8",sourceFMP4:a.hlsFMP4}
   if x.kind!="TvChannel"{
    vod,e:=b.planVOD(r.Context(),s,u,ext,a,limit)
    if e!=nil{log.Printf("native playback: %s plan_%s",x.kind,mediaDiagnostic(e));last=e;if errors.Is(e,ErrDenied)||errors.Is(e,errMediaLimit){break};continue}
    meta.vod=vod;meta.runtime=int64(vod.duration/100);meta.size=a.fileSize
    meta.fonts=offeredFonts(a,ext,true)
    if indices:=subs.extractedIndices();len(indices)>0{
     if vod.grid{continue}
     vod.extraction=newVODExtraction(indices,subs.extractedPlainIndices(),subs.extractedStyledIndices(b.media.videoCaps),len(vod.starts))
    }
    if subs.hasHLS(){
     subs.shown=selectedSubtitleIndex(v.SubtitleStreamIndex)
     variant,ok:=vodHLSVariant(a,plan,vod)
     if !ok{continue}
     subs.variant=variant
    }
   }
   // AVPlayer gets the original single-variant master shape even
   // without HLS subtitles, when the negotiated bitrate is known.
   if nativeIOS&&!subs.hasHLS(){
    if variant,ok:=vodHLSVariant(a,plan,meta.vod);ok{meta.master=&variant}
   }
   g,e:=b.media.issue(s,id,"m3u8",u,b.now(),meta);if e!=nil{mediaFailure(w,e);return}
   if prepared!=nil&&ext=="ts"{b.media.attachPrepared(g,prepared);prepared=nil}
   streams:=[]map[string]any{};for _,st:=range a.Streams{if (st.Type=="video"||st.Type=="audio")&&st.Disposition.Attached==0{streams=append(streams,st.dto())}}
   streams=appendSubtitleDTOs(streams,g)
   path:="/Videos/"+id+"/stream.m3u8?PlaySessionId="+g.id
   if subs.hasHLS()||meta.master!=nil{path=vodHLSURL(g,"master.m3u8")}
   source:=map[string]any{"Id":id,"Name":x.name,"Path":b.publicURL+path,"Protocol":"Http","Type":"Default","Container":containerFor(plan.outputContainer()),"IsRemote":true,"IsInfiniteStream":x.kind=="TvChannel","SupportsDirectPlay":false,"SupportsDirectStream":false,"SupportsTranscoding":true,"TranscodingUrl":path,"TranscodingSubProtocol":"hls","TranscodingContainer":plan.outputContainer(),"MediaStreams":streams,"DefaultAudioStreamIndex":plan.audio,"DefaultSubtitleStreamIndex":selectedSubtitleIndex(v.SubtitleStreamIndex),"MediaAttachments":fontDTOs(g),"Formats":[]string{},"RequiredHttpHeaders":map[string]string{},"VideoType":"VideoFile","RequiresOpening":false,"RequiresClosing":false}
   if meta.vod!=nil{source["RunTimeTicks"]=meta.runtime;source["Size"]=meta.size}
   log.Printf("native playback: %s hls_offered",x.kind)
   writeJSON(w,200,map[string]any{"MediaSources":[]any{source},"PlaySessionId":g.id});return
  }
 }
 log.Printf("native playback: %s no_source_%s",x.kind,mediaDiagnostic(last))
 mediaFailure(w,last)
}



// Polyfin v0.100.1 playback/decide.go countedBitrate and convert.go
// sizeClass/rungs. Unknown input rate still counts against a client cap.
func countedSourceBitrate(a *analysis)int64{
 if n:=positive(a.Format.BitRate);n>0{return n}
 for _,st:=range a.Streams{
  if st.Type!="video"||st.Disposition.Attached!=0{continue}
  if st.Width<=0||st.Height<=0{return 10_000_000}
  rate:=int64(40_000_000)
  for _,r:=range []struct{height int;rate int64}{{2160,40_000_000},{1440,20_000_000},{1080,10_000_000},{720,5_000_000},{540,3_000_000},{480,2_000_000},{360,1_000_000}}{
   if st.Width<=(r.height*16+8)/9&&st.Height<=r.height{rate=r.rate}
  }
  return rate
 }
 return 0
}

 // Never log provider URLs, ids, profile text, raw error strings or credentials.
func mediaDiagnostic(e error)string{
 switch{
 case errors.Is(e,ErrDenied),errors.Is(e,errMediaGrant):return "denied"
 case errors.Is(e,errMediaLimit),errors.Is(e,ErrLimit):return "capacity"
 case errors.Is(e,errNotFound):return "not_found"
 case errors.Is(e,errMediaFormat):return "incompatible"
 case errors.Is(e,context.Canceled),errors.Is(e,context.DeadlineExceeded):return "timeout"
 default:return "origin_unavailable"
 }
}
