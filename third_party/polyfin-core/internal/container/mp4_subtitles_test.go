package container

import (
 "bytes"
 "context"
 "encoding/binary"
 "io"
 "testing"
 "time"
)

type mp4SubtitleTestReader []byte
func(r mp4SubtitleTestReader) ReadAt(ctx context.Context,p []byte,off int64)(int,error){
 if e:=ctx.Err();e!=nil{return 0,e}
 if off<0||off>=int64(len(r)){return 0,io.EOF}
 n:=copy(p,r[off:]);if n<len(p){return n,io.EOF};return n,nil
}
func(r mp4SubtitleTestReader) Fetch(ctx context.Context,off int64,n int)([]byte,error){
 p:=make([]byte,n);_,e:=r.ReadAt(ctx,p,off);return p,e
}
func mp4SubBox(typ string,parts ...[]byte)[]byte{
 data:=bytes.Join(parts,nil);out:=make([]byte,8,len(data)+8)
 binary.BigEndian.PutUint32(out,uint32(len(data)+8));copy(out[4:],typ)
 return append(out,data...)
}
func mp4SubU32(values ...uint32)[]byte{
 out:=make([]byte,4*len(values))
 for i,n:=range values{binary.BigEndian.PutUint32(out[i*4:],n)}
 return out
}
func mp4SubSample(text string)[]byte{
 return append([]byte{byte(len(text)>>8),byte(len(text))},[]byte(text)...)
}
func mp4SubtitleTestFile(fast,wide,badOffset bool)[]byte{
 clear,a,b:=mp4SubSample(""),mp4SubSample("Hello"),mp4SubSample("World")
 mdat:=mp4SubBox("mdat",clear,a,clear,b,clear)
 ftyp:=mp4SubBox("ftyp",[]byte("isom"),mp4SubU32(0))
 // Empty (0.5 s), Hello (1 s), empty (1.5 s), World (1 s),
 // terminal clear (duration 0); one chunk with five samples.
 makeMovie:=func(offset uint64)[]byte{
  if badOffset{offset=1}
  header:=mp4SubU32(0,0,0,1000,4000)
  tkhd:=mp4SubU32(0,0,0,3,0)
  hdlr:=append(mp4SubU32(0,0),[]byte("sbtl")...)
  sd:=mp4SubBox("tx3g",[]byte{0,0,0,0,0,0,0,1},make([]byte,30))
  stsd:=mp4SubBox("stsd",mp4SubU32(0,1),sd)
  stts:=mp4SubBox("stts",mp4SubU32(0,5,1,500,1,1000,1,1500,1,1000,1,0))
  stsc:=mp4SubBox("stsc",mp4SubU32(0,1,1,5,1))
  stsz:=mp4SubBox("stsz",mp4SubU32(0,0,5,2,7,2,7,2))
  offsets:=mp4SubBox("stco",mp4SubU32(0,1,uint32(offset)))
  if wide{offsets=mp4SubBox("co64",mp4SubU32(0,1,uint32(offset>>32),uint32(offset)))}
  stbl:=mp4SubBox("stbl",stsd,stts,stsc,stsz,offsets)
  mdia:=mp4SubBox("mdia",mp4SubBox("mdhd",header),mp4SubBox("hdlr",hdlr),mp4SubBox("minf",stbl))
  edts:=mp4SubBox("edts",mp4SubBox("elst",mp4SubU32(0,1,4000,0,0x00010000)))
  return mp4SubBox("moov",mp4SubBox("mvhd",header),mp4SubBox("trak",mp4SubBox("tkhd",tkhd),edts,mdia))
 }
 if fast{
  moov:=makeMovie(0)
  moov=makeMovie(uint64(len(ftyp)+len(moov)+8))
  return bytes.Join([][]byte{ftyp,moov,mdat},nil)
 }
 return bytes.Join([][]byte{ftyp,mdat,makeMovie(uint64(len(ftyp)+8))},nil)
}
func TestMP4SubtitleIndex(t *testing.T){
 for _,fast:=range []bool{false,true}{
  for _,wide:=range []bool{false,true}{
   raw:=mp4SubtitleTestReader(mp4SubtitleTestFile(fast,wide,false))
   index,e:=OpenMP4TextTrack(context.Background(),raw,int64(len(raw)),3,50_000,240*time.Hour)
   if e!=nil{t.Fatal("MP4 text index",fast,wide,e)}
   if index.Requests()!=1{t.Fatal("contiguous samples not grouped")}
   blocks,e:=index.Blocks(context.Background(),raw)
   if e!=nil||len(blocks)!=2||string(blocks[0].Data)!="Hello"||string(blocks[1].Data)!="World"||blocks[0].Start!=500*time.Millisecond||blocks[1].Start!=3*time.Second||blocks[0].Duration!=time.Second||blocks[1].Duration!=time.Second{t.Fatalf("timed text %+v %v",blocks,e)}
   if _,e=OpenMP4TextTrack(context.Background(),raw,int64(len(raw)),4,50_000,240*time.Hour);e==nil{t.Fatal("unknown track selected")}
   if _,e=OpenMP4TextTrack(context.Background(),raw,int64(len(raw)),3,4,240*time.Hour);e==nil{t.Fatal("sample limit ignored")}
  }
 }
 bad:=mp4SubtitleTestReader(mp4SubtitleTestFile(false,false,true))
 if _,e:=OpenMP4TextTrack(context.Background(),bad,int64(len(bad)),3,50_000,240*time.Hour);e==nil{t.Fatal("sample outside mdat accepted")}
}
func TestMP4SubtitleEditAndEncoding(t *testing.T){
 edit,e:=textEdit(mp4SubU32(0,2,500,^uint32(0),0x00010000,1000,200,0x00010000),1000,1000,time.Hour)
 if e!=nil||edit.delay!=500*time.Millisecond||edit.from!=200*time.Millisecond||edit.to!=1200*time.Millisecond{t.Fatal("edit list",edit,e)}
 if _,e=textEdit(mp4SubU32(0,1,1000,0,0x00020000),1000,1000,time.Hour);e==nil{t.Fatal("non-unit edit rate")}
 for _,tc:=range []struct{raw []byte;want string}{{mp4SubSample("Hello\r\nWorld"),"Hello\nWorld"},{[]byte{0,6,0xfe,0xff,0,0x48,0,0x69},"Hi"},{[]byte{0,6,0xff,0xfe,0x48,0,0x69,0},"Hi"},{[]byte{0,0},""},{append(mp4SubSample("a"),mp4SubBox("styl",[]byte{0,0})...),"a"}}{
  got,e:=decodeTX3G(tc.raw);if e!=nil||got!=tc.want{t.Fatal("text decode",got,e)}
 }
 for _,raw:=range [][]byte{{0},{0,4,'a'},{0,1,0xff},{0,1,0},{0,1,'a',1,2,3}}{
  if _,e:=decodeTX3G(raw);e==nil{t.Fatal("malformed text accepted",raw)}
 }
}

