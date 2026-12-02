package bridge

import(
 "bytes"
 "context"
 "encoding/binary"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"

 "github.com/martaxi-boss/Vivoapk/internal/container"
)

func TestInBandPictureBurnGraph(t *testing.T){
 caps:=videoConversionCaps{h264:true,pgsTrackBurn:true,dvdTrackBurn:true,dvbTrackBurn:true}
 for _,codec:=range []string{"hdmv_pgs_subtitle","dvd_subtitle","dvb_subtitle"}{
  stream:=probeStream{Type:"subtitle",Codec:codec,Index:2}
  if !inBandPictureBurn(stream,caps)||inBandPictureBurn(stream,videoConversionCaps{h264:true}){t.Fatal("picture decoder gate",codec)}
  offer:=offerOf(stream,"Encode","inband")
  if offer.burnFormat()!="inband"{t.Fatal("missing picture delivery")}
  offer.method="External"
  if offer.burnFormat()!=""{t.Fatal("in-band picture exposed as file")}
 }
 if inBandPictureBurn(probeStream{Type:"subtitle",Codec:"subrip",Index:2},caps){t.Fatal("text accepted by picture graph")}
 if inBandPictureBurn(probeStream{Type:"video",Codec:"hdmv_pgs_subtitle",Index:2},caps){t.Fatal("video treated as subtitle")}
 index:=2
 e:=&videoEncoding{width:160,height:90,fps:24,level:30}
 graph:=e.burnGraph(&videoBurn{video:0,stream:&index},"")
 if !strings.Contains(graph,"[0:2]fps=24,scale=160:-2[subtitle]")||strings.Contains(graph,"[1:0]")||!strings.Contains(graph,"overlay=x=0:y=main_h-overlay_h:eof_action=pass[video]"){t.Fatal("original in-band overlay graph",graph)}
 p:=&vodPlan{starts:[]time.Duration{0,2*time.Second,14*time.Second},duration:18*time.Second}
 if p.seekForBurn(0,"inband")!=0||p.seekForBurn(1,"inband")!=0||p.seekForBurn(2,"inband")!=4*time.Second||p.seekForBurn(2,"sup")!=p.seekTime(2){t.Fatal("picture preroll or indexed seek changed")}
}

// The test fixture mutates only CuePoint/CueTrackPositions IDs and the
// Cues CRC to Void, keeping all media bytes and the video seek index.
// No production fallback tries to repair a malformed container this way.
type burnFixtureElement struct{id uint64;at,start,end int}
func burnFixtureVint(t *testing.T,data []byte,keep bool)(uint64,int){
 t.Helper()
 if len(data)==0||data[0]==0{t.Fatal("fixture EBML integer")}
 width:=1
 for data[0]&(0x80>>uint(width-1))==0{width++}
 if width>8||len(data)<width{t.Fatal("fixture EBML length")}
 var value uint64
 for _,b:=range data[:width]{value=value<<8|uint64(b)}
 if !keep{value&=(uint64(1)<<uint(7*width))-1}
 return value,width
}
func burnFixtureElements(t *testing.T,data []byte,start,end int)[]burnFixtureElement{
 t.Helper()
 var result []burnFixtureElement
 for pos:=start;pos<end;{
  id,iw:=burnFixtureVint(t,data[pos:end],true)
  size,sw:=burnFixtureVint(t,data[pos+iw:end],false)
  at:=pos+iw+sw
  if at>end||size>uint64(end-at){t.Fatal("fixture EBML element outside parent")}
  stop:=at+int(size)
  result=append(result,burnFixtureElement{id,pos,at,stop});pos=stop
 }
 return result
}
type burnFixtureReader struct{*bytes.Reader}
func(r burnFixtureReader) ReadAt(ctx context.Context,p []byte,off int64)(int,error){
 if e:=ctx.Err();e!=nil{return 0,e}
 return r.Reader.ReadAt(p,off)
}
func removeSubtitleFixtureCues(t *testing.T,data []byte,numbers ...uint64)[]byte{
 t.Helper()
 raw:=bytes.Clone(data)
 var segment,cues burnFixtureElement
 for _,x:=range burnFixtureElements(t,raw,0,len(raw)){if x.id==0x18538067{segment=x;break}}
 if segment.id==0{t.Fatal("fixture segment missing")}
 for _,x:=range burnFixtureElements(t,raw,segment.start,segment.end){if x.id==0x1c53bb6b{cues=x;break}}
 if cues.id==0{t.Fatal("fixture Cues missing")}
 removed:=0
 for _,point:=range burnFixtureElements(t,raw,cues.start,cues.end){
  if point.id==0xbf{raw[point.at]=0xec;continue}
  if point.id!=0xbb{continue}
  var positions,selected []burnFixtureElement
  for _,position:=range burnFixtureElements(t,raw,point.start,point.end){
   if position.id!=0xb7{continue}
   positions=append(positions,position)
   for _,entry:=range burnFixtureElements(t,raw,position.start,position.end){
    if entry.id!=0xf7{continue}
    var number uint64
    for _,b:=range raw[entry.start:entry.end]{number=number<<8|uint64(b)}
    for _,wanted:=range numbers{if number==wanted{selected=append(selected,position);break}}
   }
  }
  if len(selected)==0{continue}
  removed+=len(selected)
  if len(selected)==len(positions){raw[point.at]=0xec}else{for _,position:=range selected{raw[position.at]=0xec}}
 }
 if removed==0{t.Fatal("fixture did not have picture cues to remove")}
 reader:=burnFixtureReader{bytes.NewReader(raw)}
 ctx:=context.Background()
 m,e:=container.OpenMatroska(ctx,reader,int64(len(raw)));if e!=nil{t.Fatal("fixture metadata",e)}
 locations,e:=m.SubtitleLocations(ctx)
 if e!=nil{t.Fatal("fixture subtitle locations",e)}
 for _,number:=range numbers{if locations[number]!=0{t.Fatal("subtitle index remains",number,locations)}}
 keys,e:=container.Keyframes(ctx,reader,int64(len(raw)))
 if e!=nil||len(keys)<2{t.Fatal("video index damaged",e)}
 return raw
}

