package playback

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/moodiness/polyfin/internal/container"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/source"
	"github.com/moodiness/polyfin/internal/subtitles"
)

// MP4 timed text extends only the original indexed subtitle mechanism.
// Use the same Source, version, shared reads, native track cache, range
// quotas and idle fills as Matroska. No FFmpeg process or media download
// is needed to extract the text.
const maxMP4TextSamples = 50_000
const maxMP4TextDuration = 240*time.Hour

func mp4TextID(stream media.Stream)(uint32,bool) {
	if stream.Type!="subtitle"||stream.Codec!="mov_text" { return 0,false }
	id,err:=strconv.ParseUint(strings.TrimSpace(stream.ID),0,32)
	return uint32(id),err==nil&&id!=0
}

// MP4TimedText reports a finite MP4/MOV analysis with an identifiable
// tx3g subtitle candidate. The actual container tables are verified before
// any external delivery is offered.
func MP4TimedText(analysis media.Analysis) bool {
	if matroska(analysis) { return false }
	formats:=strings.Split(analysis.Format,",")
	if !slices.Contains(formats,"mp4")&&!slices.Contains(formats,"mov") {return false}
	return slices.ContainsFunc(analysis.Streams,func(stream media.Stream)bool{
		_,ok:=mp4TextID(stream)
		return ok
	})
}

// mp4TextStreamID pairs by the demuxer's stable stream ID, never by
// language, subtitle position or a guessed track number. Ambiguity fails.
func mp4TextStreamID(analysis media.Analysis,stream int)(uint32,bool) {
	var id uint32
	for _,s:=range analysis.Streams {
		if s.Index!=stream {continue}
		n,ok:=mp4TextID(s)
		if !ok||id!=0 {return 0,false}
		id=n
	}
	if id==0 {return 0,false}
	matches:=0
	for _,s:=range analysis.Streams {
		n,err:=strconv.ParseUint(strings.TrimSpace(s.ID),0,32)
		if err==nil&&n==uint64(id) {matches++}
	}
	return id,matches==1
}

func mp4TextTrack(m *container.MP4TextIndex,analysis media.Analysis,stream int)(*container.MP4TextTrack,error) {
	id,ok:=mp4TextStreamID(analysis,stream)
	if !ok {return nil,ErrNotLocated}
	return m.Track(id,maxMP4TextSamples,maxMP4TextDuration)
}

type mp4TextCost struct {
	stream,single,multi int
}

func (s *Service) mp4TextLocations(ctx context.Context,version library.Version,analysis media.Analysis)(subtitleIndex,error) {
	src:=s.open(version)
	defer src.Release()
	cached:=func(start,end int64)bool{return src.Missing(source.Span{Off:start,End:end})==0}
	var costs []mp4TextCost
	err:=s.readSized(ctx,version,analysis,src,func(size int64)error{
		costs=nil
		m,e:=container.OpenMP4TextIndex(ctx,src,size)
		if e!=nil {return e}
		// Native MP4 index caps track headers. Keep the FFprobe side
		// bounded too, including a hostile analysis with duplicate IDs.
		if len(analysis.Streams)>128 {return container.ErrNoIndex}
		for _,stream:=range analysis.Streams {
			if _,ok:=mp4TextID(stream);!ok {continue}
			track,e:=mp4TextTrack(m,analysis,stream.Index)
			if lasting(e) {continue}
			if e!=nil {return e}
			costs=append(costs,mp4TextCost{stream.Index,track.SingleRangeRequests(cached),track.MultiRangeRequests(cached)})
		}
		return nil
	})
	result:=subtitleIndex{located:[]int{},awaiting:[]int{}}
	if errors.Is(err,container.ErrNoIndex)||errors.Is(err,container.ErrUnreadable) {return result,nil}
	if err!=nil {return subtitleIndex{},err}
	// Probe multipart support only if at least one track could benefit.
	// A single-range provider never receives unbounded scattered requests.
	multi:=false
	if slices.ContainsFunc(costs,func(c mp4TextCost)bool{return c.single>s.trackShare&&c.multi<=s.trackShare}) {
		multi,err=s.servesRanges(ctx,version,src)
		if err!=nil {return subtitleIndex{},err}
	}
	for _,c:=range costs {
		if c.single<=s.trackShare||(multi&&c.multi<=s.trackShare) {
			result.located=append(result.located,c.stream)
		} else {
			result.awaiting=append(result.awaiting,c.stream)
		}
	}
	slices.Sort(result.located)
	slices.Sort(result.awaiting)
	return result,nil
}

func (s *Service) readMP4TextBlocks(ctx context.Context,version library.Version,analysis media.Analysis,stream int)(Track,error) {
	src:=s.open(version)
	defer src.Release()
	defer s.noteRanges(version,src)
	var track *container.MP4TextTrack
	err:=s.readSized(ctx,version,analysis,src,func(size int64)error{
		m,e:=container.OpenMP4TextIndex(ctx,src,size)
		if e!=nil {return e}
		track,e=mp4TextTrack(m,analysis,stream)
		return e
	})
	if err!=nil {return Track{},err}
	cached:=func(start,end int64)bool{return src.Missing(source.Span{Off:start,End:end})==0}
	f:=newBoundedFetcher(src,s.trackShare)
	var blocks []container.Block
	if track.SingleRangeRequests(cached)>s.trackShare {
		if track.MultiRangeRequests(cached)>s.trackShare {return Track{},errTrackRequests}
		multi,e:=s.servesRanges(ctx,version,src)
		if e!=nil {return Track{},e}
		if !multi {return Track{},errTrackRequests}
		blocks,err=track.BlocksRanges(ctx,f)
	} else {
		blocks,err=track.Blocks(ctx,f)
	}
	if err!=nil {return Track{},err}
	data:=subtitles.SubRip(blockCues(blocks))
	if len(data)>maxTrackBytes {return Track{},fmt.Errorf("%w: %d bytes",errTrackFile,len(data))}
	return Track{Format:"srt",Data:data},nil
}
