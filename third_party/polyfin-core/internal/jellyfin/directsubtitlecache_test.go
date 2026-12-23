package jellyfin

import (
	"context"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/library"
	"github.com/moodiness/polyfin/internal/media"
	"github.com/moodiness/polyfin/internal/playback"
)

func TestDirectSubtitleDeliveryDoesNotWaitForRemuxSubtitleCache(t *testing.T) {
	ctx := t.Context()
	s := newTestServer(t, 10)
	hold, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Rollback(context.Background())
	if _, err := hold.Exec(ctx, "LOCK TABLE media_subtitles IN ACCESS EXCLUSIVE MODE"); err != nil {
		t.Fatal(err)
	}
	// These decisions can never consume remux-extracted text. A stale or
	// busy cache must not hold up PlaybackInfo on these direct paths.
	for i, test := range []struct {
		name     string
		delivery playback.SubtitleDelivery
		external bool
	}{
		{name: "embedded", delivery: playback.SubtitleDelivery{Method: "Embed", Format: "mov_text"}},
		{name: "disabled"},
		{name: "sidecar", delivery: playback.SubtitleDelivery{Method: "External", Format: "srt"}, external: true},
	} {
		duration := time.Hour
		analysis := media.Analysis{Duration: duration, Streams: []media.Stream{{Index: 0, Type: "subtitle", Codec: "mov_text"}}}
		streams := []playback.MediaStream{{Index: 0, Type: "Subtitle", Codec: "mov_text", IsExternal: test.external}}
		if test.external {
			streams[0].Codec = "subrip"
		}
		decision := playback.Decision{DirectPlay: true, Subtitles: map[int]playback.SubtitleDelivery{}}
		if test.delivery.Method != "" {
			decision.Subtitles[0] = test.delivery
		}
		started := time.Now()
		result := make(chan bool, 1)
		go func() {
			result <- s.handler.deliverable(ctx, decision, streams, library.Version{ID: accounts.ID{42, byte(i)}}, analysis, false)
		}()
		timer := time.NewTimer(2 * time.Second)
		select {
		case awaited := <-result:
			timer.Stop()
			t.Logf("%s delivery completed in %s with remux subtitle table locked", test.name, time.Since(started).Round(time.Microsecond))
			if awaited || decision.Subtitles[0] != test.delivery {
				t.Fatalf("%s: delivery changed or extraction queued", test.name)
			}
		case <-timer.C:
			_ = hold.Rollback(context.Background()) // release the failed test's worker before teardown
			<-result
			t.Fatalf("%s direct playback still awaited the unused remux subtitle table after %s", test.name, time.Since(started).Round(time.Millisecond))
		}
	}
}
