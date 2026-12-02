// Finite fragmented ISO BMFF track metadata, extending the existing
// Polyfin-derived box/track parser. No fragment or A/V download cache.
// Only self-contained fragments with verified local sample references
// and explicit base offsets/tfdt/trun timing are eligible.
package container

import(
 "context"
 "encoding/binary"
 "slices"
 "time"
)

type mp4Fragment struct{moof,mdat box}
type fragmentDefaults struct{
 description,duration,size,flags uint32
 base int64
 empty bool
}
type fragmentSample struct{
 at int64
 size,delta,flags uint32
 pts int64
}
type fragmentTrack struct{
 number uint32
 track track
 movieScale uint32
 defaults fragmentDefaults
 fragments []mp4Fragment
}
func openFragmentTrack(f *file,id uint32,text bool)(*fragmentTrack,error){
 var moov,mvex,pending box
 var fragments []mp4Fragment
 for pos,walked:=int64(0),0;pos<f.size;walked++{
  if f.ctx.Err()!=nil{return nil,f.ctx.Err()}
  if walked>=maxBlocks{return nil,ErrNoIndex}
  b,e:=f.box(pos,f.size);if e!=nil{return nil,e}
  pos=b.end
  switch b.typ{
  case "moov":
   if moov.typ!=""||pending.typ!=""||len(fragments)>0{return nil,errInvalid}
   moov=b
  case "moof":
   if moov.typ==""||pending.typ!=""{return nil,ErrNoIndex}
   pending=b
  case "mdat":
   if pending.typ==""{
    // Do not mistake a hybrid sample-table/fragment file for an
    // empty-initial-moov fragmented file.
    if b.end!=b.data{return nil,ErrNoIndex}
    continue
   }
   fragments=append(fragments,mp4Fragment{pending,b})
   pending=box{}
  }
 }
 if moov.typ==""||pending.typ!=""||len(fragments)==0{return nil,ErrNoIndex}
 scale,traks,e:=mp4MovieTracksMode(f,moov,true)
 if e!=nil{return nil,e}
 if scale==0{return nil,errInvalid}
 result:=&fragmentTrack{movieScale:scale,fragments:fragments}
 ids:=map[uint32]bool{}
 for _,trak:=range traks{
  number,e:=mp4TextTrackID(f,trak);if e!=nil{return nil,e}
  if ids[number]{return nil,errInvalid};ids[number]=true
  if id!=0&&number!=id{continue}
  tr,e:=readTrak(f,trak);if e!=nil{return nil,e}
  if id==0&&tr.handler!="vide"{continue}
  if result.number!=0{return nil,ErrNoIndex}
  result.number,result.track=number,tr
 }
 tr:=result.track
 if result.number==0||tr.timescale==0||!tr.hasStbl{return nil,ErrNoIndex}
 if text&&tr.handler!="sbtl"&&tr.handler!="subt"&&tr.handler!="text"{return nil,ErrNoIndex}
 if !text&&tr.handler!="vide"{return nil,ErrNoIndex}
 // The initial sample table must be empty. Every sample we promise
 // to locate has to be described by a fragment, not a hybrid table.
 var sd,sz []byte
 seen:=map[string]bool{}
 e=f.boxes(tr.stbl,func(b box)error{
  switch b.typ{
  case "stsd","stsz","stts","stsc","stco","co64","stss","ctts":
   if seen[b.typ]{return errInvalid};seen[b.typ]=true
   raw,e:=f.boxData(b,maxHeaderBox);if e!=nil{return e}
   switch b.typ{
   case "stsd":sd=raw
   case "stsz":sz=raw
   default:
    if len(raw)!=8||binary.BigEndian.Uint32(raw)!=0||binary.BigEndian.Uint32(raw[4:])!=0{return ErrNoIndex}
   }
  case "stz2":return ErrNoIndex
  }
  return nil
 })
 if e!=nil{return nil,e}
 if len(sz)!=12||binary.BigEndian.Uint32(sz)!=0||binary.BigEndian.Uint32(sz[4:])!=0||binary.BigEndian.Uint32(sz[8:])!=0{return nil,ErrNoIndex}
 if len(sd)<24||binary.BigEndian.Uint32(sd)!=0||binary.BigEndian.Uint32(sd[4:])!=1||uint64(binary.BigEndian.Uint32(sd[8:]))!=uint64(len(sd)-8)||binary.BigEndian.Uint16(sd[22:24])!=1{return nil,ErrNoIndex}
 if text&&!mp4TextDescription(sd)||!text&&string(sd[12:16])=="encv"{return nil,ErrNoIndex}
 e=f.boxes(moov,func(b box)error{
  if b.typ=="mvex"{if mvex.typ!=""{return errInvalid};mvex=b}
  return nil
 })
 if e!=nil{return nil,e}
 if mvex.typ==""{return nil,ErrNoIndex}
 haveDefaults:=false
 e=f.boxes(mvex,func(b box)error{
  if b.typ!="trex"{return nil}
  raw,e:=f.boxData(b,maxHeaderBox);if e!=nil{return e}
  if len(raw)!=24||binary.BigEndian.Uint32(raw)!=0{return errInvalid}
  if binary.BigEndian.Uint32(raw[4:])!=result.number{return nil}
  if haveDefaults{return errInvalid};haveDefaults=true
  result.defaults=fragmentDefaults{description:binary.BigEndian.Uint32(raw[8:]),duration:binary.BigEndian.Uint32(raw[12:]),size:binary.BigEndian.Uint32(raw[16:]),flags:binary.BigEndian.Uint32(raw[20:])}
  return nil
 })
 if e!=nil{return nil,e}
 if !haveDefaults||result.defaults.description!=1{return nil,ErrNoIndex}
 return result,nil
}

