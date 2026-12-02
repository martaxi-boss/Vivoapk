// Fragmented MP4 splitter, adapted from Polyfin v0.100.1
// internal/hls/split.go. Copyright (c) 2026 moodiness and contributors;
// MIT, see third_party/polyfin/LICENSE. Keep the original fragment timing
// and track parsing, with the connector's existing per-fragment RAM bound.
package bridge

import (
 "bufio"
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "errors"
 "io"
 "time"
)

const vodVideoTimescale=90000

// splitMP4 reads a fragmented MP4 stream as FFmpeg writes it with
// frag_keyframe: ftyp and moov, which make the initialization segment, then
// a moof and an mdat for each video keyframe.
func splitMP4(r io.Reader, emit func(piece) error) error {
 in:=bufio.NewReaderSize(r,1<<16)
 var header,fragment []byte
 var video uint32
 var timescale uint64
 var keyframe,ends bool
 var at,end time.Duration
 for{
  box,kind,err:=mp4ReadBox(in)
  if errors.Is(err,io.EOF){
   if timescale==0||fragment!=nil{return io.ErrUnexpectedEOF}
   return nil
  }
  if err!=nil{return err}
  switch kind{
  case "ftyp":
   if len(header)!=0||timescale!=0{return errMediaFormat}
   header=box
  case "moov":
   if len(header)==0||timescale!=0||int64(len(header))+int64(len(box))>remuxSegmentMax{return errMediaFormat}
   video,timescale,err=mp4VideoTrack(box[8:])
   if err!=nil||video==0||timescale!=vodVideoTimescale{return errMediaFormat}
   audio,scale,err:=mp4MediaTrack(box[8:],"soun")
   if err!=nil||audio==0||audio==video||scale==0{return errMediaFormat}
   header=append(header,box...)
   if !validLiveInit(header){return errMediaFormat}
   if err=emit(piece{data:header,init:true,timescale:timescale});err!=nil{return err}
   header=nil
  case "moof":
   if timescale==0||fragment!=nil{return errMediaFormat}
   fragment=box
   var presentation,duration uint64
   presentation,keyframe=mp4FragmentStart(box[8:],video)
   duration,ends=mp4FragmentDuration(box[8:],video)
   // These timestamps come from a finite, authorized media job.
   // Reject overflow or times outside the existing duration bound.
   most:=uint64((vodMaxDuration+timestampOffset+time.Minute)/time.Second)*timescale
   if presentation>most||duration>most-presentation{return errMediaFormat}
   at=tsClockDuration(presentation,timescale)-timestampOffset
   end=tsClockDuration(presentation+duration,timescale)-timestampOffset
  case "mdat":
   if fragment==nil||int64(len(fragment))+int64(len(box))>remuxSegmentMax{return errMediaFormat}
   if err=emit(piece{data:append(fragment,box...),keyframe:keyframe,at:at,end:end,ends:ends});err!=nil{return err}
   fragment=nil
  }
 }
}

// mp4ReadBox reads a whole top-level box and returns its type.
func mp4ReadBox(in *bufio.Reader)([]byte,string,error){
 var head [8]byte
 if _,err:=io.ReadFull(in,head[:]);err!=nil{return nil,"",err}
 size:=uint64(binary.BigEndian.Uint32(head[:4]))
 // The one-fragment RAM limit is far below the extended-size range.
 // The selected FFmpeg output uses normal sized top-level boxes.
 if size<8||size>uint64(remuxSegmentMax){return nil,"",errMediaFormat}
 box:=make([]byte,int(size))
 copy(box,head[:])
 if _,err:=io.ReadFull(in,box[8:]);err!=nil{return nil,"",cut(err)}
 return box,string(head[4:]),nil
}

// mp4Children calls visit with the type and the content of each box in data.
func mp4Children(data []byte, visit func(kind string, content []byte)) {
	for len(data) >= 8 {
		size := uint64(binary.BigEndian.Uint32(data))
		start := uint64(8)
		if size == 1 && len(data) >= 16 {
			size, start = binary.BigEndian.Uint64(data[8:]), 16
		}
		if size < start || size > uint64(len(data)) {
			return
		}
		visit(string(data[4:8]), data[start:size])
		data = data[size:]
	}
}

// mp4VideoTrack finds the video track of a moov's content: its id and the
// timescale of its media.
func mp4VideoTrack(moov []byte) (uint32, uint64, error) {
	return mp4MediaTrack(moov, "vide")
}

