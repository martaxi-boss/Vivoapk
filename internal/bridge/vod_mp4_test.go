package bridge

import(
 "bytes"
 "encoding/binary"
 "testing"
)
func TestVODFMP4InitCompatibilityAndAccounting(t *testing.T){
 box:=func(kind string,parts ...[]byte)[]byte{
  b:=make([]byte,8);copy(b[4:],kind)
  for _,p:=range parts{b=append(b,p...)}
  binary.BigEndian.PutUint32(b,uint32(len(b)));return b
 }
 makeInit:=func(rate uint32,config byte)[]byte{
  hints:=make([]byte,12);binary.BigEndian.PutUint32(hints[4:],rate);binary.BigEndian.PutUint32(hints[8:],rate)
  // ES descriptor, decoder configuration, and actual AAC config.
  dc:=[]byte{0x40,0x15,0,0,0,0,0,0,0,0,0,0,0,5,2,0x11,config}
  binary.BigEndian.PutUint32(dc[5:],rate);binary.BigEndian.PutUint32(dc[9:],rate)
  es:=append([]byte{0,2,0,4,byte(len(dc))},dc...)
  esds:=box("esds",[]byte{0,0,0,0,3,byte(len(es))},es)
  sample:=box("mp4a",make([]byte,28),esds,box("btrt",hints))
  stsd:=box("stsd",[]byte{0,0,0,0,0,0,0,1},sample)
  return append(box("ftyp"),box("moov",box("trak",box("mdia",box("minf",box("stbl",stsd)))) )...)
 }
 a,b,c:=makeInit(72083,0x88),makeInit(74250,0x88),makeInit(74250,0x90)
 if bytes.Equal(a,b)||mp4InitDigest(a)!=mp4InitDigest(b)||mp4InitDigest(a)==mp4InitDigest(c){t.Fatal("bitrate normalization changed decoder identity")}
 p:=&vodPlan{};budget:=newResourceBudget()
 got,e:=p.keepInit(a,budget);if e!=nil||!bytes.Equal(got,a)||budget.used!=int64(len(a)){t.Fatal("init not charged")}
 got,e=p.keepInit(b,budget);if e!=nil||!bytes.Equal(got,a)||budget.used!=int64(len(a)){t.Fatal("compatible init not reused")}
 if _,e=p.keepInit(c,budget);e==nil{t.Fatal("changed codec config accepted")}
 p.closeInit(budget)
 if p.getInit()!=nil||budget.used!=0{t.Fatal("init reservation leaked")}
 if _,e=p.keepInit(a,budget);e==nil{t.Fatal("closed plan retained new init")}
 p.closeInit(budget)
}
func TestFMP4SplitterRejectsIncompleteBoxes(t *testing.T){
 for _,data:=range [][]byte{
  nil,{0,0,0,8,'f','t','y','p'},{0,0,0,16,'f','t','y','p'},{0,0,0,8,'m','o','o','f'},
  {0xff,0xff,0xff,0xff,'m','d','a','t'},
 }{
  if e:=splitMP4(bytes.NewReader(data),func(piece)error{return nil});e==nil{t.Fatal("incomplete or oversized fMP4 accepted")}
 }
}
