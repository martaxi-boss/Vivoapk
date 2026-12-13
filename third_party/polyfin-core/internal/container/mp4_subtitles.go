// Indexed MP4 Timed Text (tx3g), extending Polyfin's MP4 box, track and
// time-table reader. Reuses its bounded range grouping/Block contract.
// Nonfragmented, single sample description, unit-rate simple edit lists.
package container

import (
 "cmp"
 "context"
 "encoding/binary"
 "errors"
 "slices"
 "strings"
 "time"
 "unicode/utf16"
 "unicode/utf8"
)

type mp4TextSample struct {
 at int64
 size int
 start,end time.Duration
}
type mp4TextGroup struct {
 start,end int64
 first,last int
}
// MP4TextTrack contains only the validated locations/times, not A/V.
type MP4TextTrack struct {
 samples []mp4TextSample
 groups []mp4TextGroup
}

// MP4TextIndex keeps a bounded reader and validated track IDs for a single
// nonfragmented MP4. It is local to one sequential index operation, not
// shared between requests. Sample tables are read one track at a time.
type MP4TextIndex struct {
	f *file
	tracks map[uint32]box
	mdats []box
	movieScale uint32
}

// OpenMP4TextIndex reuses the native MP4 box reader. Only the container's
// index and header windows are needed; it never scans the media body.
func OpenMP4TextIndex(ctx context.Context, r Reader, size int64) (*MP4TextIndex, error) {
	if size < 8 {
		return nil, ErrNoIndex
	}
	f := &file{ctx:ctx, r:r, size:size, window:window}
	var moov box
	var mdats []box
	for pos, walked := int64(0), 0; pos < size; walked++ {
		if err := ctx.Err(); err != nil { return nil, err }
		if walked >= maxTopLevel { return nil, ErrNoIndex }
		b, err := f.box(pos, size)
		if err != nil { return nil, err }
		switch b.typ {
		case "moov":
			if moov.typ != "" { return nil, errInvalid }
			moov = b
		case "mdat":
			mdats = append(mdats, b)
		case "moof":
			return nil, ErrNoIndex
		}
		pos = b.end
	}
	if moov.typ == "" || len(mdats) == 0 { return nil, ErrNoIndex }
	scale, traks, err := mp4MovieTracks(f, moov)
	if err != nil { return nil, err }
	if scale == 0 || len(traks) > 128 { return nil, errInvalid }
	index := &MP4TextIndex{f:f, tracks:make(map[uint32]box,len(traks)), mdats:mdats, movieScale:scale}
	for _, trak := range traks {
		id, err := mp4TextTrackID(f, trak)
		if err != nil { return nil, err }
		if _, exists := index.tracks[id]; id == 0 || exists { return nil, errInvalid }
		index.tracks[id] = trak
	}
	return index, nil
}

// Track locates a single tx3g track by the demuxer's tkhd ID, not its
// position in the list of streams. No other track may substitute for it.
func (m *MP4TextIndex) Track(id uint32, maxSamples int, maxTime time.Duration) (*MP4TextTrack, error) {
	if id == 0 || maxSamples <= 0 || maxSamples > maxBlocks || maxTime <= 0 || maxTime > time.Duration(1<<62) { return nil, ErrNoIndex }
	if err := m.f.ctx.Err(); err != nil { return nil, err }
	chosen, ok := m.tracks[id]
	if !ok { return nil, ErrNoIndex }
	tr, err := readTrak(m.f, chosen)
	if err != nil { return nil, err }
	if !tr.hasStbl || tr.timescale == 0 || tr.handler != "sbtl" && tr.handler != "subt" && tr.handler != "text" { return nil, ErrNoIndex }
	return readMP4TextSamples(m.f, tr, m.movieScale, m.mdats, maxSamples, maxTime)
}

