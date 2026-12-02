// Complete selected-track scan for finite Matroska files whose Cues
// do not locate the subtitle. Reuse Polyfin's EBML and block decoder
// (MIT, third_party/polyfin/LICENSE), including its decoded-data bounds.
// Unlike Polyfin's background source fill, there is no disk source cache:
// callers supply the existing request-limited Reader/Fetcher.
package container

import(
 "cmp"
 "context"
 "encoding/binary"
 "slices"
)

const idClusterTimestamp=0xE7

// ScanSubtitleBlocks walks the known-size Cluster structure, reading
// headers and the selected blocks, not decoding or retaining A/V. Never
// return a partial track on an unknown boundary, I/O limit or cancellation.
// A small file may fit entirely in the existing Reader's bounded windows.
func(m *Matroska) ScanSubtitleBlocks(ctx context.Context,fetch Fetcher,number uint64,maxCount int)([]Block,error){
 if maxCount<=0||maxCount>maxBlocks||number==0||m.firstCluster<0||m.firstCluster>=m.segment.end{return nil,ErrNoIndex}
 found:=0
 for _,track:=range m.tracks{
  if track.Number==number{
   if track.Type!=trackTypeSubtitle||!track.Decodable{return nil,ErrUnreadable}
   found++
  }
 }
 if found!=1{return nil,ErrNoIndex}
 f:=m.file(ctx)
 decoder:=&blockReader{m:m,f:fetch,number:number,encodings:m.frames[number],layout:defaultLayout}
 var result []Block
 walked:=0
 step:=func()error{
  walked++
  if walked>maxKeyframes{return ErrNoIndex}
  return ctx.Err()
 }
 for pos:=m.firstCluster;pos<m.segment.end;{
  if e:=step();e!=nil{return nil,e}
  cluster,e:=f.element(pos,m.segment.end)
  if e!=nil{return nil,e}
  if cluster.unknown||cluster.end<=pos||cluster.data>cluster.end{return nil,ErrNoIndex}
  pos=cluster.end
  if cluster.id!=idCluster{continue}
  var timestamp uint64
  clock:=false
  for at:=cluster.data;at<cluster.end;{
   if e:=step();e!=nil{return nil,e}
   child,e:=f.element(at,cluster.end)
   if e!=nil{return nil,e}
   if child.unknown||child.end<=at||child.data>child.end{return nil,ErrNoIndex}
   at=child.end
   if child.id==idCluster{return nil,errInvalid}
   if child.id==idClusterTimestamp{
    if clock{return nil,errInvalid}
    raw,e:=f.payload(child,idClusterTimestamp,8);if e!=nil{return nil,e}
    timestamp,e=unsigned(raw);if e!=nil{return nil,e}
    clock=true;continue
   }
   if child.id!=idBlockGroup&&child.id!=idSimpleBlock{continue}
   payload,e:=scanBlockPayload(f,child)
   if e!=nil{return nil,e}
   if payload.end-payload.data<4{return nil,errInvalid}
   head,e:=f.span(payload.data,min(payload.end-payload.data,11))
   if e!=nil{return nil,e}
   track,width,e:=blockTrack(head)
   if e!=nil||track==0||len(head)<width+3{return nil,errInvalid}
   if track!=number{continue}
   if !clock||child.end-child.data>maxBlock||len(result)>=maxCount{return nil,ErrNoIndex}
   relative:=int64(int16(binary.BigEndian.Uint16(head[width:])))
   ticks:=timestamp
   if relative<0{
    if uint64(-relative)>ticks{return nil,errInvalid}
    ticks-=uint64(-relative)
   }else{
    if uint64(relative)>^uint64(0)-ticks{return nil,errInvalid}
    ticks+=uint64(relative)
   }
   n:=max(child.end-child.start,min(int64(maxHeader),m.size-child.start))
   raw,e:=f.span(child.start,n);if e!=nil{return nil,e}
   block,e:=decoder.parse(ctx,cueBlock{time:ticks},child.start,raw,child.start)
   if e!=nil{return nil,e}
   result=append(result,block)
  }
  if !clock{return nil,errInvalid}
 }
 if e:=ctx.Err();e!=nil{return nil,e}
 if len(result)==0{return nil,ErrNoIndex}
 slices.SortStableFunc(result,func(a,b Block)int{return cmp.Compare(a.Start,b.Start)})
 return result,nil
}

// Inspect only BlockGroup field headers to identify its track. Video
// BlockGroups may be far larger than the maximum subtitle block.
func scanBlockPayload(f *file,group element)(element,error){
 if group.id==idSimpleBlock{return group,nil}
 var block element
 durationSeen:=false
 for at,walked:=group.data,0;at<group.end;walked++{
  if f.ctx.Err()!=nil{return element{},f.ctx.Err()}
  if walked>=maxTopLevel{return element{},ErrNoIndex}
  field,e:=f.element(at,group.end);if e!=nil{return element{},e}
  if field.unknown||field.end<=at||field.data>field.end{return element{},errInvalid}
  at=field.end
  switch field.id{
  case idBlock:
   if block.id!=0{return element{},errInvalid}
   block=field
  case idBlockDuration:
   if durationSeen{return element{},errInvalid}
   durationSeen=true
  }
 }
 if block.id==0{return element{},errInvalid}
 return block,nil
}
