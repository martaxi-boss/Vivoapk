// Shared H.264 software encoding for VOD and Live TV, adapted from
// Polyfin v0.100.1 internal/playback/convert.go, internal/hls/manager.go
// and internal/hls/live.go (MIT; third_party/polyfin/LICENSE).
// CPU SDR/HDR conversion and deinterlacing; no GPU yet.
package bridge

import (
 "context"
 "io"
 "math"
 "os/exec"
 "strconv"
 "strings"
 "time"
)

// Polyfin internal/hls/capabilities.go: inspect the actual FFmpeg build.
// Failure to enumerate components leaves conversion disabled, not remux.
type videoConversionCaps struct{
 h264,toneMap,deinterlace,setParams,fpsFilter,fmp4,pgsBurn,textBurn,pgsTrackBurn,dvdTrackBurn,dvbTrackBurn bool
 extractText uint8
 extractStyled bool
}
func probeVideoConversionCaps(ff string)videoConversionCaps{
 list:=func(option string)map[string]bool{
  ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,ff,"-hide_banner",option)
  cmd.Env=[]string{"LANG=C","LC_ALL=C"};cmd.Stderr=io.Discard;cmd.WaitDelay=time.Second
  out:=&limitedOutput{left:512<<10};cmd.Stdout=out
  names:=map[string]bool{}
  if cmd.Run()!=nil{return names}
  for _,line:=range strings.Split(out.buf.String(),"\n"){
   fields:=strings.Fields(line)
   if len(fields)>=3&&strings.Trim(fields[0],".|ABCDEFGHIJKLMNOPQRSTUVWXYZ")==""{names[fields[1]]=true}
  }
  return names
 }
 enc,filters,muxers:=list("-encoders"),list("-filters"),list("-muxers")
 dec,demux:=list("-decoders"),list("-demuxers")
 picture:=filters["overlay"]&&filters["scale"]&&filters["fps"]
 var extract uint8
 if enc["webvtt"]&&muxers["webvtt"]{
  for _,codec:=range []string{"subrip","ass","ssa","webvtt","mov_text","text"}{
   if dec[codec]{extract|=extractTextBit(codec)}
  }
 }
 return videoConversionCaps{extractText:extract,extractStyled:muxers["ass"]&&dec["ass"],pgsTrackBurn:picture&&dec["pgssub"],dvdTrackBurn:picture&&dec["dvdsub"],dvbTrackBurn:picture&&dec["dvbsub"],textBurn:filters["subtitles"]&&demux["srt"]&&demux["ass"]&&dec["subrip"]&&dec["ass"],pgsBurn:dec["pgssub"]&&demux["sup"]&&filters["overlay"]&&filters["scale"],fmp4:muxers["hls"]&&muxers["mp4"],h264:enc["libx264"]&&filters["scale"]&&filters["format"],toneMap:filters["zscale"]&&filters["tonemap"],deinterlace:filters["yadif"],setParams:filters["setparams"],fpsFilter:filters["fps"]}
}
type videoEncoding struct{
 width,height,level int
 profile string
 bitrate,peak,buffer int64
 fps float64
 rateReduced bool
 toneMap,deinterlace,autoDeinterlace bool
 colorTags string
}

// Polyfin playback/convert.go: softwareHeight, rungs, AppCaps.fit,
// frame and appFrame. This CPU-only connector has no 1440p/2160p
// encoding rungs; the source itself can still Direct Play at any
// supported resolution. The CPU HDR cap stays at 720p.
var cpuVideoRungs=[]struct{height int;least,usual int64}{
 {1080,6_000_000,10_000_000},{720,3_000_000,5_000_000},
 {540,1_500_000,3_000_000},{480,900_000,2_000_000},{360,0,1_000_000},
}
type videoAppCaps struct{
 width,height,minLevel,maxLevel int
 bitrate int64
 fps float64
 profiles []string // nil means unrestricted; an empty intersection is a refusal
}