func OpenMP4TextTrack(ctx context.Context, r Reader, size int64, id uint32, maxSamples int, maxTime time.Duration) (*MP4TextTrack, error) {
	index, err := OpenMP4TextIndex(ctx,r,size)
	if err != nil { return nil, err }
	return index.Track(id,maxSamples,maxTime)
}

func mp4TextTrackID(f *file,trak box)(uint32,error){
 var number uint32
 found:=false
 e:=f.boxes(trak,func(b box)error{
  if b.typ!="tkhd"{return nil}
  if found{return errInvalid};found=true
  raw,e:=f.boxData(b,maxHeaderBox);if e!=nil{return e}
  if len(raw)<16{return errInvalid}
  at:=12
  switch raw[0]{case 0:case 1:at=20;default:return errInvalid}
  if len(raw)<at+4{return errInvalid}
  number=binary.BigEndian.Uint32(raw[at:]);return nil
 })
 if e!=nil{return 0,e}
 if !found||number==0{return 0,errInvalid}
 return number,nil
}

// Stricter than video sync lookup: every entry of a text table must
// agree, since a partial subtitle index would silently lose dialogue.
func mp4TextTable(raw []byte,typ string,width int)([]byte,error){
 if len(raw)<8||binary.BigEndian.Uint32(raw)!=0{return nil,errInvalid}
 entries,e:=table(raw,typ,width)
 if e!=nil{return nil,e}
 if len(entries)!=len(raw)-8{return nil,errInvalid}
 return entries,nil
}

type mp4TextEdit struct{delay,from,to time.Duration}
func textEdit(raw []byte,mediaScale,movieScale uint32,maxTime time.Duration)(mp4TextEdit,error){
 edit:=mp4TextEdit{to:maxTime}
 if raw==nil{return edit,nil}
 if len(raw)<8||raw[0]>1||raw[1]!=0||raw[2]!=0||raw[3]!=0{return edit,errInvalid}
 width:=12;if raw[0]==1{width=20}
 entries,e:=table(raw,"elst",width);if e!=nil{return edit,e}
 if len(entries)!=len(raw)-8||len(entries)==0{return edit,errInvalid}
 shown:=false
 for entry:=range slices.Chunk(entries,width){
  var ticks uint64;var media int64
  if width==12{ticks=uint64(binary.BigEndian.Uint32(entry));media=int64(int32(binary.BigEndian.Uint32(entry[4:])))}else{ticks=binary.BigEndian.Uint64(entry);media=int64(binary.BigEndian.Uint64(entry[8:]))}
  if ticks>uint64(maxTicks)||binary.BigEndian.Uint32(entry[width-4:])!=0x00010000||shown{return edit,ErrNoIndex}
  length,e:=duration(int64(ticks),movieScale);if e!=nil||length<0||length>maxTime{return edit,errInvalid}
  if media==emptyEdit{
   if length>maxTime-edit.delay{return edit,errInvalid}
   edit.delay+=length;continue
  }
  if media<0||media>maxTicks{return edit,errInvalid}
  from,e:=duration(media,mediaScale);if e!=nil||from<0||from>maxTime||length>maxTime-from||length>maxTime-edit.delay{return edit,errInvalid}
  if length==0{return edit,ErrNoIndex}
  edit.from,edit.to=from,from+length;shown=true
 }
 if !shown{return edit,ErrNoIndex}
 return edit,nil
}