// tfhd's defaults override trex. Reject implicit offsets relative to
// another track's data: only explicit or default-base-is-moof is used.
func fragmentHeader(raw []byte,base fragmentDefaults,moof,size int64)(fragmentDefaults,error){
 if len(raw)<8||raw[0]!=0{return base,errInvalid}
 flags:=binary.BigEndian.Uint32(raw)
 const known=uint32(0x000001|0x000002|0x000008|0x000010|0x000020|0x010000|0x020000)
 if flags & ^known!=0{return base,ErrNoIndex}
 at:=8
 if flags&1!=0{
  if len(raw)<at+8||flags&0x020000!=0{return base,errInvalid}
  off:=binary.BigEndian.Uint64(raw[at:]);at+=8
  if off>uint64(size){return base,errInvalid}
  base.base=int64(off)
 }else if flags&0x020000!=0{base.base=moof}else{return base,ErrNoIndex}
 for _,field:=range []struct{flag uint32;out *uint32}{
  {2,&base.description},{8,&base.duration},{16,&base.size},{32,&base.flags},
 }{
  if flags&field.flag==0{continue}
  if len(raw)<at+4{return base,errInvalid}
  *field.out=binary.BigEndian.Uint32(raw[at:]);at+=4
 }
 if at!=len(raw)||base.description!=1{return base,ErrNoIndex}
 base.empty=flags&0x010000!=0
 return base,nil
}
func fragmentDecodeTime(raw []byte)(int64,error){
 if len(raw)<8||raw[1]!=0||raw[2]!=0||raw[3]!=0{return 0,errInvalid}
 switch raw[0]{
 case 0:
  if len(raw)==8{return int64(binary.BigEndian.Uint32(raw[4:])),nil}
 case 1:
  if len(raw)==12{v:=binary.BigEndian.Uint64(raw[4:]);if v<=uint64(maxTicks){return int64(v),nil}}
 }
 return 0,errInvalid
}

