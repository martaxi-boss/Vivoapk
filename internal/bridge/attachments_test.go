package bridge

import(
 "encoding/binary"
 "testing"
)
func TestFontOfferAndSignature(t *testing.T){
 a:=&analysis{fileSize:100}
 for _,tc:=range []struct{name,mime,codec string}{{"same.ttf","application/x-font-ttf","ttf"},{"same.ttf","application/octet-stream",""},{"note.txt","text/plain",""},{"../unsafe.ttf","font/ttf","ttf"},{"sample.otf","application/vnd.ms-opentype","otf"}}{
  var st probeStream
  st.Index=len(a.Streams);st.Type="attachment";st.Codec=tc.codec;st.Tags.Filename=tc.name;st.Tags.Mimetype=tc.mime
  a.Streams=append(a.Streams,st)
 }
 s:=offeredFonts(a,"mkv",true)
 if s==nil||len(s.offers)!=3||s.offers[0].before!=0||s.offers[1].before!=1||s.offers[1].dto.MimeType!="font/ttf"||s.offers[2].dto.MimeType!="font/otf"{t.Fatal("font metadata/duplicate name order")}
 if offeredFonts(a,"mp4",true)!=nil||offeredFonts(a,"mkv",false)!=nil{t.Fatal("font offer outside finite Matroska")}
 // Small synthetic SFNT directory for signature/bounds checks; not a
 // renderable font. The media integration uses two actual fonts.
 raw:=make([]byte,32)
 copy(raw,"\x00\x01\x00\x00")
 binary.BigEndian.PutUint16(raw[4:],1)
 binary.BigEndian.PutUint32(raw[20:],28)
 binary.BigEndian.PutUint32(raw[24:],4)
 if !fontBytesMatch("font/ttf",raw)||fontBytesMatch("font/otf",raw)||fontBytesMatch("font/ttf",[]byte("<script>not a font</script>")){t.Fatal("font signature")}
 binary.BigEndian.PutUint32(raw[24:],5)
 if fontBytesMatch("font/ttf",raw){t.Fatal("out-of-bounds font table")}
}