type mp4TextRangeReader struct {
	mp4SubtitleTestReader
	multi, single int
	refuse bool
}
func (r *mp4TextRangeReader) Fetch(ctx context.Context,off int64,n int)([]byte,error) {
	r.single++
	return r.mp4SubtitleTestReader.Fetch(ctx,off,n)
}
func (r *mp4TextRangeReader) FetchRanges(ctx context.Context, ranges []Range)([][]byte,error) {
	r.multi++
	if r.refuse { return nil,ErrMultiRangeUnsupported }
	result:=make([][]byte,len(ranges))
	for i,g:=range ranges {
		data,err:=r.mp4SubtitleTestReader.Fetch(ctx,g.Off,g.N)
		if err!=nil {return nil,err}
		result[i]=data
	}
	return result,nil
}
func TestMP4SubtitleRangeBudget(t *testing.T) {
	a,b:=mp4SubSample("first"),mp4SubSample("second")
	data:=make([]byte,128<<10)
	copy(data[0:],a); copy(data[96<<10:],b)
	track:=&MP4TextTrack{
		samples:[]mp4TextSample{{at:0,size:len(a),start:time.Second,end:2*time.Second},{at:96<<10,size:len(b),start:3*time.Second,end:4*time.Second}},
		groups:[]mp4TextGroup{{0,int64(len(a)),0,1},{96<<10,(96<<10)+int64(len(b)),1,2}},
	}
	uncached:=func(int64,int64)bool{return false}
	if track.SingleRangeRequests(uncached)!=2||track.MultiRangeRequests(uncached)!=1 {t.Fatal("request estimate")}
	if track.SingleRangeRequests(func(start,end int64)bool{return start==0})!=1 {t.Fatal("cache estimate")}
	start,end:=track.Span()
	if start!=0||end!=(96<<10)+int64(len(b)){t.Fatal("incorrect fill span")}
	for _,refuse:=range []bool{false,true} {
		r:=&mp4TextRangeReader{mp4SubtitleTestReader:mp4SubtitleTestReader(data),refuse:refuse}
		blocks,err:=track.BlocksRanges(context.Background(),r)
		if err!=nil||len(blocks)!=2||string(blocks[0].Data)!="first"||string(blocks[1].Data)!="second" {t.Fatalf("range delivery: %+v %v",blocks,err)}
		if r.multi!=1||(!refuse&&r.single!=0)||(refuse&&r.single!=2) {t.Fatalf("requests: multi=%d single=%d",r.multi,r.single)}
	}
}
