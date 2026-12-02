package container

import(
 "bytes"
 "context"
 "encoding/binary"
 "testing"
 "time"
)

// A fragment-only movie with actual tfhd/trex defaults, tfdt and trun
// offsets. A/V payloads are structural fixtures; real decoding is
// separately tested with FFmpeg-generated fragmented MP4/MOV.
func fragmentTestMovie(badOffset,badTime bool)[]byte{
 header:=mp4SubU32(0,0,0,1000,4000)
 track:=func(id uint32,handler,codec string)[]byte{
  sd:=mp4SubBox(codec,[]byte{0,0,0,0,0,0,0,1},make([]byte,30))
  stbl:=mp4SubBox("stbl",mp4SubBox("stsd",mp4SubU32(0,1),sd),mp4SubBox("stts",mp4SubU32(0,0)),mp4SubBox("stsc",mp4SubU32(0,0)),mp4SubBox("stsz",mp4SubU32(0,0,0)),mp4SubBox("stco",mp4SubU32(0,0)))
  return mp4SubBox("trak",mp4SubBox("tkhd",mp4SubU32(0,0,0,id,0)),mp4SubBox("mdia",mp4SubBox("mdhd",header),mp4SubBox("hdlr",mp4SubU32(0,0),[]byte(handler)),mp4SubBox("minf",stbl)))
 }
 defaults:=mp4SubBox("mvex",mp4SubBox("trex",mp4SubU32(0,1,1,2000,4,0x02000000)),mp4SubBox("trex",mp4SubU32(0,3,1,0,0,0x02000000)))
 moov:=mp4SubBox("moov",mp4SubBox("mvhd",header),track(1,"vide","avc1"),track(3,"sbtl","tx3g"),defaults)
 frag:=func(seq,dts uint32,parts [][]byte,delays []uint32)[]byte{
  makeMoof:=func(videoAt,textAt uint32)[]byte{
   vd:=mp4SubBox("tfhd",mp4SubU32(0x020000,1))
   vt:=mp4SubBox("tfdt",mp4SubU32(1<<24,0,dts))
   vr:=mp4SubBox("trun",mp4SubU32(1,1,videoAt))
   sd:=mp4SubBox("tfhd",mp4SubU32(0x020000,3))
   stamp:=dts;if badTime&&seq==2{stamp=1000}
   st:=mp4SubBox("tfdt",mp4SubU32(0,stamp))
   args:=[]uint32{0x301,uint32(len(parts)),textAt}
   for i,p:=range parts{args=append(args,delays[i],uint32(len(p)))}
   sr:=mp4SubBox("trun",mp4SubU32(args...))
   return mp4SubBox("moof",mp4SubBox("mfhd",mp4SubU32(0,seq)),mp4SubBox("traf",vd,vt,vr),mp4SubBox("traf",sd,st,sr))
  }
  placeholder:=makeMoof(0,0)
  videoAt:=uint32(len(placeholder)+8);textAt:=videoAt+4
  if badOffset&&seq==2{textAt=1}
  moof:=makeMoof(videoAt,textAt)
  mdat:=mp4SubBox("mdat",append([][]byte{[]byte("sync")},parts...)...)
  return bytes.Join([][]byte{moof,mdat},nil)
 }
 first:=frag(1,0,[][]byte{mp4SubSample(""),mp4SubSample("Hello"),mp4SubSample("")},[]uint32{500,1000,500})
 second:=frag(2,2000,[][]byte{mp4SubSample(""),mp4SubSample("World"),mp4SubSample("")},[]uint32{1000,1000,0})
 return bytes.Join([][]byte{mp4SubBox("ftyp",[]byte("isom"),mp4SubU32(0)),moov,first,second},nil)
}
func TestFragmentedMP4TextAndVideoIndex(t *testing.T){
 raw:=mp4SubtitleTestReader(fragmentTestMovie(false,false))
 ctx:=context.Background()
 index,e:=OpenMP4TextTrack(ctx,raw,int64(len(raw)),3,50_000,time.Hour)
 if e!=nil{t.Fatal("fragmented text index",e)}
 blocks,e:=index.Blocks(ctx,raw)
 if e!=nil||len(blocks)!=2||string(blocks[0].Data)!="Hello"||string(blocks[1].Data)!="World"||blocks[0].Start!=500*time.Millisecond||blocks[1].Start!=3*time.Second||blocks[0].Duration!=time.Second||blocks[1].Duration!=time.Second{t.Fatal("fragmented timing",blocks,e)}
 keys,e:=FragmentedKeyframes(ctx,raw,int64(len(raw)),time.Hour)
 if e!=nil||len(keys)!=2||keys[0]!=0||keys[1]!=2*time.Second{t.Fatal("fragmented sync flags",keys,e)}
 if _,e=OpenMP4TextTrack(ctx,raw,int64(len(raw)),3,5,time.Hour);e==nil{t.Fatal("fragment sample count ignored")}
 for _,bad:=range [][]byte{fragmentTestMovie(true,false),fragmentTestMovie(false,true),raw[:len(raw)-1]}{
  r:=mp4SubtitleTestReader(bad)
  if _,e=OpenMP4TextTrack(ctx,r,int64(len(r)),3,50_000,time.Hour);e==nil{t.Fatal("invalid fragment accepted")}
 }
 cancelCtx,cancel:=context.WithCancel(ctx);cancel()
 if _,e=OpenMP4TextTrack(cancelCtx,raw,int64(len(raw)),3,50_000,time.Hour);e==nil{t.Fatal("cancelled fragments accepted")}
}
func TestFragmentedMP4DefaultsAndOffsets(t *testing.T){
 base:=fragmentDefaults{description:1,duration:1,size:2,flags:0x02000000}
 defaults,e:=fragmentHeader(mp4SubU32(0x020038,3,1000,7,0x01010000),base,128,1000)
 if e!=nil||defaults.base!=128||defaults.duration!=1000||defaults.size!=7||defaults.flags!=0x01010000{t.Fatal("tfhd defaults",defaults,e)}
 defaults,e=fragmentHeader(mp4SubU32(1,3,0,300),base,128,1000)
 if e!=nil||defaults.base!=300{t.Fatal("explicit base",defaults,e)}
 for _,bad:=range [][]byte{mp4SubU32(0,3),mp4SubU32(0x020001,3,0,100),mp4SubU32(0x020002,3,2),mp4SubU32(1,3,0,1001),mp4SubU32(0x020010,3)}{
  if _,e=fragmentHeader(bad,base,128,1000);e==nil{t.Fatal("invalid base/defaults")}
 }
 if _,e=fragmentDecodeTime(mp4SubU32(0x01000000,0xffffffff,0));e==nil{t.Fatal("overflowing decode time")}
 // Version-one composition offset is signed. Offset -1 moves this
 // sync sample from decode tick 4 to presentation tick 3.
 payload:=mp4SubU32(0x01000b01,1,32,1,2,0xffffffff)
 runBytes:=mp4SubBox("trun",payload)
 raw:=mp4SubtitleTestReader(append(runBytes,make([]byte,64)...))
 f:=&file{ctx:context.Background(),r:raw,size:int64(len(raw)),window:window}
 run,e:=f.box(0,f.size);if e!=nil{t.Fatal(e)}
 dts,at,left:=int64(4),int64(0),1
 var got fragmentSample
 e=readFragmentRun(f,run,base,box{data:32,end:34},&dts,&at,&left,true,func(s fragmentSample)error{got=s;return nil})
 if e!=nil||got.pts!=3||got.at!=32||got.size!=2||dts!=5||left!=0{t.Fatal("signed composition time",got,dts,left,e)}
 // Same offset must not be interpreted as signed in version zero.
 binary.BigEndian.PutUint32(raw[8:],0x00000b01)
 f.spans=[2]held{}
 dts,at,left=4,0,1
 e=readFragmentRun(f,run,base,box{data:32,end:34},&dts,&at,&left,true,func(s fragmentSample)error{got=s;return nil})
 if e!=nil||got.pts!=4+int64(0xffffffff){t.Fatal("unsigned composition time",got,e)}
}