// Read trun entries one at a time; no allocation based on sample_count.
// Track positions must be inside this fragment's mdat. Signed data and
// composition offsets are checked before adding to their base.
func readFragmentRun(f *file,run box,defaults fragmentDefaults,mdat box,dts,dataAt *int64,remaining *int,firstRun bool,visit func(fragmentSample)error)error{
 raw,e:=f.boxData(run,min(int64(maxIndex),16+16*int64(*remaining)))
 if e!=nil{return e}
 if len(raw)<8||raw[0]>1{return errInvalid}
 flags:=binary.BigEndian.Uint32(raw)&0xffffff
 const known=uint32(0x000001|0x000004|0x000100|0x000200|0x000400|0x000800)
 if flags & ^known!=0||flags&4!=0&&flags&0x400!=0{return ErrNoIndex}
 count:=binary.BigEndian.Uint32(raw[4:])
 if count==0||uint64(count)>uint64(*remaining)||defaults.empty{return ErrNoIndex}
 pos:=8
 if flags&1!=0{
  if len(raw)<pos+4{return errInvalid}
  offset:=int64(int32(binary.BigEndian.Uint32(raw[pos:])));pos+=4
  if offset< -defaults.base||offset>f.size-defaults.base{return errInvalid}
  next:=defaults.base+offset
  if !firstRun&&next<*dataAt{return errInvalid}
  *dataAt=next
 }
 firstFlags:=defaults.flags
 if flags&4!=0{
  if len(raw)<pos+4{return errInvalid}
  firstFlags=binary.BigEndian.Uint32(raw[pos:]);pos+=4
 }
 width:=0
 for _,flag:=range []uint32{0x100,0x200,0x400,0x800}{if flags&flag!=0{width+=4}}
 if uint64(len(raw)-pos)!=uint64(count)*uint64(width){return errInvalid}
 *remaining-=int(count)
 for i:=uint32(0);i<count;i++{
  if f.ctx.Err()!=nil{return f.ctx.Err()}
  sample:=fragmentSample{at:*dataAt,size:defaults.size,delta:defaults.duration,flags:defaults.flags}
  if i==0{sample.flags=firstFlags}
  if flags&0x100!=0{sample.delta=binary.BigEndian.Uint32(raw[pos:]);pos+=4}
  if flags&0x200!=0{sample.size=binary.BigEndian.Uint32(raw[pos:]);pos+=4}
  if flags&0x400!=0{sample.flags=binary.BigEndian.Uint32(raw[pos:]);pos+=4}
  var cts int64
  if flags&0x800!=0{
   value:=binary.BigEndian.Uint32(raw[pos:]);pos+=4
   if raw[0]==0{cts=int64(value)}else{cts=int64(int32(value))}
  }
  if sample.size==0||sample.at<mdat.data||sample.at>mdat.end||int64(sample.size)>mdat.end-sample.at{return errInvalid}
  if *dts<0||*dts>maxTicks-int64(sample.delta){return errInvalid}
  sample.pts=*dts+cts
  if sample.pts< -maxTicks||sample.pts>maxTicks-int64(sample.delta){return errInvalid}
  if e=visit(sample);e!=nil{return e}
  *dts+=int64(sample.delta);*dataAt+=int64(sample.size)
 }
 return nil
}
func(index *fragmentTrack) samples(f *file,maxSamples int,visit func(fragmentSample)error)error{
 left:=maxSamples
 previous:=int64(-1)
 for _,fragment:=range index.fragments{
  if f.ctx.Err()!=nil{return f.ctx.Err()}
  found:=false
  e:=f.boxes(fragment.moof,func(traf box)error{
   if traf.typ!="traf"{return nil}
   var tfhd,tfdt box
   var runs []box
   e:=f.boxes(traf,func(b box)error{
    switch b.typ{
    case "tfhd":if tfhd.typ!=""{return errInvalid};tfhd=b
    case "tfdt":if tfdt.typ!=""{return errInvalid};tfdt=b
    case "trun":runs=append(runs,b)
    }
    return nil
   })
   if e!=nil{return e}
   if tfhd.typ==""{return errInvalid}
   raw,e:=f.boxData(tfhd,maxHeaderBox);if e!=nil{return e}
   if len(raw)<8{return errInvalid}
   if binary.BigEndian.Uint32(raw[4:])!=index.number{return nil}
   if found{return errInvalid};found=true
   defaults,e:=fragmentHeader(raw,index.defaults,fragment.moof.start,f.size)
   if e!=nil{return e}
   if len(runs)==0&&defaults.empty{return nil}
   if len(runs)==0||tfdt.typ==""{return ErrNoIndex}
   raw,e=f.boxData(tfdt,maxHeaderBox);if e!=nil{return e}
   dts,e:=fragmentDecodeTime(raw);if e!=nil{return e}
   if previous>=0&&dts<previous{return errInvalid}
   dataAt:=defaults.base
   for i,run:=range runs{
    if e=readFragmentRun(f,run,defaults,fragment.mdat,&dts,&dataAt,&left,i==0,visit);e!=nil{return e}
   }
   previous=dts
   return nil
  })
  if e!=nil{return e}
 }
 if left==maxSamples{return ErrNoIndex}
 return nil
}