func readMP4TextSamples(f *file,tr track,movieScale uint32,mdats []box,maxSamples int,maxTime time.Duration)(*MP4TextTrack,error){
 tables:=map[string][]byte{}
 e:=f.boxes(tr.stbl,func(b box)error{
  switch b.typ{
  case "ctts","stz2":return ErrNoIndex
  case "stsd","stts","stsc","stsz","stco","co64":
   if _,exists:=tables[b.typ];exists{return errInvalid}
   // One table cannot exceed the number of subtitle samples. For
   // stsd reuse the existing small-header bound.
   limit:=int64(12+12*maxSamples)
   if b.typ=="stsd"{limit=maxHeaderBox}
   raw,e:=f.boxData(b,limit);if e!=nil{return e}
   tables[b.typ]=raw
  }
  return nil
 });if e!=nil{return nil,e}
 sd:=tables["stsd"]
 // One tx3g SampleEntry; reserved bytes followed by data_reference_index.
 if len(sd)<24||binary.BigEndian.Uint32(sd)!=0||binary.BigEndian.Uint32(sd[4:])!=1||uint64(binary.BigEndian.Uint32(sd[8:]))!=uint64(len(sd)-8)||string(sd[12:16])!="tx3g"||binary.BigEndian.Uint16(sd[22:24])!=1{return nil,ErrNoIndex}
 sz:=tables["stsz"]
 if len(sz)<12||binary.BigEndian.Uint32(sz)!=0{return nil,errInvalid}
 fixed,count:=binary.BigEndian.Uint32(sz[4:]),binary.BigEndian.Uint32(sz[8:])
 if count==0||uint64(count)>uint64(maxSamples){return nil,ErrNoIndex}
 if fixed==0&&len(sz)!=12+4*int(count)||fixed!=0&&len(sz)!=12{return nil,errInvalid}
 sizes:=make([]uint32,int(count))
 for i:=range sizes{
  sizes[i]=fixed
  if fixed==0{sizes[i]=binary.BigEndian.Uint32(sz[12+4*i:])}
  if sizes[i]<2||sizes[i]>maxBlock{return nil,errInvalid}
 }
 times,e:=mp4TextTable(tables["stts"],"stts",8);if e!=nil{return nil,e}
 deltas:=make([]uint32,0,len(sizes))
 for entry:=range slices.Chunk(times,8){
  n,delta:=binary.BigEndian.Uint32(entry),binary.BigEndian.Uint32(entry[4:])
  if n==0||uint64(n)>uint64(len(sizes)-len(deltas)){return nil,errInvalid}
  for range n{deltas=append(deltas,delta)}
 }
 if len(deltas)!=len(sizes){return nil,errInvalid}
 rawChunks,width,typ:=tables["stco"],4,"stco"
 if tables["co64"]!=nil{
  if rawChunks!=nil{return nil,errInvalid};rawChunks,width,typ=tables["co64"],8,"co64"
 }
 chunks,e:=mp4TextTable(rawChunks,typ,width);if e!=nil{return nil,e}
 chunkCount:=len(chunks)/width
 if chunkCount==0||chunkCount>len(sizes){return nil,errInvalid}
 mapping,e:=mp4TextTable(tables["stsc"],"stsc",12);if e!=nil{return nil,e}
 if len(mapping)==0||binary.BigEndian.Uint32(mapping)!=1{return nil,errInvalid}
 previous:=uint32(0)
 for entry:=range slices.Chunk(mapping,12){
  first,n,desc:=binary.BigEndian.Uint32(entry),binary.BigEndian.Uint32(entry[4:]),binary.BigEndian.Uint32(entry[8:])
  if first<=previous||uint64(first)>uint64(chunkCount)||n==0||uint64(n)>uint64(len(sizes))||desc!=1{return nil,errInvalid}
  previous=first
 }
 edit,e:=textEdit(tr.elst,tr.timescale,movieScale,maxTime);if e!=nil{return nil,e}
 result:=&MP4TextTrack{}
 index,run,dts:=0,0,int64(0)
 for chunk:=0;chunk<chunkCount;chunk++{
  if f.ctx.Err()!=nil{return nil,f.ctx.Err()}
  if run+12<len(mapping)&&binary.BigEndian.Uint32(mapping[run+12:])==uint32(chunk+1){run+=12}
  n:=int(binary.BigEndian.Uint32(mapping[run+4:]))
  if n>len(sizes)-index{return nil,errInvalid}
  var off uint64
  if width==4{off=uint64(binary.BigEndian.Uint32(chunks[chunk*width:]))}else{off=binary.BigEndian.Uint64(chunks[chunk*width:])}
  for range n{
   bytes:=uint64(sizes[index])
   if off>uint64(f.size)||bytes>uint64(f.size)-off{return nil,errInvalid}
   at,end:=int64(off),int64(off+bytes)
   inside:=false
   for _,mdat:=range mdats{if at>=mdat.data&&end<=mdat.end{inside=true;break}}
   if !inside{return nil,errInvalid}
   from,e:=duration(dts,tr.timescale);if e!=nil{return nil,e}
   dts+=int64(deltas[index])
   to,e:=duration(dts,tr.timescale);if e!=nil||from<0||to<from||to>maxTime{return nil,errInvalid}
   // Empty edit delays the track. Clip to the media edit rather than
   // moving the first nonempty subtitle to time zero. Ignore final
   // zero-duration clear samples (common in FFmpeg MP4 output).
   from,to=max(from,edit.from),min(to,edit.to)
   if from<to{
    result.samples=append(result.samples,mp4TextSample{at:at,size:int(bytes),start:edit.delay+from-edit.from,end:edit.delay+to-edit.from})
   }
   off+=bytes;index++
  }
 }
 if index!=len(sizes)||len(result.samples)==0{return nil,ErrNoIndex}
 slices.SortFunc(result.samples,func(a,b mp4TextSample)int{return cmp.Compare(a.at,b.at)})
 var fetched int64
 for i,s:=range result.samples{
  end:=s.at+int64(s.size)
  if i>0&&s.at<result.samples[i-1].at+int64(result.samples[i-1].size){return nil,errInvalid}
  if n:=len(result.groups);n>0{
   g:=&result.groups[n-1]
   if s.at-g.end<=maxGap&&end-g.start<=maxSpan{
    fetched+=end-g.end;g.end=end;g.last=i+1
    if fetched>maxFetched{return nil,ErrNoIndex}
    continue
   }
  }
  result.groups=append(result.groups,mp4TextGroup{s.at,end,i,i+1})
  fetched+=end-s.at
  if fetched>maxFetched{return nil,ErrNoIndex}
 }
 return result,nil
}

