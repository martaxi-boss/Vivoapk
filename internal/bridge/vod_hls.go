// Finite HLS subtitle renditions, adapted from Polyfin v0.100.1
// internal/hls/{playlist,subtitles}.go and internal/jellyfin/hls.go.
// MIT, third_party/polyfin/LICENSE. Reuses the verified indexed text cache
// and finite A/V plan; single-variant master can also describe live A/V.
// No adaptive ladder, live subtitles or source fill.
package bridge

import(
 "context"
 "fmt"
 "io"
 "math"
 "net/http"
 "strconv"
 "strings"
 "time"
)
type hlsVariant struct{
 bandwidth,average int64
 width,height int
 fps float64
 videoRange string
}
func(s *subtitleSet) hasHLS()bool{
 if s==nil{return false}
 for _,o:=range s.offers{if o.method=="Hls"{return true}}
 return false
}
// Polyfin playback/remux.go variant: analyzed source bitrate (or size /
// duration), encoded video peak and average plus the selected audio.
func vodHLSVariant(a *analysis,plan remuxPlan,p *vodPlan)(hlsVariant,bool){
 var v,au probeStream
 for _,st:=range a.Streams{
  if st.Index==plan.video&&st.Type=="video"{v=st}
  if st.Index==plan.audio&&st.Type=="audio"{au=st}
 }
 rate:=positive(a.Format.BitRate)
 if rate<=0&&a.fileSize>0&&p!=nil&&p.duration>0{
  estimate:=float64(a.fileSize)*8/p.duration.Seconds()
  if estimate>0&&estimate<float64(math.MaxInt64/2){rate=int64(estimate)}
 }
 result:=hlsVariant{bandwidth:rate,average:rate,width:v.Width,height:v.Height,fps:v.sourceFrameRate()}
 switch rangeType(v){case "HDR10","DOVIWithHDR10":result.videoRange="PQ";case "HLG","DOVIWithHLG":result.videoRange="HLG";case "SDR","DOVIWithSDR":result.videoRange="SDR"}
 audio:=positive(au.BitRate)
 if plan.convertAudio{audio=plan.audioBitrate}else if audio<=0{audio=audioBitrateFor(plan.channels,0)}
 if plan.encode!=nil{
  e:=plan.encode
  if e.peak<=0||audio<0||audio>math.MaxInt64-e.peak{return hlsVariant{},false}
  result=hlsVariant{bandwidth:e.peak+audio,average:e.bitrate+audio,width:e.width,height:e.height,fps:e.fps,videoRange:"SDR"}
 }else if plan.convertAudio{
  if rate<=0||audio<0||audio>math.MaxInt64-rate{return hlsVariant{},false}
  result.bandwidth+=audio;result.average+=audio
 }
 return result,result.bandwidth>0&&result.width>0&&result.height>0
}
type vodHLSRoute struct{master bool;index,segment int}
func parseVODHLSRoute(parts []string)(*vodHLSRoute,bool){
 if len(parts)==3&&strings.EqualFold(parts[2],"master.m3u8"){return &vodHLSRoute{master:true},true}
 if len(parts)!=5||!strings.EqualFold(parts[2],"hls1"){return nil,false}
 raw,ok:=strings.CutPrefix(strings.ToLower(parts[3]),"subtitles")
 if !ok{return nil,false}
 index,e:=strconv.Atoi(raw);if e!=nil||index<0||strconv.Itoa(index)!=raw{return nil,false}
 if strings.EqualFold(parts[4],"main.m3u8"){return &vodHLSRoute{index:index,segment:-1},true}
 raw,ok=strings.CutSuffix(strings.ToLower(parts[4]),".vtt")
 if !ok{return nil,false}
 n,e:=strconv.Atoi(raw);if e!=nil||n<0||strconv.Itoa(n)!=raw{return nil,false}
 return &vodHLSRoute{index:index,segment:n},true
}
func(r *vodHLSRoute) valid(g *playGrant)bool{
 if r.master{return g.meta.master!=nil||g.meta.vod!=nil&&g.meta.subtitles.hasHLS()}
 if g.meta.vod==nil||!g.meta.subtitles.hasHLS(){return false}
 o,ok:=g.meta.subtitles.offer(r.index)
 return ok&&o.method=="Hls"&&r.segment>=-1&&r.segment<len(g.meta.vod.starts)
}
func vodHLSURL(g *playGrant,tail string)string{
 return "/Videos/"+g.item+"/"+tail+"?PlaySessionId="+g.id
}
func renditionURL(g *playGrant,index int,file string)string{
 return vodHLSURL(g,"hls1/subtitles"+strconv.Itoa(index)+"/"+file)
}
// Polyfin writeRenditions: HLS quoted strings cannot contain quote or
// line breaks. Also remove controls before deriving unique track names.
func hlsQuoted(raw string)string{
 raw=strings.Map(func(r rune)rune{if r=='"'{return '\''};if r<32||r==127{return ' '};return r},raw)
 return "\""+raw+"\""
}
func hlsYes(b bool)string{if b{return "YES"};return "NO"}