// Polyfin playback/convert.go: AppCaps.h264Profile. x264 writes
// Baseline as Constrained Baseline; its output is a subset of Baseline.
// Do not treat unconstrained Baseline as Constrained Baseline.
var h264ProfileOptions=[]struct{encoder,label string}{
 {"high","High"},{"main","Main"},{"baseline","Constrained Baseline"},
}
func h264ProfileMatches(actual,wanted string)bool{
 normalize:=func(s string)string{return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s))," ","")}
 a,w:=normalize(actual),normalize(wanted)
 return a==w||a=="constrainedbaseline"&&w=="baseline"
}
func(c videoAppCaps) preferredProfile()(encoder,label string){
 for _,choice:=range h264ProfileOptions{
  if c.profiles==nil{return choice.encoder,choice.label}
  for _,allowed:=range c.profiles{if choice.encoder==allowed{return choice.encoder,choice.label}}
 }
 return "",""
}

// Apply the frame, bitrate, frame rate, H.264 profile and level subset of
// Polyfin's AppCaps.apply. Keep the final full condition validation;
// never invent an accepted profile or relax a required restriction.
func(c *videoAppCaps) apply(cs []condition){
 for _,cond:=range cs{
  if strings.EqualFold(cond.Property,"VideoProfile")&&(cond.Condition=="Equals"||cond.Condition=="EqualsAny"){
   allowed:=make([]string,0,len(h264ProfileOptions))
   choices:=[]string{string(cond.Value)}
   if cond.Condition=="EqualsAny"{choices=strings.Split(string(cond.Value),"|")}
   for _,option:=range h264ProfileOptions{
    prior:=c.profiles==nil
    for _,profile:=range c.profiles{if profile==option.encoder{prior=true}}
    if !prior{continue}
    for _,choice:=range choices{
     if h264ProfileMatches(option.label,choice){allowed=append(allowed,option.encoder);break}
    }
   }
   c.profiles=allowed
   continue
  }
  if cond.Condition!="LessThanEqual"&&cond.Condition!="Equals"{continue}
  if strings.EqualFold(cond.Property,"VideoFramerate"){
   rate,e:=strconv.ParseFloat(strings.TrimSpace(string(cond.Value)),64)
   if e==nil&&rate>0&&rate<=240&&(c.fps==0||rate<c.fps){c.fps=rate}
   continue
  }
  n,e:=strconv.ParseInt(strings.TrimSpace(string(cond.Value)),10,64)
  if e!=nil||n<=0{continue}
  switch strings.ToLower(cond.Property){
  case "width","videowidth":
   if n<=math.MaxInt32&&(c.width==0||n<int64(c.width)){c.width=int(n)}
  case "height","videoheight":
   if n<=math.MaxInt32&&(c.height==0||n<int64(c.height)){c.height=int(n)}
  case "videobitrate":
   if c.bitrate==0||n<c.bitrate{c.bitrate=n}
  case "videolevel":
   if n<=math.MaxInt32{
    if c.maxLevel==0||n<int64(c.maxLevel){c.maxLevel=int(n)}
    if cond.Condition=="Equals"{c.minLevel=max(c.minLevel,int(n))}
   }
  }
 }
}
// As in Polyfin decider.appCaps, obtain applicable codec restrictions
// using the analyzed source, then add the selected transcoding and
// container frame limits. No change to the final profile validator.
func h264AppCaps(p *deviceProfile,pr transcodeProfile,v,a probeStream,overall int64,output string)videoAppCaps{
 var caps videoAppCaps
 for _,profile:=range p.CodecProfiles{
  if !strings.EqualFold(profile.Type,"Video")||!csvAllows(profile.Codec,"h264")||!containerAllows(profile.Container,output)||profile.SubContainer!=""{continue}
  if ok,known:=conditions(profile.ApplyConditions,v,a,overall);ok&&known{caps.apply(profile.Conditions)}
 }
 for _,profile:=range p.ContainerProfiles{
  if strings.EqualFold(profile.Type,"Video")&&containerAllows(profile.Container,output){caps.apply(profile.Conditions)}
 }
 caps.apply(pr.Conditions)
 return caps
}
// Original AppCaps.fit: preserve shape, round down to even dimensions
// and never upscale. Round the scaled dimensions as Jellyfin does.
func(c videoAppCaps) fit(width,height int)(int,int){
 scale:=1.0
 if c.width>0&&width>c.width{scale=float64(c.width)/float64(width)}
 if c.height>0&&height>c.height{scale=min(scale,float64(c.height)/float64(height))}
 if scale>=1{return width/2*2,height/2*2}
 w,h:=int(math.Round(float64(width)*scale)),int(math.Round(float64(height)*scale))
 if c.width>0{w=min(w,c.width)}
 if c.height>0{h=min(h,c.height)}
 return w/2*2,h/2*2
}

