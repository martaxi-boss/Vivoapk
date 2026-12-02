// ASS/SSA can carry font bytes in a native [Fonts] section, which libass
// decodes when FFmpeg's subtitles filter reads the script. Reuse the
// existing authenticated Matroska attachment reader, subtitle cache,
// memory budget and private HTTP subtitle input. No fontsdir or files.
package bridge

import(
 "bytes"
 "context"
 "errors"
 "strconv"
)

type burnFont struct{
 index int
 mime string
 data []byte
}
func(f burnFont) name()string{
 ext:=""
 switch f.mime{
 case "font/ttf":ext=".ttf"
 case "font/otf":ext=".otf"
 case "font/woff":ext=".woff"
 case "font/woff2":ext=".woff2"
 default:return ""
 }
 if f.index<0{return ""}
 // The actual family and face are in the font, not the filename.
 return "attachment_"+strconv.Itoa(f.index)+ext
}
func(f burnFont) encodedSize()(int,error){
 name:=f.name()
 if name==""||len(f.data)==0{return 0,errMediaFormat}
 if len(f.data)>subtitleMaxBytes{return 0,ErrLimit}
 chars:=(len(f.data)/3)*4
 if n:=len(f.data)%3;n!=0{chars+=n+1}
 return len("fontname: ")+len(name)+1+chars+(chars+79)/80,nil
}
// The native ASS/SSA format uses 6-bit groups + ASCII 33,
// no padding, and 80-character lines.
func appendASSFont(out []byte,f burnFont)[]byte{
 out=append(out,"fontname: "...)
 out=append(out,f.name()...)
 out=append(out,'\n')
 col:=0
 for data:=f.data;len(data)>0;{
  n:=min(3,len(data))
  var word uint32
  for i:=0;i<n;i++{word|=uint32(data[i])<<uint(16-i*8)}
  for i:=0;i<n+1;i++{
   out=append(out,byte(word>>uint(18-i*6)&63)+33)
   col++
   if col==80{out=append(out,'\n');col=0}
  }
  data=data[n:]
 }
 if col!=0{out=append(out,'\n')}
 return out
}

// Keep the existing Fonts section and original entries if present.
// Otherwise insert before Events. All other script bytes are unchanged.
func assFontInsertion(script []byte)(int,string,error){
 events:=-1
 for pos:=0;pos<len(script);{
  line,rest,newline:=bytes.Cut(script[pos:],[]byte{'\n'})
  end:=len(script)-len(rest)
  if !newline{end=len(script)}
  switch{
  case bytes.EqualFold(bytes.TrimSpace(line),[]byte("[Fonts]")):
   prefix:="";if !newline{prefix="\n"}
   return end,prefix,nil
  case events<0&&bytes.EqualFold(bytes.TrimSpace(line),[]byte("[Events]")):
   events=pos
  }
  pos=end
 }
 if events<0{return 0,"",errMediaFormat}
 return events,"[Fonts]\n",nil
}
func attachASSFonts(script []byte,fonts []burnFont,budget *resourceBudget)([]byte,func(),error){
 noop:=func(){}
 if len(fonts)==0{return script,noop,nil}
 at,prefix,e:=assFontInsertion(script)
 if e!=nil{return nil,noop,e}
 total:=len(script)+len(prefix)
 for _,font:=range fonts{
  n,e:=font.encodedSize();if e!=nil{return nil,noop,e}
  if n>subtitleMaxBytes-total{return nil,noop,ErrLimit}
  total+=n
 }
 if total>subtitleMaxBytes||!budget.reserve(int64(total)){return nil,noop,ErrLimit}
 release:=func(){budget.release(int64(total))}
 out:=make([]byte,0,total)
 out=append(out,script[:at]...)
 out=append(out,prefix...)
 for _,font:=range fonts{out=appendASSFont(out,font)}
 out=append(out,script[at:]...)
 if len(out)!=total{release();return nil,noop,errMediaFormat}
 return out,release,nil
}
func(s *fontSet) burnScript(ctx context.Context,b *Bridge,g *playGrant,script []byte,limit int)([]byte,func(),error){
 noop:=func(){}
 var fonts []burnFont
 bytesLeft:=subtitleMaxBytes-len(script)
 for _,offer:=range s.offers{
  if ctx.Err()!=nil||g.ctx.Err()!=nil{return nil,noop,ErrDenied}
  raw,e:=s.load(ctx,b,g,offer,limit)
  if errors.Is(e,errNotFound){
   // A missing or falsely claimed font cannot be rendered. Preserve
   // the normal libass fallback, just as a source lacking that font.
   continue
  }
  if e!=nil{return nil,noop,e}
  f:=burnFont{index:offer.dto.Index,mime:offer.dto.MimeType,data:raw}
  n,e:=f.encodedSize();if e!=nil{return nil,noop,e}
  if n>bytesLeft{return nil,noop,ErrLimit}
  bytesLeft-=n;fonts=append(fonts,f)
 }
 if ctx.Err()!=nil||g.ctx.Err()!=nil{return nil,noop,ErrDenied}
 return attachASSFonts(script,fonts,b.budget)
}
