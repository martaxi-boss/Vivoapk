// Adapted from Polyfin v0.100.1 internal/container/attachments.go.
// Copyright (c) 2026 moodiness and contributors; MIT, third_party/polyfin/LICENSE.
// Instead of copying the entire Attachments element, retain its file
// positions, so the remote Range source need only return requested fonts.
package container

import(
 "context"
 "fmt"
)

const(
 // Original Polyfin bounds, not a target for allocating a buffer.
 MaxAttachmentBytes=128<<20
 maxAttachedFiles=4096
)
type AttachmentLocation struct{
 FileName,MimeType string
 Offset,Size int64
}

// AttachmentLocations uses the same discovered Attachments position as
// the original parser. It validates each element and skips FileData by
// length, keeping only metadata. Reads of element headers may include
// nearby data in the existing bounded file window.
func(m *Matroska) AttachmentLocations(ctx context.Context)([]AttachmentLocation,error){
 at,ok:=m.positions[idAttachments]
 if !ok{return nil,nil}
 f:=m.file(ctx)
 e,err:=f.element(at,m.segment.end)
 if err!=nil{return nil,err}
 if e.id!=idAttachments||e.unknown||e.end>m.size||e.end-e.data>MaxAttachmentBytes{
  return nil,fmt.Errorf("invalid Attachments element: %w",errInvalid)
 }
 var result []AttachmentLocation
 for pos,walked:=e.data,0;pos<e.end;walked++{
  if err:=ctx.Err();err!=nil{return nil,err}
  if walked>=2*maxAttachedFiles{return nil,errInvalid}
  child,err:=f.element(pos,e.end)
  if err!=nil{return nil,err}
  if child.unknown||child.end<=pos||child.end>e.end{return nil,errInvalid}
  pos=child.end
  if child.id!=idAttachedFile{continue}
  if len(result)>=maxAttachedFiles{return nil,errInvalid}
  var loc AttachmentLocation
  var name,mime,data bool
  for fieldAt,fields:=child.data,0;fieldAt<child.end;fields++{
   if err:=ctx.Err();err!=nil{return nil,err}
   if fields>=maxTopLevel{return nil,errInvalid}
   field,err:=f.element(fieldAt,child.end)
   if err!=nil{return nil,err}
   if field.unknown||field.end<=fieldAt||field.end>child.end{return nil,errInvalid}
   fieldAt=field.end
   switch field.id{
   case idFileName,idFileMediaType:
    if field.id==idFileName&&name||field.id==idFileMediaType&&mime{return nil,errInvalid}
    // Names/types need not be materialized if oversized. A malformed
    // file cannot shift the ordinal of another file with the same name.
    raw,err:=f.payload(field,field.id,4096)
    if err!=nil{return nil,err}
    if field.id==idFileName{loc.FileName=text(raw);name=true}else{loc.MimeType=text(raw);mime=true}
   case idFileData:
    if data{return nil,errInvalid}
    loc.Offset,loc.Size=field.data,field.end-field.data;data=true
   }
  }
  if !name||!data{return nil,errInvalid}
  result=append(result,loc)
 }
 return result,nil
}