// Requests counts uncached single-range reads with no cache information.
func (t *MP4TextTrack) Requests() int {
	return len(t.groups)
}

// Span is the range the existing native subtitle fill may cache when a
// provider's request allowance cannot cover the scattered groups.
func (t *MP4TextTrack) Span() (int64,int64) {
	return t.groups[0].start, t.groups[len(t.groups)-1].end
}

func (t *MP4TextTrack) SingleRangeRequests(cached func(int64,int64) bool) int {
	n := 0
	for _, g := range t.groups {
		if !cached(g.start,g.end) { n++ }
	}
	return n
}

// Use the original maximum ranges per request, and keep each sequential
// multipart response below 8 MiB even when many ranges are adjacent.
const maxMP4TextBatchBytes = 8 << 20

func (t *MP4TextTrack) batches() [][]mp4TextGroup {
	var batches [][]mp4TextGroup
	for first := 0; first < len(t.groups); {
		last, bytes := first, int64(0)
		for last < len(t.groups) && last-first < maxRanges {
			n := t.groups[last].end-t.groups[last].start
			if bytes+n > maxMP4TextBatchBytes && last > first { break }
			bytes += n
			last++
		}
		batches = append(batches,t.groups[first:last])
		first = last
	}
	return batches
}

func (t *MP4TextTrack) MultiRangeRequests(cached func(int64,int64) bool) int {
	n := 0
	for _, batch := range t.batches() {
		for _, g := range batch {
			if !cached(g.start,g.end) { n++; break }
		}
	}
	return n
}

// Blocks retains the original bounded single-range path.
func (t *MP4TextTrack) Blocks(ctx context.Context, f Fetcher) ([]Block,error) {
	return t.blocks(ctx,f,false)
}

