package bridge

import(
 "bytes"
 "context"
 "encoding/binary"
 "os"
 "os/exec"
 "strconv"
 "strings"
 "testing"
 "time"
)

func TestASSAttachedFontEncoding(t *testing.T){
 for _,tc:=range []struct{raw []byte;want string}{
  {[]byte{0},"!!\n"},{[]byte{255},"\x60Q\n"},{[]byte{0,1,2},"!!%#\n"},
  {make([]byte,60),strings.Repeat("!",80)+"\n"},
  {make([]byte,61),strings.Repeat("!",80)+"\n!!\n"},
 }{
  f:=burnFont{index:3,mime:"font/ttf",data:tc.raw}
  n,e:=f.encodedSize();if e!=nil{t.Fatal(e)}
  got:=appendASSFont(nil,f)
  if string(got)!="fontname: attachment_3.ttf\n"+tc.want||n!=len(got){t.Fatalf("native font encoding: %q, want %q",got,tc.want)}
 }
 budget:=newResourceBudget()
 script:=[]byte(styledASSFixture)
 original:=bytes.Clone(script)
 fonts:=[]burnFont{{3,"font/ttf",[]byte{0,1,2}},{4,"font/otf",[]byte{255}}}
 out,release,e:=attachASSFonts(script,fonts,budget)
 if e!=nil{t.Fatal(e)}
 defer release()
 embedded:="[Fonts]\nfontname: attachment_3.ttf\n!!%#\nfontname: attachment_4.otf\n\x60Q\n"
 want:=strings.Replace(string(script),"[Events]\n",embedded+"[Events]\n",1)
 if string(out)!=want||!bytes.Equal(script,original)||budget.used!=int64(len(out)){t.Fatal("script insertion or accounting")}
 existing:=append(bytes.Clone(script),[]byte("\n[Fonts]\nfontname: original.ttf\n!!\n")...)
 other,free,e:=attachASSFonts(existing,fonts,budget)
 if e!=nil{t.Fatal(e)}
 if strings.Count(string(other),"[Fonts]")!=1||!strings.HasSuffix(string(other),embedded+"fontname: original.ttf\n!!\n"){t.Fatal("original font section changed")}
 free()
 if budget.used!=int64(len(out)){t.Fatal("font reservation leak")}
}
func TestASSAttachedFontLimits(t *testing.T){
 budget:=newResourceBudget()
 script:=[]byte(styledASSFixture)
 budget.limit=100
 if _,_,e:=attachASSFonts(script,[]burnFont{{3,"font/ttf",[]byte{1}}},budget);e!=ErrLimit||budget.used!=0{t.Fatal("font budget bypass",e)}
 budget.limit=fullCacheBudget
 raw:=make([]byte,subtitleMaxBytes*3/4)
 if _,_,e:=attachASSFonts(script,[]burnFont{{3,"font/ttf",raw}},budget);e!=ErrLimit||budget.used!=0{t.Fatal("font encoded size bypass",e)}
 for _,f:=range []burnFont{{-1,"font/ttf",[]byte{1}},{3,"text/html",[]byte{1}},{3,"font/ttf",nil}}{
  if _,_,e:=attachASSFonts(script,[]burnFont{f},budget);e==nil||budget.used!=0{t.Fatal("invalid font accepted",e)}
 }
 if _,_,e:=attachASSFonts([]byte("not an ASS script"),[]burnFont{{3,"font/ttf",[]byte{1}}},budget);e==nil{t.Fatal("missing Events accepted")}
 got,release,e:=attachASSFonts(script,nil,budget);release()
 if e!=nil||!bytes.Equal(got,script)||budget.used!=0{t.Fatal("no-font path changed")}
}

