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
type videoConversionCaps struct{h264,toneMap,deinterlace,setParams bool}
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
 enc,filters:=list("-encoders"),list("-filters")
 return videoConversionCaps{h264:enc["libx264"]&&filters["scale"]&&filters["format"],toneMap:filters["zscale"]&&filters["tonemap"],deinterlace:filters["yadif"],setParams:filters["setparams"]}
}
type videoEncoding struct{
 width,height,level int
 bitrate,peak,buffer int64
 fps float64
 toneMap,deinterlace,autoDeinterlace bool
 colorTags string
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
  for _,r:=range []struct{height int;usual int64}{{1080,10000000},{720,5000000},{540,3000000},{480,2000000},{360,1000000}}{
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

// Original H.264 level table, High profile factor 1250, minimum 4.1
// (4.2 above 30 fps). Select a level holding the frame and peak.
func newVideoEncoding(v,a probeStream,cap int64,caps videoConversionCaps)(*videoEncoding,probeStream,int64,bool){
 fps:=frameRate(v.FPS)
 if !caps.h264||v.Codec==""||v.Width<=0||v.Height<=0||!(fps>0&&fps<=240)||v.dolbyVision(){return nil,v,0,false}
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
 width,height:=v.Width,v.Height
 tags:=videoColorTags(v)
 if hdr{
  // CPU tone mapping requires a known base-layer color description.
  // Dolby Vision is not converted here.
  if !caps.toneMap||!caps.setParams||v.ColorPrimaries!="bt2020"||(v.ColorSpace!="bt2020nc"&&v.ColorSpace!="bt2020c")||(v.ColorRange!="tv"&&v.ColorRange!="pc")||bitDepth(v)!=10||v.Pixel!="yuv420p10le"{return nil,v,0,false}
  width,height=videoConversionFrame(720,width,height)
 }else{
  if v.Width>1920||v.Height>1080||v.Width%2!=0||v.Height%2!=0||bitDepth(v)!=8||(v.Pixel!="yuv420p"&&v.Pixel!="yuvj420p"){return nil,v,0,false}
  if v.Transfer!=""&&v.Transfer!="unknown"&&v.Transfer!="unspecified"&&rangeType(v)!="SDR"{return nil,v,0,false}
  if tags!=""&&!caps.setParams{return nil,v,0,false}
 }
 if width<=0||height<=0{return nil,v,0,false}
 audioRate:=positive(a.BitRate)
 bitrate:=videoConversionBitrate(v,width,height)
 peak:=bitrate*3/2
 if cap>0{
  if audioRate<=0||audioRate>=cap||cap-audioRate<300000{return nil,v,0,false}
  bitrate=min(bitrate,cap-audioRate)
  peak=min(bitrate*3/2,cap-audioRate)
 }
 frames:=int64((width+15)/16)*int64((height+15)/16)
 least:=41;if fps>30{least=42}
 for _,l:=range []struct{level int;frame,second,rate,buffer int64}{
  {41,8192,245760,50000,62500},{42,8704,522240,50000,62500},
  {50,22080,589824,135000,135000},{51,36864,983040,240000,240000},
  {52,36864,2073600,240000,240000},{61,139264,8355840,480000,480000},
 }{
  if l.level<least||frames>l.frame||float64(frames)*fps>float64(l.second){continue}
  if peak>l.rate*1250&&l.level!=61{continue}
  rate:=min(peak,l.rate*1250)
  enc:=&videoEncoding{width:width,height:height,level:l.level,bitrate:min(bitrate,rate),peak:rate,buffer:min(bitrate*2,l.buffer*1250),fps:fps,toneMap:hdr,deinterlace:deinterlace,autoDeinterlace:autoDeinterlace,colorTags:tags}
  v.Codec="h264";v.Profile="High";v.Level=l.level;v.Pixel="yuv420p";v.Bits="8";v.IsAVC="false";v.BitRate=strconv.FormatInt(rate,10)
  v.Width,v.Height=width,height;v.FieldOrder="progressive";v.SideData=nil
  if hdr{v.Transfer="bt709";v.ColorPrimaries="bt709";v.ColorSpace="bt709";v.ColorRange="tv"}
  overall:=int64(0);if audioRate>0&&audioRate<=math.MaxInt64-rate{overall=rate+audioRate}
  return enc,v,overall,true
 }
 return nil,v,0,false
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
func(e *videoEncoding) args(p *vodPlan,n int,from time.Duration)[]string{
 seconds:=func(at time.Duration)string{return strconv.FormatFloat(max((at-e.keyframeLead()).Seconds(),0),'f',4,64)}
 keys:=seconds(p.starts[n])
 if n+1<len(p.starts){keys+=","+seconds(p.end(n))}
 return e.encoderArgs(keys,e.skip(p,n,from))
}

// The original live.go runArgs forces a keyframe on each 3-second cut.
// A live stream does not use a VOD grid, a seek or a finite keyframe list.
func(e *videoEncoding) liveArgs()[]string{
 return e.encoderArgs("expr:gte(t,n_forced*"+strconv.Itoa(liveEncodeSegment)+")","")
}
func(e *videoEncoding) encoderArgs(keys,skip string)[]string{
 level:=strconv.Itoa(e.level/10);if e.level%10!=0{level+="."+strconv.Itoa(e.level%10)}
 return []string{"-c:v","libx264","-b:v",strconv.FormatInt(e.bitrate,10),"-maxrate",strconv.FormatInt(e.peak,10),"-bufsize",strconv.FormatInt(e.buffer,10),"-force_key_frames",keys,
  "-vf",skip+e.filters(),"-r",strconv.FormatFloat(e.fps,'f',-1,64),"-preset","veryfast","-sc_threshold","0","-profile:v","high","-level:v",level}
}
