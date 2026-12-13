package playback

import (
	"testing"
	"github.com/moodiness/polyfin/internal/media"
)

func TestMP4TimedTextStableIDs(t *testing.T) {
	a:=media.Analysis{Format:"mov,mp4,m4a,3gp,3g2,mj2",Streams:[]media.Stream{
		{Index:0,ID:"0x1",Type:"video",Codec:"h264"},
		{Index:1,ID:"0x2",Type:"audio",Codec:"aac"},
		{Index:5,ID:"0x10",Type:"subtitle",Codec:"mov_text"},
		{Index:9,ID:"0x11",Type:"subtitle",Codec:"mov_text"},
	}}
	if !MP4TimedText(a)||!indexedStreams(a) {t.Fatal("MP4 text not recognized")}
	if id,ok:=mp4TextStreamID(a,9);!ok||id!=17 {t.Fatal("track ID mismatch",id,ok)}
	if _,ok:=mp4TextStreamID(a,2);ok {t.Fatal("ordinal guessed")}
	if _,ok:=mp4TextStreamID(a,1);ok {t.Fatal("audio selected")}
	a.Streams[2].ID="0x11"
	if _,ok:=mp4TextStreamID(a,9);ok {t.Fatal("ambiguous ID selected")}
	a.Streams[2].ID=""
	a.Streams[3].ID=""
	if MP4TimedText(a) {t.Fatal("missing IDs accepted")}
	a.Format="matroska,webm"; a.Streams[3].ID="0x11"
	if MP4TimedText(a) {t.Fatal("MP4 reader used for Matroska")}
}