// Select a single rendition at the tallest original rung allowed by
// the video bitrate. When the app caps the source between two rungs,
// use its exact frame if there is enough bitrate. Always respect the
// CPU frame cap as well; do not advertise an adaptive ladder here.
func videoConversionSize(width,height,serverHeight int,app videoAppCaps,limit int64)(int,int){
 heightCap:=serverHeight
 _,appHeight:=app.fit(width,height)
 exact:=appHeight>0&&appHeight<height&&appHeight<=heightCap
 if exact{heightCap=appHeight}
 rung,first:=360,true
 for _,r:=range cpuVideoRungs{
  if r.height>heightCap{continue}
  if limit<=0||limit>=r.least{rung=r.height;break}
  first=false
 }
 if exact&&(first||rung>heightCap){
  w,h:=app.fit(width,height)
  return (videoAppCaps{width:(serverHeight*16+8)/9,height:serverHeight}).fit(w,h)
 }
 w,h:=videoConversionFrame(rung,width,height)
 return app.fit(w,h)
}

// Polyfin frame(): fit the full picture in a 16:9 rung without
// upscaling. The initial CPU tone-mapping rung is 720p.
func videoConversionFrame(rung,width,height int)(int,int){
 h,w:=rung,(rung*16+8)/9
 if float64(width)*float64(h)>float64(w)*float64(height){
  w=min(w,width);h=int(float64(height)*float64(w)/float64(width))
 }else{
  h=min(h,height);w=int(float64(width)*float64(h)/float64(height))
 }
 return w/2*2,h/2*2
}

// Original taggedColors whitelist. Never interpolate raw metadata.
func videoColorTags(s probeStream)string{
 var tags []string
 for _,c:=range []struct{key,value,allowed string}{
  {"range",s.ColorRange,"tv,pc"},
  {"colorspace",s.ColorSpace,"bt709,fcc,bt470bg,smpte170m,smpte240m,bt2020nc,bt2020c"},
  {"color_trc",s.Transfer,"bt709,bt470m,bt470bg,smpte170m,smpte240m,linear,iec61966-2-1,bt2020-10,bt2020-12,smpte2084,arib-std-b67"},
  {"color_primaries",s.ColorPrimaries,"bt709,bt470m,bt470bg,smpte170m,smpte240m,film,bt2020"},
 }{
  for _,name:=range strings.Split(c.allowed,","){if c.value==name{tags=append(tags,c.key+"="+name);break}}
 }
 if len(tags)==0{return ""}
 return "setparams="+strings.Join(tags,":")
}

// Original software rungs, source-size and bit-depth compensation.
func videoConversionBitrate(s probeStream,width,height int)int64{
 source:=positive(s.BitRate)
 if source==0{
  usual:=int64(10000000)
  for _,r:=range cpuVideoRungs{
   if width<=(r.height*16+8)/9&&height<=r.height{usual=r.usual}
  }
  return usual
 }
 bitrate:=float64(source)*min(float64(width)*float64(height)/(float64(s.Width)*float64(s.Height)),1)
 switch{
 case bitrate<=2000000:bitrate=math.RoundToEven(bitrate*2.5)
 case bitrate<=3000000:bitrate*=2
 }
 if bitDepth(s)==0||bitDepth(s)>8{
  factor:=1.05
  switch{case source<=4000000:factor=1.5;case source<=8000000:factor=1.2;case source<=12000000:factor=1.1}
  bitrate=math.RoundToEven(bitrate*factor)
 }
 factor:=1.0
 switch strings.ToLower(s.Codec){
 case "hevc","h265","vp9":factor=1/0.6
 case "av1":factor=2
 }
 switch{
 case bitrate<=500000:factor=max(factor,4)
 case bitrate<=1000000:factor=max(factor,3)
 case bitrate<=2000000:factor=max(factor,2.5)
 case bitrate<=3000000:factor=max(factor,2)
 case bitrate>=30000000:factor=1
 }
 // The highest H.264 level in the original table bounds the usable rate;
 // clamp before converting float64 to int64 even for malformed metadata.
 return max(int64(300000),int64(math.Min(math.RoundToEven(bitrate*factor),600000000)))
}

