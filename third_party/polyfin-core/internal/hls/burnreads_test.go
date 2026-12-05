package hls

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
)

// recorder is an HTTP server that serves files and records what it is
// asked: the path of a request for itself, the whole address of one for
// another host, which a client asks its proxy, and which it refuses, as
// Polyfin's loopback interface refuses it.
type recorder struct {
	*httptest.Server
	mu    sync.Mutex
	asked []string
}

func newRecorder(t *testing.T, files map[string]string) *recorder {
	t.Helper()
	r := &recorder{}
	r.Server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		own := req.URL.Host == "" || req.URL.Host == r.Listener.Addr().String()
		r.mu.Lock()
		if own {
			r.asked = append(r.asked, req.URL.Path)
		} else {
			r.asked = append(r.asked, req.URL.String())
		}
		r.mu.Unlock()
		body, ok := files[req.URL.Path]
		switch {
		case !own:
			http.Error(w, "another host", http.StatusForbidden)
		case !ok:
			http.NotFound(w, req)
		default:
			_, _ = w.Write([]byte(body))
		}
	}))
	r.Start()
	t.Cleanup(r.Close)
	return r
}

func (r *recorder) requests() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.asked)
}

// A picture subtitle file burned in is read as a PGS file or a VobSub
// pair, whatever its bytes: one that is a DASH manifest has FFmpeg open
// nothing it names, as served by itself or copied for the encoding.
func TestABurnedSubtitleFileOpensNothingItsBytesName(t *testing.T) {
	t.Parallel()
	ffmpeg, ffprobe := tools(t)
	video, keyframes := source(t, ffmpeg, ffprobe, "aac")
	manifest := func(other string) string {
		return `<?xml version="1.0" encoding="utf-8"?>
<MPD xmlns="urn:mpeg:dash:schema:mpd:2011" profiles="urn:mpeg:dash:profile:isoff-live:2011" type="static" mediaPresentationDuration="PT2.0S" minBufferTime="PT2.0S">
 <Period id="0" start="PT0.0S">
  <AdaptationSet id="0" contentType="video">
   <Representation id="0" mimeType="video/mp4" codecs="avc1.64000b" bandwidth="100000" width="176" height="144">
    <BaseURL>` + other + `/nvr/</BaseURL>
    <SegmentTemplate timescale="1000000" duration="2000000" initialization="init.m4s" media="chunk-$Number$.m4s" startNumber="1"/>
   </Representation>
  </AdaptationSet>
 </Period>
</MPD>
`
	}
	// The PGS file is read as served, no sentinel being added to what is
	// not one; the .idx file is copied as read, its .sub file missing.
	for _, file := range []string{"Movie.sup", "Pair.idx"} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			other := newRecorder(t, nil)
			share := newRecorder(t, map[string]string{"/" + file: manifest(other.URL)})
			m, err := NewManager(ffmpeg, t.TempDir(), slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			defer m.Close()
			if !slices.Contains(m.Encoders(), "libx264") {
				t.Skip("FFmpeg has no libx264")
			}
			remux := Remux{Input: video, Video: 0, Audio: 1, Format: FMP4, Plan: NewPlan(keyframes, 30*time.Second),
				Encode: &VideoEncoding{Encoder: "libx264", Level: "4.1", Width: 160, Height: 90, Bitrate: 1_000_000, FrameRate: 24,
					BurnFile: share.URL + "/" + file}}
			open := func(context.Context) (Remux, func(), error) { return remux, func() {}, nil }
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			if f, err := m.Segment(ctx, Key{Session: "session", Audio: 1, Format: FMP4}, open, 0); err == nil {
				f.Close()
			}
			if asked := other.requests(); len(asked) > 0 {
				t.Errorf("FFmpeg asked another host for %q", asked)
			}
			for _, asked := range share.requests() {
				if asked != "/"+file && asked != "/Pair.sub" {
					t.Errorf("the subtitle file's host was asked for %s", asked)
				}
			}
		})
	}
}