// Only the code/tag subset of the original languages.go table.
var hlsLanguageTags=map[string]string{
 "aar":"aa","abk":"ab","afr":"af","aka":"ak","alb":"sq","amh":"am","ara":"ar","arg":"an",
 "arm":"hy","asm":"as","ava":"av","ave":"ae","aym":"ay","aze":"az","bak":"ba","bam":"bm",
 "baq":"eu","bel":"be","ben":"bn","bih":"bh","bis":"bi","bod":"bo","bos":"bs","bre":"br",
 "bul":"bg","bur":"my","cat":"ca","ces":"cs","cha":"ch","che":"ce","chi":"zh","chu":"cu",
 "chv":"cv","cor":"kw","cos":"co","cre":"cr","cym":"cy","cze":"cs","dan":"da","deu":"de",
 "div":"dv","dut":"nl","dzo":"dz","ell":"el","eng":"en","epo":"eo","est":"et","eus":"eu",
 "ewe":"ee","fao":"fo","fas":"fa","fij":"fj","fin":"fi","fra":"fr","frc":"fr-ca","fre":"fr",
 "fry":"fy","ful":"ff","geo":"ka","ger":"de","gla":"gd","gle":"ga","glg":"gl","glv":"gv",
 "gre":"el","grn":"gn","guj":"gu","hat":"ht","hau":"ha","heb":"he","her":"hz","hin":"hi",
 "hmo":"ho","hrv":"hr","hun":"hu","hye":"hy","ibo":"ig","ice":"is","ido":"io","iii":"ii",
 "iku":"iu","ile":"ie","ina":"ia","ind":"id","ipk":"ik","isl":"is","ita":"it","jav":"jv",
 "jpn":"ja","kal":"kl","kan":"kn","kas":"ks","kat":"ka","kau":"kr","kaz":"kk","khm":"km",
 "kik":"ki","kin":"rw","kir":"ky","kom":"kv","kon":"kg","kor":"ko","kua":"kj","kur":"ku",
 "lao":"lo","lat":"la","lav":"lv","lim":"li","lin":"ln","lit":"lt","ltz":"lb","lub":"lu",
 "lug":"lg","mac":"mk","mah":"mh","mal":"ml","mao":"mi","mar":"mr","may":"ms","mkd":"mk",
 "mlg":"mg","mlt":"mt","mon":"mn","mri":"mi","msa":"ms","mya":"my","nau":"na","nav":"nv",
 "nbl":"nr","nde":"nd","ndo":"ng","nep":"ne","nld":"nl","nno":"nn","nob":"nb","nor":"no",
 "nya":"ny","oci":"oc","oji":"oj","ori":"or","orm":"om","oss":"os","pan":"pa","per":"fa",
 "pli":"pi","pol":"pl","por":"pt","pus":"ps","que":"qu","roh":"rm","ron":"ro","rum":"ro",
 "run":"rn","rus":"ru","sag":"sg","san":"sa","sin":"si","slk":"sk","slo":"sk","slv":"sl",
 "sme":"se","smo":"sm","sna":"sn","snd":"sd","som":"so","sot":"st","spa":"es","sqi":"sq",
 "srd":"sc","srp":"sr","ssw":"ss","sun":"su","swa":"sw","swe":"sv","tah":"ty","tam":"ta",
 "tat":"tt","tel":"te","tgk":"tg","tgl":"tl","tha":"th","tib":"bo","tir":"ti","ton":"to",
 "tsn":"tn","tso":"ts","tuk":"tk","tur":"tr","twi":"tw","uig":"ug","ukr":"uk","urd":"ur",
 "uzb":"uz","ven":"ve","vie":"vi","vol":"vo","wel":"cy","wln":"wa","wol":"wo","xho":"xh",
 "yid":"yi","yor":"yo","zha":"za","zho":"zh","zul":"zu",
}
func hlsLanguage(raw string)string{
 raw=strings.ToLower(strings.ReplaceAll(raw,"_","-"))
 if tag:=hlsLanguageTags[raw];tag!=""{return tag}
 parts:=strings.Split(raw,"-")
 if len(parts)==0||len(parts[0])<2||len(parts[0])>3{return ""}
 for i,part:=range parts{
  if len(part)==0||len(part)>8{return ""}
  for _,c:=range part{if !(c>='a'&&c<='z'||i>0&&c>='0'&&c<='9'){return ""}}
 }
 return raw
}
// One negotiated quality, no fabricated RFC6381 codec list. Like the
// upstream WriteMaster, omit CODECS when not all entries are known.
func writeVODMaster(w io.Writer,g *playGrant)error{
 s:=g.meta.subtitles
 var offers []subtitleOffer
 var v hlsVariant
 shown:=-1
 hasSubs:=s.hasHLS()
 if hasSubs{offers=s.offers;v=s.variant;shown=s.shown}else if g.meta.master!=nil{v=*g.meta.master}else{return errMediaFormat}
 var b strings.Builder
 b.WriteString("#EXTM3U\n")
 seen:=map[string]bool{}
 for _,o:=range offers{
  if o.method!="Hls"{continue}
  name:=subtitleDisplayTitle(o);if name==""{name="Subtitle "+strconv.Itoa(o.index)}
  quoted:=hlsQuoted(name)
  for n:=2;seen[quoted];n++{quoted=hlsQuoted(name+" "+strconv.Itoa(n))}
  seen[quoted]=true
  selected:=o.index==shown
  attrs:=[]string{"TYPE=SUBTITLES",`GROUP-ID="subs"`,"NAME="+quoted}
  if lang:=hlsLanguage(o.language);lang!=""{attrs=append(attrs,"LANGUAGE="+hlsQuoted(lang))}
  attrs=append(attrs,"DEFAULT="+hlsYes(selected),"AUTOSELECT="+hlsYes(selected||o.forced),"FORCED="+hlsYes(o.forced),"URI="+hlsQuoted(renditionURL(g,o.index,"main.m3u8")))
  b.WriteString("#EXT-X-MEDIA:"+strings.Join(attrs,",")+"\n")
 }
 attrs:=[]string{"BANDWIDTH="+strconv.FormatInt(v.bandwidth,10),"AVERAGE-BANDWIDTH="+strconv.FormatInt(v.average,10)}
 if v.videoRange!=""{attrs=append(attrs,"VIDEO-RANGE="+v.videoRange)}
 if v.width>0&&v.height>0{attrs=append(attrs,fmt.Sprintf("RESOLUTION=%dx%d",v.width,v.height))}
 if v.fps>0{attrs=append(attrs,"FRAME-RATE="+strconv.FormatFloat(v.fps,'f',3,64))}
 if hasSubs{attrs=append(attrs,`SUBTITLES="subs"`)}
 fmt.Fprintf(&b,"#EXT-X-STREAM-INF:%s\n%s\n",strings.Join(attrs,","),vodHLSURL(g,"stream.m3u8"))
 _,e:=io.WriteString(w,b.String());return e
}
// Original WriteSubtitlePlaylist: exactly the same cuts as the video.
// Stream the list as the existing video handler does, not a second cache.
func writeVODSubtitlePlaylist(ctx context.Context,w io.Writer,g *playGrant,index int)error{
 p:=g.meta.vod
 if _,e:=fmt.Fprintf(w,"#EXTM3U\n#EXT-X-PLAYLIST-TYPE:VOD\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:%d\n#EXT-X-MEDIA-SEQUENCE:0\n",p.target());e!=nil{return e}
 for n,start:=range p.starts{
  if e:=ctx.Err();e!=nil{return e}
  if _,e:=fmt.Fprintf(w,"#EXTINF:%.6f,\n%s\n",(p.end(n)-start).Seconds(),renditionURL(g,index,strconv.Itoa(n)+".vtt"));e!=nil{return e}
 }
 _,e:=io.WriteString(w,"#EXT-X-ENDLIST\n");return e
}
// Original SubtitleSegment: include every overlapping cue with its
// COMPLETE source times; do not clip a cue that spans a segment boundary.
// The constant MPEGTS map is the same offset for TS and fMP4 video.
func vodSubtitleSegment(cues []subtitleCue,p *vodPlan,n int)([]byte,error){
 if n<0||n>=len(p.starts){return nil,errNotFound}
 from,to:=p.starts[n],p.end(n)
 shown:=make([]subtitleCue,0,8)
 for _,cue:=range cues{if cue.end>from&&cue.start<to{shown=append(shown,cue)}}
 ticks:=int64(timestampOffset/time.Second)*90000
 return renderSubtitleCues(shown,"vtt",0,"X-TIMESTAMP-MAP=MPEGTS:"+strconv.FormatInt(ticks,10)+",LOCAL:00:00:00.000")
}
func(b *Bridge) vodHLS(ctx context.Context,w http.ResponseWriter,r *http.Request,g *playGrant,limit int,route *vodHLSRoute){
 if r.Header.Get("Range")!=""{w.WriteHeader(416);return}
 if _,present,e:=singleParam(r,"segment");e!=nil||present{w.WriteHeader(400);return}
 if !route.valid(g){w.WriteHeader(404);return}
 sandbox(w)
 if route.master||route.segment==-1{
  w.Header().Set("Content-Type","application/vnd.apple.mpegurl");w.WriteHeader(200)
  if r.Method=="HEAD"{return}
  if route.master{_=writeVODMaster(w,g)}else{_=writeVODSubtitlePlaylist(ctx,w,g,route.index)}
  return
 }
 if r.Method=="HEAD"{w.Header().Set("Content-Type",subtitleContentType("vtt"));w.WriteHeader(200);return}
 ctx,cancel:=context.WithTimeout(ctx,subtitleReadTime);defer cancel()
 _=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(subtitleReadTime+time.Second))
 o,_:=g.meta.subtitles.offer(route.index)
 if !b.budget.reserve(remuxBudget){w.WriteHeader(503);return}
 defer b.budget.release(remuxBudget)
 var data []byte
 var e error
 if o.extracted(){
  bundle,err:=b.extractedVODSegment(ctx,g,route.segment,limit)
  if err!=nil{subtitleReadFailure(w,g,err);return}
  var ok bool
  data,ok=bundle.renditions[route.index]
  if !ok{subtitleReadFailure(w,g,errMediaFormat);return}
 }else{
  track,err:=g.meta.subtitles.load(ctx,b,g,o,limit)
  if err!=nil{subtitleReadFailure(w,g,err);return}
  data,e=vodSubtitleSegment(track.cues,g.meta.vod,route.segment)
  if e!=nil{subtitleReadFailure(w,g,e);return}
 }
 if ctx.Err()!=nil{if g.ctx.Err()!=nil{w.WriteHeader(401)};return}
 w.Header().Set("Content-Type",subtitleContentType("vtt"));w.Header().Set("Content-Length",strconv.Itoa(len(data)))
 w.WriteHeader(200);_,_=w.Write(data)
}