// Polyfin playback/convert.go: H.264 levels and VideoConversion.codecLevel.
// Main/Baseline use factor 1000, High 1250. The usual minimum is 4.1
// (4.2 above 30 fps); lower levels are used only for a capped device.
type h264Level struct{level int;frame,second,rate,buffer int64}
var h264Levels=[]h264Level{
 {30,1620,40500,10000,10000},{31,3600,108000,14000,14000},
 {32,5120,216000,20000,20000},{40,8192,245760,20000,25000},
 {41,8192,245760,50000,62500},{42,8704,522240,50000,62500},
 {50,22080,589824,135000,135000},{51,36864,983040,240000,240000},
 {52,36864,2073600,240000,240000},{61,139264,8355840,480000,480000},
}
func h264LevelFor(width,height int,fps float64,peak,factor int64,app videoAppCaps)(h264Level,bool){
 frames:=int64((width+15)/16)*int64((height+15)/16)
 least:=41;if fps>30{least=42}
 if app.maxLevel>0&&app.maxLevel<least{least=0}
 least=max(least,app.minLevel)
 var top h264Level
 for _,l:=range h264Levels{
  if l.level<least||app.maxLevel>0&&l.level>app.maxLevel||frames>l.frame||float64(frames)*fps>float64(l.second){continue}
  top=l
  if peak<=l.rate*factor{break}
 }
 return top,top.level>0
}

