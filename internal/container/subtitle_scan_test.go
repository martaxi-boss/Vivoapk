package container

import(
 "bytes"
 "context"
 "encoding/binary"
 "io"
 "testing"
 "time"
)

func scanTestGroup(track byte,relative int16,duration uint16,text string,flags byte)[]byte{
 data:=[]byte{0x80|track,0,0,flags}
 binary.BigEndian.PutUint16(data[1:],uint16(relative))
 d:=[]byte{0,0};binary.BigEndian.PutUint16(d,duration)
 return attachmentTestElement(idBlockGroup,attachmentTestElement(idBlock,append(data,[]byte(text)...)),attachmentTestElement(idBlockDuration,d))
}
func scanTestCluster(clock uint32,blocks ...[]byte)[]byte{
 raw:=make([]byte,4);binary.BigEndian.PutUint32(raw,clock)
 return attachmentTestElement(idCluster,append([][]byte{attachmentTestElement(idClusterTimestamp,raw)},blocks...)...)
}
func scanTestMatroska(raw []byte)*Matroska{
 return &Matroska{r:mp4SubtitleTestReader(raw),size:int64(len(raw)),window:window,firstCluster:0,segment:element{end:int64(len(raw))},scale:defaultTimestampScale,
  trackList:trackList{tracks:[]Track{{Number:3,Type:trackTypeSubtitle,Decodable:true}},frames:map[uint64][]contentEncoding{}}}
}
func TestCompleteMatroskaSubtitleScan(t *testing.T){
 raw:=bytes.Join([][]byte{
  scanTestCluster(0,scanTestGroup(1,0,40,"video",0),scanTestGroup(4,250,1000,"other language",0),scanTestGroup(3,500,1000,"Hello",0)),
  scanTestCluster(3500,scanTestGroup(3,-500,1000,"World",0)),
  attachmentTestElement(idVoid,[]byte{0,0}),
 },nil)
 m:=scanTestMatroska(raw)
 blocks,e:=m.ScanSubtitleBlocks(context.Background(),mp4SubtitleTestReader(raw),3,50_000)
 if e!=nil||len(blocks)!=2||string(blocks[0].Data)!="Hello"||string(blocks[1].Data)!="World"||blocks[0].Start!=500*time.Millisecond||blocks[1].Start!=3*time.Second||blocks[0].Duration!=time.Second||blocks[1].Duration!=time.Second{t.Fatal("complete scan",blocks,e)}
 if _,e=m.ScanSubtitleBlocks(context.Background(),mp4SubtitleTestReader(raw),3,1);e==nil{t.Fatal("partial track accepted at cue limit")}
 if _,e=m.ScanSubtitleBlocks(context.Background(),mp4SubtitleTestReader(raw),4,50_000);e==nil{t.Fatal("unknown track selected")}
 for _,bad:=range [][]byte{
  raw[:len(raw)-1],
  scanTestCluster(0,scanTestGroup(3,-1,1000,"negative",0)),
  scanTestCluster(0,scanTestGroup(3,0,1000,"laced",2)),
  attachmentTestElement(idCluster,scanTestGroup(3,0,1000,"missing timestamp",0)),
  scanTestCluster(0,scanTestGroup(3,0,1000,"first",0),attachmentTestElement(idClusterTimestamp,[]byte{0})),
  append(bytes.Clone(raw),[]byte{0x1f,0x43,0xb6,0x75,0xff}...),
 }{
  got,e:=scanTestMatroska(bad).ScanSubtitleBlocks(context.Background(),mp4SubtitleTestReader(bad),3,50_000)
  if e==nil||got!=nil{t.Fatal("incomplete or malformed scan was published",got,e)}
 }
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if got,e:=m.ScanSubtitleBlocks(ctx,mp4SubtitleTestReader(raw),3,50_000);e==nil||got!=nil{t.Fatal("cancelled scan published")}
}

type scanLimitedReader struct{raw []byte;remaining int}
func(r *scanLimitedReader) ReadAt(ctx context.Context,p []byte,off int64)(int,error){
 if r.remaining<=0{return 0,io.ErrUnexpectedEOF}
 r.remaining--
 return mp4SubtitleTestReader(r.raw).ReadAt(ctx,p,off)
}
func(r *scanLimitedReader) Fetch(ctx context.Context,off int64,n int)([]byte,error){
 p:=make([]byte,n);_,e:=r.ReadAt(ctx,p,off);return p,e
}
func TestCompleteMatroskaSubtitleScanReadFailure(t *testing.T){
 raw:=bytes.Join([][]byte{
  scanTestCluster(0,scanTestGroup(3,500,1000,"first",0)),
  attachmentTestElement(idVoid,make([]byte,1024)),
  scanTestCluster(3000,scanTestGroup(3,0,1000,"last",0)),
 },nil)
 m:=scanTestMatroska(raw);reader:=&scanLimitedReader{raw:raw,remaining:1}
 m.r=reader;m.window=64
 got,e:=m.ScanSubtitleBlocks(context.Background(),reader,3,50_000)
 if e==nil||got!=nil{t.Fatal("incomplete range walk published",got,e)}
}