// Use an already installed DejaVu test font with a deliberately absent
// family name. Only a temporary fixture is written, never installed or
// committed. Update the name table and SFNT checksums.
const fixtureFontFamily="VivoAPK TestMono"
func fixtureFontChecksum(data []byte)uint32{
 var sum uint32
 for len(data)>=4{sum+=binary.BigEndian.Uint32(data);data=data[4:]}
 var tail [4]byte;copy(tail[:],data)
 return sum+binary.BigEndian.Uint32(tail[:])
}
func asciiUTF16BE(s string)[]byte{
 out:=make([]byte,len(s)*2)
 for i,c:=range []byte(s){out[i*2+1]=c}
 return out
}
func renamedFixtureFont(t *testing.T)[]byte{
 t.Helper()
 raw,e:=os.ReadFile("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf")
 if e!=nil{t.Fatal("runner font fixture",e)}
 if !fontBytesMatch("font/ttf",raw){t.Fatal("invalid fixture font")}
 head:=-1
 names:=0
 for i,n:=0,int(binary.BigEndian.Uint16(raw[4:]));i<n;i++{
  at:=12+16*i
  offset,size:=int(binary.BigEndian.Uint32(raw[at+8:])),int(binary.BigEndian.Uint32(raw[at+12:]))
  if offset<0||size<0||offset>len(raw)||size>len(raw)-offset{t.Fatal("fixture table bounds")}
  switch string(raw[at:at+4]){
  case "head":
   if size<12{t.Fatal("fixture head")}
   head=offset
  case "name":
   table:=raw[offset:offset+size]
   renamed:=bytes.Clone(table)
   for _,pair:=range [][2]string{{"DejaVu Sans Mono",fixtureFontFamily},{"DejaVuSansMono","VivoAPKTestMon"}}{
    if len(pair[0])!=len(pair[1]){t.Fatal("fixture name length")}
    renamed=bytes.ReplaceAll(renamed,[]byte(pair[0]),[]byte(pair[1]))
    renamed=bytes.ReplaceAll(renamed,asciiUTF16BE(pair[0]),asciiUTF16BE(pair[1]))
   }
   if len(renamed)!=len(table)||bytes.Equal(renamed,table){t.Fatal("fixture name was not changed")}
   copy(table,renamed)
   binary.BigEndian.PutUint32(raw[at+4:],fixtureFontChecksum(table))
   names++
  }
 }
 if head<0||names!=1{t.Fatal("fixture name/head tables")}
 binary.BigEndian.PutUint32(raw[head+8:],0)
 binary.BigEndian.PutUint32(raw[head+8:],0xb1b0afba-fixtureFontChecksum(raw))
 if fixtureFontChecksum(raw)!=0xb1b0afba||!fontBytesMatch("font/ttf",raw){t.Fatal("fixture checksum")}
 return raw
}

type attachedFontFrame struct{native,fallback []byte}
type attachedBurnReference struct{font []byte;frames map[time.Duration]attachedFontFrame}
func fontPixelDelta(a,b []byte)int64{
 var total int64
 for i,x:=range a{
  diff:=int64(x)-int64(b[i]);if diff<0{diff=-diff}
  total+=diff
 }
 return total
}
func(r *attachedBurnReference) prepare(t *testing.T,ff,source,plain string){
 t.Helper()
 r.frames=map[time.Duration]attachedFontFrame{}
 render:=func(path string,at time.Duration)[]byte{
  ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,ff,"-v","error","-f","lavfi","-i","color=black:size=160x90:rate=24:d=6","-vf","subtitles=filename='"+path+"'","-ss",strconv.FormatFloat(at.Seconds(),'f',3,64),"-frames:v","1","-pix_fmt","gray","-f","rawvideo","pipe:1")
  raw,e:=cmd.Output()
  if e!=nil||len(raw)!=160*90{t.Fatal("native attachment reference frame",e)}
  return raw
 }
 for _,at:=range []time.Duration{750*time.Millisecond,3250*time.Millisecond}{
  native,fallback:=render(source,at),render(plain,at)
  if fontPixelDelta(native,fallback)<1000{t.Fatal("font fixture cannot distinguish attachment from fallback",at)}
  r.frames[at]=attachedFontFrame{native,fallback}
 }
}
func(r *attachedBurnReference) assertFrame(t *testing.T,at time.Duration,pixels []byte){
 t.Helper()
 reference,ok:=r.frames[at];if !ok{return}
 nativeDelta,fallbackDelta:=fontPixelDelta(pixels,reference.native),fontPixelDelta(pixels,reference.fallback)
 // Allow H.264 compression, but require a much closer match to the
 // native attachment than to the fallback, even after a seek.
 if nativeDelta*2>=fallbackDelta{t.Fatalf("embedded font not selected at %v: native delta=%d fallback delta=%d",at,nativeDelta,fallbackDelta)}
}