// Prefer the largest permitted frame and original cadence, reducing
// frame rate only under a device cap (Polyfin encodedRate/PinRate).
// If the resulting frame cannot fit the app's level, descend the
// original CPU rungs. Do not advertise a level that cannot hold it.
func newVideoEncoding(v,a probeStream,cap int64,caps videoConversionCaps,app videoAppCaps)(*videoEncoding,probeStream,int64,bool){
 sourceFPS:=v.sourceFrameRate()
 if !caps.h264||v.Codec==""||v.Width<=0||v.Height<=0||sourceFPS<=0||v.dolbyVision(){return nil,v,0,false}
 fps:=sourceFPS
 if app.fps>0{fps=min(fps,app.fps)}
 if fps<sourceFPS&&!caps.fpsFilter{return nil,v,0,false}
 // One frame must fit the first two-second HLS interval. Refuse an
 // impossible cadence instead of making a fictitious segment boundary.
 if fps<1.0/2.0{return nil,v,0,false}
 deinterlace,autoDeinterlace:=false,false
 switch v.FieldOrder{
 case "progressive":
 case "tt","bb","tb","bt":if !caps.deinterlace{return nil,v,0,false};deinterlace=true
 case "","unknown":
  // HEVC carried by MPEG-TS may omit stream-level field_order even
  // with a valid picture cadence. Preserve the unknown input metadata;
  // use the decoded frame's interlace flag rather than reject the
  // entire stream or guess that its video is progressive.
  if !caps.deinterlace{return nil,v,0,false}
  deinterlace,autoDeinterlace=true,true
 default:return nil,v,0,false
 }
 hdr:=v.Transfer=="smpte2084"||v.Transfer=="arib-std-b67"
 serverHeight:=1080
 tags:=videoColorTags(v)
 if hdr{
  // CPU tone mapping requires a known base-layer color description.
  // Dolby Vision is not converted here.
  if !caps.toneMap||!caps.setParams||v.ColorPrimaries!="bt2020"||(v.ColorSpace!="bt2020nc"&&v.ColorSpace!="bt2020c")||(v.ColorRange!="tv"&&v.ColorRange!="pc")||bitDepth(v)!=10||v.Pixel!="yuv420p10le"{return nil,v,0,false}
  serverHeight=720
 }else{
  if bitDepth(v)!=8||(v.Pixel!="yuv420p"&&v.Pixel!="yuvj420p"){return nil,v,0,false}
  if v.Transfer!=""&&v.Transfer!="unknown"&&v.Transfer!="unspecified"&&rangeType(v)!="SDR"{return nil,v,0,false}
  if tags!=""&&!caps.setParams{return nil,v,0,false}
 }
 audioRate:=positive(a.BitRate)
 videoLimit:=int64(0)
 if cap>0{
  if audioRate<=0||audioRate>=cap||cap-audioRate<300000{return nil,v,0,false}
  videoLimit=cap-audioRate
 }
 if app.bitrate>0&&(videoLimit==0||app.bitrate<videoLimit){videoLimit=app.bitrate}
 if videoLimit>0&&videoLimit<300000{return nil,v,0,false}
 profile,label:=app.preferredProfile()
 if profile==""{return nil,v,0,false}
 factor:=int64(1000);if profile=="high"{factor=1250}
 width,height:=videoConversionSize(v.Width,v.Height,serverHeight,app,videoLimit)
 if width<=0||height<=0{return nil,v,0,false}
 rates:=func(w,h int)(int64,int64){
  bitrate:=videoConversionBitrate(v,w,h)
  if videoLimit>0{bitrate=min(bitrate,videoLimit)}
  peak:=bitrate*3/2
  if videoLimit>0{peak=min(peak,videoLimit)}
  return bitrate,peak
 }
 bitrate,peak:=rates(width,height)
 l,ok:=h264LevelFor(width,height,fps,peak,factor,app)
 if !ok{
  for _,r:=range cpuVideoRungs{
   w,h:=videoConversionFrame(r.height,v.Width,v.Height)
   w,h=app.fit(w,h)
   if w<=0||h<=0||w>width||h>height||w==width&&h==height{continue}
   candidateRate,candidatePeak:=rates(w,h)
   if candidate,fit:=h264LevelFor(w,h,fps,candidatePeak,factor,app);fit{
    width,height=w,h;bitrate,peak=candidateRate,candidatePeak;l,ok=candidate,true
    break
   }
  }
 }
 if !ok{return nil,v,0,false}
 rate:=min(peak,l.rate*factor)
 enc:=&videoEncoding{width:width,height:height,level:l.level,profile:profile,bitrate:min(bitrate,rate),peak:rate,buffer:min(bitrate*2,l.buffer*factor),fps:fps,rateReduced:fps<sourceFPS,toneMap:hdr,deinterlace:deinterlace,autoDeinterlace:autoDeinterlace,colorTags:tags}
 v.Codec="h264";v.Profile=label;v.Level=l.level;v.Pixel="yuv420p";v.Bits="8";v.IsAVC="false";v.BitRate=strconv.FormatInt(rate,10)
 v.Width,v.Height=width,height;v.FieldOrder="progressive";v.SideData=nil
 // The planned output cadence, not the input's, must satisfy the
 // final profile check and level's macroblocks-per-second budget.
 v.FPS=strconv.FormatFloat(fps,'f',-1,64)+"/1";v.RealFPS=v.FPS
 if hdr{v.Transfer="bt709";v.ColorPrimaries="bt709";v.ColorSpace="bt709";v.ColorRange="tv"}
 overall:=int64(0);if audioRate>0&&audioRate<=math.MaxInt64-rate{overall=rate+audioRate}
 return enc,v,overall,true
}

// CPU subset of original convert(), deinterlacer() and tags(). YADIF
// outputs one frame per frame, keeping the source cadence.
func(e *videoEncoding) filters()string{
 var filters []string
 if e.deinterlace{
  filter:="yadif"
  if e.autoDeinterlace{filter="yadif=deint=interlaced"}
  filters=append(filters,filter)
 }
 // With a lowered rate, resample decoded frames on their source clock
 // before encoding. FFmpeg's output -r alone may pad a finite job:
 // the 24 -> 12 fps MP4/MKV tail in CI #46852647719 held 26 instead
 // of 24 frames. Keep -r to pin the encoder's negotiated time base,
 // but feed it already resampled frames. No change for unchanged FPS.
 if e.rateReduced{filters=append(filters,"fps=fps="+strconv.FormatFloat(e.fps,'f',-1,64))}
 // Apply verified source color tags before zscale, including metadata
 // held only in the container; preserve SDR source tags otherwise.
 if e.toneMap&&e.colorTags!=""{filters=append(filters,e.colorTags)}
 filters=append(filters,"scale=w="+strconv.Itoa(e.width)+":h="+strconv.Itoa(e.height))
 if e.toneMap{filters=append(filters,"zscale=t=linear:npl=100","format=gbrpf32le","zscale=p=bt709","tonemap=tonemap=hable:desat=0","zscale=t=bt709:m=bt709:r=tv")}
 filters=append(filters,"format=yuv420p")
 if !e.toneMap&&e.colorTags!=""{filters=append(filters,e.colorTags)}
 return strings.Join(filters,",")
}