func TestRealMediaUnindexedPGSBurn(t *testing.T){testInBandPictureFixture(t,"pgssub","copy",true)}
func TestRealMediaUnindexedDVDBurn(t *testing.T){testInBandPictureFixture(t,"dvdsub","dvdsub",false)}
func TestRealMediaUnindexedDVBBurn(t *testing.T){testInBandPictureFixture(t,"dvbsub","dvbsub",false)}
func testInBandPictureFixture(t *testing.T,codec,encoder string,long bool){
 t.Helper()
 ff,fp:=realTools(t)
 raw:=pgsFixture(t)
 // Keep the first display visible across the first two-second cut.
 // The same display set is repeated at +12s for a genuine nonzero seek.
 shift:=func(data []byte,add uint32,extend bool){
  for at:=0;at<len(data);{
   if len(data)-at<13||string(data[at:at+2])!="PG"{t.Fatal("fixture SUP header")}
   n:=int(binary.BigEndian.Uint16(data[at+11:]))
   if n>len(data)-at-13{t.Fatal("fixture SUP payload")}
   pts:=binary.BigEndian.Uint32(data[at+2:])
   if extend&&pts==135000{pts=225000}
   pts+=add
   binary.BigEndian.PutUint32(data[at+2:],pts);binary.BigEndian.PutUint32(data[at+6:],pts)
   at+=13+n
  }
 }
 shift(raw,0,true)
 duration:="6"
 checks:=[]burnCheck{{250*time.Millisecond,false,false},{750*time.Millisecond,true,false},{1750*time.Millisecond,true,false},{2250*time.Millisecond,true,false},{2750*time.Millisecond,false,false},{3250*time.Millisecond,true,false},{4500*time.Millisecond,false,false}}
 if long{
  later:=bytes.Clone(raw);shift(later,12*90000,false);raw=append(raw,later...);duration="18"
  checks=append(checks,burnCheck{12250*time.Millisecond,false,false},burnCheck{12750*time.Millisecond,true,false},burnCheck{14250*time.Millisecond,true,false},burnCheck{14750*time.Millisecond,false,false},burnCheck{15250*time.Millisecond,true,false},burnCheck{16500*time.Millisecond,false,false})
 }
 dir:=t.TempDir();sup:=filepath.Join(dir,"fixture.sup");path:=filepath.Join(dir,"movie.mkv")
 if e:=os.WriteFile(sup,raw,0600);e!=nil{t.Fatal(e)}
 args:=[]string{"-v","error","-f","lavfi","-i","color=black:size=160x90:rate=24","-f","lavfi","-i","sine=frequency=440:sample_rate=48000","-itsoffset","0.5"}
 // A bitmap encoder needs the finite duration established by the
 // following clear. PGS copy retains the original display sets.
 if encoder!="copy"{args=append(args,"-fix_sub_duration")}
 args=append(args,"-f","sup","-i",sup,"-map","0:v:0","-map","1:a:0","-map","2:s:0","-c:v","libx264","-preset","ultrafast","-threads","1","-g","48","-c:a","aac","-c:s",encoder,"-metadata:s:s:0","language=por","-t",duration,path)
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
 out,e:=exec.CommandContext(ctx,ff,args...).CombinedOutput();cancel();if e!=nil{t.Fatalf("picture fixture: %v %s",e,out)}
 media,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 media=removeSubtitleFixtureCues(t,media,3)
 testRealMediaBurn(t,ff,fp,media,"mkv",codec,"inband",checks,false,nil)
}