// mp4MediaTrack finds the first track of a moov's content whose handler is
// handler, vide or soun: its id and the timescale of its media.
func mp4MediaTrack(moov []byte, handler string) (uint32, uint64, error) {
	var id uint32
	var timescale uint64
	mp4Children(moov, func(kind string, trak []byte) {
		if kind != "trak" || timescale != 0 {
			return
		}
		var trackID uint32
		var scale uint64
		var handled bool
		mp4Children(trak, func(kind string, content []byte) {
			switch kind {
			case "tkhd":
				// Version 1 has 64-bit creation and modification times.
				if len(content) >= 24 && content[0] == 1 {
					trackID = binary.BigEndian.Uint32(content[20:])
				} else if len(content) >= 16 {
					trackID = binary.BigEndian.Uint32(content[12:])
				}
			case "mdia":
				mp4Children(content, func(kind string, content []byte) {
					switch kind {
					case "mdhd":
						if len(content) >= 24 && content[0] == 1 {
							scale = uint64(binary.BigEndian.Uint32(content[20:]))
						} else if len(content) >= 16 {
							scale = uint64(binary.BigEndian.Uint32(content[12:]))
						}
					case "hdlr":
						handled = len(content) >= 12 && string(content[8:12]) == handler
					}
				})
			}
		})
		if handled && scale > 0 {
			id, timescale = trackID, scale
		}
	})
	if timescale == 0 {
		if handler == "soun" {
			return 0, 0, errors.New("the output has no audio track")
		}
		return 0, 0, errors.New("the output has no video track")
	}
	return id, timescale, nil
}

// mp4FragmentStart returns the presentation time of the first mp4Sample of a
// moof's video track, and whether it is a sync mp4Sample.
func mp4FragmentStart(moof []byte, video uint32) (uint64, bool) {
	var presentation uint64
	var keyframe, found bool
	mp4Children(moof, func(kind string, traf []byte) {
		if kind != "traf" || found {
			return
		}
		var track uint32
		var defaultFlags uint32
		var hasDefault, seenRun bool
		var first mp4Sample
		var decodeTime uint64
		mp4Children(traf, func(kind string, content []byte) {
			switch kind {
			case "tfhd":
				track, defaultFlags, hasDefault = mp4TrackHeader(content)
			case "tfdt":
				if len(content) >= 12 && content[0] == 1 {
					decodeTime = binary.BigEndian.Uint64(content[4:])
				} else if len(content) >= 8 {
					decodeTime = uint64(binary.BigEndian.Uint32(content[4:]))
				}
			case "trun":
				if !seenRun {
					seenRun, first = true, mp4FirstSample(content)
				}
			}
		})
		if track != video {
			return
		}
		found = true
		presentation = uint64(max(int64(decodeTime)+first.offset, 0))
		flags, known := defaultFlags, hasDefault
		if first.flags != nil {
			flags, known = *first.flags, true
		}
		// A sync mp4Sample has sample_is_non_sync_sample clear.
		keyframe = known && flags&0x10000 == 0
	})
	return presentation, keyframe
}

// mp4TrackHeader reads a tfhd: the track id and the default mp4Sample flags.
func mp4TrackHeader(content []byte) (uint32, uint32, bool) {
	if len(content) < 8 {
		return 0, 0, false
	}
	flags := binary.BigEndian.Uint32(content) & 0xffffff
	track := binary.BigEndian.Uint32(content[4:])
	offset := 8
	for _, field := range []struct {
		flag uint32
		size int
	}{{0x01, 8}, {0x02, 4}, {0x08, 4}, {0x10, 4}} {
		if flags&field.flag != 0 {
			offset += field.size
		}
	}
	if flags&0x20 == 0 || len(content) < offset+4 {
		return track, 0, false
	}
	return track, binary.BigEndian.Uint32(content[offset:]), true
}

// mp4Sample is what a trun says of its first mp4Sample: its flags, if given,
// and its composition time offset.
type mp4Sample struct {
	flags  *uint32
	offset int64
}

// mp4FirstSample reads a trun's first mp4Sample.
func mp4FirstSample(content []byte) mp4Sample {
	var s mp4Sample
	if len(content) < 8 {
		return s
	}
	version := content[0]
	flags := binary.BigEndian.Uint32(content) & 0xffffff
	at := 8
	if flags&0x01 != 0 {
		at += 4
	}
	if flags&0x04 != 0 {
		if len(content) < at+4 {
			return s
		}
		value := binary.BigEndian.Uint32(content[at:]); s.flags = &value
		at += 4
	}
	// The first mp4Sample's fields, in order: duration, size, flags and
	// composition time offset, each present if its flag is set.
	for _, flag := range []uint32{0x100, 0x200, 0x400, 0x800} {
		if flags&flag == 0 {
			continue
		}
		if len(content) < at+4 {
			return s
		}
		value := binary.BigEndian.Uint32(content[at:])
		switch flag {
		case 0x400:
			if s.flags == nil {
				s.flags = &value
			}
		case 0x800:
			if version == 1 {
				s.offset = int64(int32(value))
			} else {
				s.offset = int64(value)
			}
		}
		at += 4
	}
	return s
}