func(e *videoEncoding) frameDuration()time.Duration{return time.Duration(float64(time.Second)/e.fps)}
func(e *videoEncoding) keyframeLead()time.Duration{return time.Duration(0.4*float64(e.frameDuration()))}
// Polyfin VideoEncoding.skip: leave the first decoded frame when seeking,
// then skip to the target, so copied audio can remain on its source clock.
// The splitter discards the preceding GOP; when reading from zero no
// early frame is kept.
func(e *videoEncoding) skip(p *vodPlan,n int,from time.Duration)string{
 if n==0||!p.grid{return ""}
 first:="";if from>0{first="eq(n\\,0)+"}
 at:=p.starts[n]-e.keyframeLead()-e.frameDuration()
 return "select="+first+"gte(t\\,"+strconv.FormatFloat(max(at.Seconds(),0),'f',4,64)+"),"
}

// Original shiftedArgs/encoderArgs: force the planned keyframes a
// fraction of a frame early, disable scene cuts and pin the source rate.
// The one-segment RAM job needs only this segment's start and end.
func(e *videoEncoding) args(p *vodPlan,n int,from time.Duration,burn *videoBurn,lookAhead bool)[]string{
 seconds:=func(at time.Duration)string{return strconv.FormatFloat(max((at-e.keyframeLead()).Seconds(),0),'f',4,64)}
 keys:=seconds(p.starts[n])
 if n+1<len(p.starts){keys+=","+seconds(p.end(n))}
 if lookAhead&&n+2<len(p.starts){keys+=","+seconds(p.end(n+1))}
 return e.encoderArgs(keys,e.skip(p,n,from),burn)
}

// The original live.go runArgs forces a keyframe on each 3-second cut.
// A live stream does not use a VOD grid, a seek or a finite keyframe list.
func(e *videoEncoding) liveArgs()[]string{
 return e.encoderArgs("expr:gte(t,n_forced*"+strconv.Itoa(liveEncodeSegment)+")","",nil)
}
// A single optional filter graph, for the indexed SUP input, indexed text
// in the private listener, or an embedded picture stream in input zero.
type videoBurn struct{video int;stream *int;textURL string}

// Polyfin v0.100.1 hls/manager.go VideoEncoding.burnGraph, CPU branch.
// The fps on an embedded picture stream discards repeated sub2video
// frames before scaling. The separate SUP input needs no such filter.
func(e *videoEncoding) burnGraph(burn *videoBurn,skip string)string{
 video:="[0:"+strconv.Itoa(burn.video)+"]"+skip+e.filters()
 if burn.textURL!=""{
  // URL comes only from rangeProbe.setBurnText.
  address:=strings.ReplaceAll(burn.textURL,":","\\:")
  return video+",subtitles=filename='"+address+"'[video]"
 }
 picture:="[1:0]"
 if burn.stream!=nil{
  picture="[0:"+strconv.Itoa(*burn.stream)+"]fps="+strconv.FormatFloat(e.fps,'f',-1,64)+","
 }
 return video+"[converted];"+picture+"scale="+strconv.Itoa(e.width)+":-2[subtitle];"+
  "[converted][subtitle]overlay=x=0:y=main_h-overlay_h:eof_action=pass[video]"
}
func(e *videoEncoding) encoderArgs(keys,skip string,burn *videoBurn)[]string{
 level:=strconv.Itoa(e.level/10);if e.level%10!=0{level+="."+strconv.Itoa(e.level%10)}
 profile:=e.profile;if profile==""{profile="high"}
 args:=[]string{"-c:v","libx264","-b:v",strconv.FormatInt(e.bitrate,10),"-maxrate",strconv.FormatInt(e.peak,10),"-bufsize",strconv.FormatInt(e.buffer,10),"-force_key_frames",keys}
 if burn!=nil{args=append(args,"-filter_complex",e.burnGraph(burn,skip))}else{args=append(args,"-vf",skip+e.filters())}
 return append(args,"-r",strconv.FormatFloat(e.fps,'f',-1,64),"-preset","veryfast","-sc_threshold","0","-profile:v",profile,"-level:v",level)
}
