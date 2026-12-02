// H.264 software encoding for indexed VOD, adapted from Polyfin v0.100.1
// internal/playback/convert.go and internal/hls/manager.go (MIT;
// third_party/polyfin/LICENSE). No HDR, interlace, grid seek or quality
// ladder is advertised by this first, same-resolution SDR subset.
package bridge

import (
 "math"
 "strconv"
 "strings"
 "time"
)

type vodVideoEncoding struct{
 width,height,level int
 bitrate,peak,buffer int64
 fps float64
}

// The original software rungs and source bitrate compensation, specialized
// to unchanged 8-bit dimensions and H.264 output. Retain the source's
// resolution when it fits the 1080p software frame; do not silently resize.
func vodConversionBitrate(s probeStream)int64{
 source:=positive(s.BitRate)
 if source==0{
  usual:=int64(10000000)
  for _,r:=range []struct{height int;usual int64}{{1080,10000000},{720,5000000},{540,3000000},{480,2000000},{360,1000000}}{
   if s.Width<=(r.height*16+8)/9&&s.Height<=r.height{usual=r.usual}
  }
  return usual
 }
 bitrate:=float64(source)
 switch{
 case bitrate<=2000000:bitrate=math.RoundToEven(bitrate*2.5)
 case bitrate<=3000000:bitrate*=2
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
func newVODVideoEncoding(v,a probeStream,cap int64)(*vodVideoEncoding,probeStream,int64,bool){
 fps:=frameRate(v.FPS)
 if v.Codec==""||v.Width<=0||v.Height<=0||v.Width>1920||v.Height>1080||v.Width%2!=0||v.Height%2!=0||!(fps>0&&fps<=240)||v.FieldOrder!="progressive"||bitDepth(v)!=8||(v.Pixel!="yuv420p"&&v.Pixel!="yuvj420p"){return nil,v,0,false}
 if v.Transfer!=""&&v.Transfer!="unknown"&&v.Transfer!="unspecified"&&rangeType(v)!="SDR"{return nil,v,0,false}
 audioRate:=positive(a.BitRate)
 bitrate:=vodConversionBitrate(v)
 peak:=bitrate*3/2
 if cap>0{
  if audioRate<=0||audioRate>=cap||cap-audioRate<300000{return nil,v,0,false}
  bitrate=min(bitrate,cap-audioRate)
  peak=min(bitrate*3/2,cap-audioRate)
 }
 frames:=int64((v.Width+15)/16)*int64((v.Height+15)/16)
 least:=41;if fps>30{least=42}
 for _,l:=range []struct{level int;frame,second,rate,buffer int64}{
  {41,8192,245760,50000,62500},{42,8704,522240,50000,62500},
  {50,22080,589824,135000,135000},{51,36864,983040,240000,240000},
  {52,36864,2073600,240000,240000},{61,139264,8355840,480000,480000},
 }{
  if l.level<least||frames>l.frame||float64(frames)*fps>float64(l.second){continue}
  if peak>l.rate*1250&&l.level!=61{continue}
  rate:=min(peak,l.rate*1250)
  enc:=&vodVideoEncoding{width:v.Width,height:v.Height,level:l.level,bitrate:min(bitrate,rate),peak:rate,buffer:min(bitrate*2,l.buffer*1250),fps:fps}
  v.Codec="h264";v.Profile="High";v.Level=l.level;v.Pixel="yuv420p";v.Bits="8";v.IsAVC="false";v.BitRate=strconv.FormatInt(rate,10)
  overall:=int64(0);if audioRate>0&&audioRate<=math.MaxInt64-rate{overall=rate+audioRate}
  return enc,v,overall,true
 }
 return nil,v,0,false
}

func(e *vodVideoEncoding) keyframeLead()time.Duration{return time.Duration(0.4*float64(time.Second)/e.fps)}

// Original shiftedArgs/encoderArgs: force the planned keyframes a
// fraction of a frame early, disable scene cuts and pin the source rate.
// The one-segment RAM job needs only this segment's start and end.
func(e *vodVideoEncoding) args(p *indexedVODPlan,n int)[]string{
 seconds:=func(at time.Duration)string{return strconv.FormatFloat(max((at-e.keyframeLead()).Seconds(),0),'f',4,64)}
 keys:=seconds(p.starts[n])
 if n+1<len(p.starts){keys+=","+seconds(p.end(n))}
 level:=strconv.Itoa(e.level/10);if e.level%10!=0{level+="."+strconv.Itoa(e.level%10)}
 return []string{"-c:v","libx264","-b:v",strconv.FormatInt(e.bitrate,10),"-maxrate",strconv.FormatInt(e.peak,10),"-bufsize",strconv.FormatInt(e.buffer,10),"-force_key_frames",keys,
  "-vf","scale="+strconv.Itoa(e.width)+":"+strconv.Itoa(e.height)+",format=yuv420p","-r",strconv.FormatFloat(e.fps,'f',-1,64),"-preset","veryfast","-sc_threshold","0","-profile:v","high","-level:v",level}
}
