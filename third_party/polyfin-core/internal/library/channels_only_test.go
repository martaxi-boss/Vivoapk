package library

import (
	"context"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
)

func TestChannelsOnlyNoGuideDependency(t *testing.T) {
	s := &Service{}
	s.UseChannelsOnly()
	ctx := context.Background()
	if items, err := s.Guide(ctx, accounts.User{}, GuideQuery{}); err != nil || len(items) != 0 {
		t.Fatalf("disabled guide: %v, %v", items, err)
	}
	if err := s.RefreshGuides(ctx, true); err != nil {
		t.Fatal(err)
	}
	if icon, err := s.guideIcon(ctx, accounts.ID{}); err != nil || icon != "" {
		t.Fatalf("disabled guide icon: %q, %v", icon, err)
	}
}