// mp4FragmentDuration reads how long the samples of the video track in a
// moof's content last, in its timescale: the next fragment's first one
// decodes that much after this one's, and, both keyframes, is presented
// that much after it too, their composition offsets being the stream's
// delay. False when the moof does not tell every mp4Sample's duration.
func mp4FragmentDuration(moof []byte, video uint32) (uint64, bool) {
	var total uint64
	var found bool
	mp4Children(moof, func(kind string, traf []byte) {
		if kind != "traf" || found {
			return
		}
		var track, fallback uint32
		var hasFallback, runs bool
		known := true
		var sum uint64
		mp4Children(traf, func(kind string, content []byte) {
			switch kind {
			case "tfhd":
				track, fallback, hasFallback = mp4TrackDuration(content)
			case "trun":
				duration, ok := mp4RunDuration(content, fallback, hasFallback)
				sum, known, runs = sum+duration, known && ok, true
			}
		})
		if track == video {
			total, found = sum, runs && known
		}
	})
	return total, found
}

// mp4TrackDuration reads a tfhd: the track id and the default mp4Sample
// duration, if it tells one.
func mp4TrackDuration(content []byte) (uint32, uint32, bool) {
	if len(content) < 8 {
		return 0, 0, false
	}
	flags := binary.BigEndian.Uint32(content) & 0xffffff
	track := binary.BigEndian.Uint32(content[4:])
	offset := 8
	if flags&0x01 != 0 {
		offset += 8
	}
	if flags&0x02 != 0 {
		offset += 4
	}
	if flags&0x08 == 0 || len(content) < offset+4 {
		return track, 0, false
	}
	return track, binary.BigEndian.Uint32(content[offset:]), true
}

// mp4RunDuration reads how long a trun's samples last: each its own duration,
// or fallback, the track fragment's default, when known.
func mp4RunDuration(content []byte, fallback uint32, hasFallback bool) (uint64, bool) {
	if len(content) < 8 {
		return 0, false
	}
	flags := binary.BigEndian.Uint32(content) & 0xffffff
	count := uint64(binary.BigEndian.Uint32(content[4:]))
	if flags&0x100 == 0 {
		return count * uint64(fallback), hasFallback
	}
	at := uint64(8)
	for _, flag := range []uint32{0x01, 0x04} {
		if flags&flag != 0 {
			at += 4
		}
	}
	// Each mp4Sample's fields, in order: duration, size, flags and
	// composition time offset, each present if its flag is set.
	var size uint64
	for _, flag := range []uint32{0x100, 0x200, 0x400, 0x800} {
		if flags&flag != 0 {
			size += 4
		}
	}
	if uint64(len(content)) < at+count*size {
		return 0, false
	}
	var sum uint64
	for i := range count {
		sum += uint64(binary.BigEndian.Uint32(content[at+i*size:]))
	}
	return sum, true
}


// FFmpeg may vary the informational bitrate of copied AAC when probing
// another range of a TS file. Only normalize the two rate hints in the
// AAC DecoderConfigDescriptor and its btrt box. All decoder configuration,
// track IDs, timescales, sample descriptions and other bytes remain
// compared. Unknown descriptor layouts are left intact (fail closed).
func mp4Descriptor(data []byte)(byte,[]byte,bool){
 if len(data)<2{return 0,nil,false}
 tag,n:=data[0],0
 for i:=1;i<=4&&i<len(data);i++{
  n=n<<7|int(data[i]&127)
  if data[i]&128==0{
   if n>len(data)-i-1{return 0,nil,false}
   return tag,data[i+1:i+1+n],true
  }
 }
 return 0,nil,false
}
func mp4InitDigest(data []byte)[32]byte{
 normalized:=bytes.Clone(data)
 var walk func([]byte)
 walk=func(data []byte){
  mp4Children(data,func(kind string,c []byte){
   switch kind{
   case "moov","trak","mdia","minf","stbl":walk(c)
   case "stsd":if len(c)>=8{walk(c[8:])}
   case "mp4a":
    // FFmpeg writes a version-zero ISO audio sample entry here.
    if len(c)<28||binary.BigEndian.Uint16(c[8:10])!=0{return}
    mp4Children(c[28:],func(kind string,c []byte){
     switch kind{
     case "btrt":
      if len(c)==12{clear(c[4:12])}
     case "esds":
      if len(c)<4{return}
      tag,es,ok:=mp4Descriptor(c[4:])
      if !ok||tag!=3||len(es)<3||es[2]!=0{return}
      tag,config,ok:=mp4Descriptor(es[3:])
      if ok&&tag==4&&len(config)>=13&&config[0]==0x40{clear(config[5:13])}
     }
    })
   }
  })
 }
 walk(normalized)
 return sha256.Sum256(normalized)
}