// BlocksRanges can use the native multipart reader. A host refusing
// multipart falls back to the same bounded single-range fetcher.
func (t *MP4TextTrack) BlocksRanges(ctx context.Context, f Fetcher) ([]Block,error) {
	return t.blocks(ctx,f,true)
}

func (t *MP4TextTrack) blocks(ctx context.Context, f Fetcher, multi bool) ([]Block,error) {
	blocks := make([]Block,0,len(t.samples))
	var decoded int64
	parse := func(g mp4TextGroup, raw []byte) error {
		if int64(len(raw)) != g.end-g.start { return errInvalid }
		for _, sample := range t.samples[g.first:g.last] {
			at := int(sample.at-g.start)
			text, err := decodeTX3G(raw[at:at+sample.size])
			if err != nil { return err }
			if len(text) == 0 { continue }
			decoded += int64(len(text))+48
			if decoded > maxDecoded { return errInvalid }
			blocks = append(blocks,Block{Start:sample.start,Duration:sample.end-sample.start,Data:[]byte(text)})
		}
		return nil
	}
	ranges, supported := f.(RangeFetcher)
	for _, batch := range t.batches() {
		if err := ctx.Err(); err != nil { return nil,err }
		if multi && supported && len(batch)>1 {
			asked := make([]Range,len(batch))
			for i,g := range batch { asked[i]=Range{Off:g.start,N:int(g.end-g.start)} }
			data,err := ranges.FetchRanges(ctx,asked)
			switch {
			case err == nil:
				if len(data)!=len(batch) { return nil,errInvalid }
				for i,g := range batch {
					if err := parse(g,data[i]); err != nil { return nil,err }
				}
				continue
			case errors.Is(err,ErrMultiRangeUnsupported):
				multi = false
			default:
				return nil,err
			}
		}
		for _,g := range batch {
			if err:=ctx.Err(); err!=nil { return nil,err }
			raw,err := f.Fetch(ctx,g.start,int(g.end-g.start))
			if err!=nil { return nil,err }
			if err:=parse(g,raw); err!=nil { return nil,err }
		}
	}
	slices.SortStableFunc(blocks,func(a,b Block)int{return cmp.Compare(a.Start,b.Start)})
	return blocks,nil
}

// 3GPP Timed Text samples begin with a 16-bit text byte count. A length
// of zero clears the screen. The remainder is optional modifier boxes.
// Keep text and line breaks, not proprietary layout/style attributes.
func decodeTX3G(raw []byte)(string,error){
 if len(raw)<2{return "",errInvalid}
 n:=int(binary.BigEndian.Uint16(raw));if n>len(raw)-2{return "",errInvalid}
 data:=raw[2:2+n]
 for rest:=raw[2+n:];len(rest)>0;{
  if len(rest)<8{return "",errInvalid}
  size:=uint64(binary.BigEndian.Uint32(rest))
  if size<8||size>uint64(len(rest)){return "",errInvalid}
  rest=rest[int(size):]
 }
 var text string
 if len(data)>=2&&(data[0]==0xfe&&data[1]==0xff||data[0]==0xff&&data[1]==0xfe){
  if len(data)%2!=0{return "",errInvalid}
  units:=make([]uint16,(len(data)-2)/2)
  for i:=range units{
   if data[0]==0xfe{units[i]=binary.BigEndian.Uint16(data[2+i*2:])}else{units[i]=binary.LittleEndian.Uint16(data[2+i*2:])}
  }
  text=string(utf16.Decode(units))
 }else{
  if !utf8.Valid(data){return "",errInvalid}
  text=strings.TrimPrefix(string(data),"\uFEFF")
 }
 if strings.ContainsRune(text,0){return "",errInvalid}
 return strings.ReplaceAll(strings.ReplaceAll(text,"\r\n","\n"),"\r","\n"),nil
}