func readFragmentedTextTrack(f *file,id uint32,maxSamples int,maxTime time.Duration)(*MP4TextTrack,error){
 index,e:=openFragmentTrack(f,id,true);if e!=nil{return nil,e}
 edit,e:=textEdit(index.track.elst,index.track.timescale,index.movieScale,maxTime);if e!=nil{return nil,e}
 result:=&MP4TextTrack{}
 e=index.samples(f,maxSamples,func(s fragmentSample)error{
  if s.size<2||s.size>maxBlock{return errInvalid}
  from,e:=duration(s.pts,index.track.timescale);if e!=nil{return e}
  to,e:=duration(s.pts+int64(s.delta),index.track.timescale)
  if e!=nil||from<0||to<from||to>maxTime{return errInvalid}
  from,to=max(from,edit.from),min(to,edit.to)
  if from<to{
   result.samples=append(result.samples,mp4TextSample{at:s.at,size:int(s.size),start:edit.delay+from-edit.from,end:edit.delay+to-edit.from})
  }
  return nil
 })
 if e!=nil{return nil,e}
 return finishMP4TextTrack(result)
}

// FragmentedKeyframes is a fallback only for finite MP4/MOV without
// a conventional sync table. Read actual sample sync flags and source
// timestamps; never construct a synthetic keyframe grid for copied video.
func FragmentedKeyframes(ctx context.Context,r Reader,size int64,maxTime time.Duration)([]time.Duration,error){
 if size<8||maxTime<=0||maxTime>time.Duration(1<<62){return nil,ErrNoIndex}
 f:=&file{ctx:ctx,r:r,size:size,window:window}
 index,e:=openFragmentTrack(f,0,false);if e!=nil{return nil,e}
 edit,e:=textEdit(index.track.elst,index.track.timescale,index.movieScale,maxTime);if e!=nil{return nil,e}
 var keys []time.Duration
 e=index.samples(f,maxKeyframes,func(s fragmentSample)error{
  if s.delta==0{return errInvalid}
  depends:=(s.flags>>24)&3
  if depends==3{return errInvalid}
  if s.flags&0x10000!=0||depends==1{return nil}
  at,e:=duration(s.pts,index.track.timescale);if e!=nil{return e}
  if at>maxTime{return errInvalid}
  if at>=edit.from&&at<edit.to{keys=append(keys,edit.delay+at-edit.from)}
  return nil
 })
 if e!=nil{return nil,e}
 if len(keys)==0{return nil,ErrNoIndex}
 slices.Sort(keys)
 return slices.Compact(keys),nil
}
