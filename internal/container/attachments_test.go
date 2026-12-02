package container

import(
 "bytes"
 "context"
 "encoding/binary"
 "testing"
)
func attachmentTestElement(id uint32,data ...[]byte)[]byte{
 var tag [4]byte
 binary.BigEndian.PutUint32(tag[:],id)
 start:=0;for tag[start]==0{start++}
 payload:=bytes.Join(data,nil)
 // Four-byte EBML size is sufficient for these small fixtures.
 size:=uint32(len(payload))|0x10000000
 var encoded [4]byte;binary.BigEndian.PutUint32(encoded[:],size)
 return bytes.Join([][]byte{tag[start:],encoded[:],payload},nil)
}
func TestAttachmentLocations(t *testing.T){
 file:=func(name,mime string,raw []byte)[]byte{
  return attachmentTestElement(idAttachedFile,attachmentTestElement(idFileName,[]byte(name)),attachmentTestElement(idFileMediaType,[]byte(mime)),attachmentTestElement(idFileData,raw))
 }
 a,b:=[]byte("first font bytes"),[]byte("second font bytes")
 raw:=attachmentTestElement(idAttachments,file("same.ttf","font/ttf",a),file("same.ttf","application/octet-stream",b))
 open:=func(raw []byte)*Matroska{
  return &Matroska{r:mp4SubtitleTestReader(raw),size:int64(len(raw)),window:window,segment:element{end:int64(len(raw))},positions:map[uint32]int64{idAttachments:0}}
 }
 m:=open(raw)
 loc,e:=m.AttachmentLocations(context.Background())
 if e!=nil||len(loc)!=2{t.Fatal("attachment positions",loc,e)}
 for i,want:=range [][]byte{a,b}{
  at:=loc[i]
  if at.FileName!="same.ttf"||at.Size!=int64(len(want))||!bytes.Equal(raw[at.Offset:at.Offset+at.Size],want){t.Fatal("attachment location mismatch",at)}
 }
 malformed:=attachmentTestElement(idAttachments,attachmentTestElement(idAttachedFile,attachmentTestElement(idFileName,[]byte("same.ttf")),attachmentTestElement(idFileData,a),attachmentTestElement(idFileData,b)))
 if _,e=open(malformed).AttachmentLocations(context.Background());e==nil{t.Fatal("duplicate FileData accepted")}
 truncated:=raw[:len(raw)-1]
 if _,e=open(truncated).AttachmentLocations(context.Background());e==nil{t.Fatal("truncated element accepted")}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,e=m.AttachmentLocations(ctx);e==nil{t.Fatal("cancelled attachment read")}
}
