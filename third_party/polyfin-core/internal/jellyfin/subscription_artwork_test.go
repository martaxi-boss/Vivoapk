package jellyfin

import (
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/playback"
)

func TestSubscriptionArtworkTag(t *testing.T) {
	s := playback.NewSigner([]byte("fixture signing key for artwork"))
	device := accounts.ID{1}
	item := accounts.ID{2}
	now := time.Unix(artworkBucket*100, 0)
	tag := signedArtworkTag(s, now, device, item.String(), "poster-tag")
	raw, bound, ok := verifyArtworkTag(s, now, item.String(), tag)
	if !ok || raw != "poster-tag" || bound != device {
		t.Fatal("signed artwork did not round-trip")
	}
	for _, attempt := range []struct{item, tag string; now time.Time}{
		{accounts.ID{3}.String(), tag, now},
		{item.String(), strings.Replace(tag, "poster-tag", "other-tag", 1), now},
		{item.String(), tag, now.Add(24*time.Hour)},
		{item.String(), "poster-tag", now},
	} {
		if _, _, valid := verifyArtworkTag(s, attempt.now, attempt.item, attempt.tag); valid {
			t.Fatal("invalid artwork proof accepted")
		}
	}
}
