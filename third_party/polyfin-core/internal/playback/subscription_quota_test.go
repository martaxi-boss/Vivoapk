package playback

import (
	"context"
	"errors"
	"testing"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/iptv"
	"github.com/moodiness/polyfin/internal/library"
)

func TestSubscriptionQuotaAcrossOrigins(t *testing.T) {
	normal, smart, other := accounts.ID{1}, accounts.ID{2}, accounts.ID{3}
	sub, otherSub := accounts.ID{10}, accounts.ID{11}
	s := &Service{}
	s.LiveSources(func(_ context.Context, source accounts.ID) (iptv.Limit,error) {
		group:=sub
		if source==other {group=otherSub}
		return iptv.Limit{Connections:1,Subscription:group},nil
	},nil)
	version:=func(n byte,source accounts.ID,kind string) library.Version {
		return library.Version{ID:accounts.ID{n},Origin:library.Origin{Addon:source,Type:kind,ID:iptv.IDPrefix+"fixture"}}
	}
	v:=version(20,normal,"movie")
	first,err:=s.Hold(t.Context(),v)
	if err!=nil{t.Fatal(err)}
	defer first()
	segment,err:=s.Hold(t.Context(),v)
	if err!=nil{t.Fatal("same version reserved twice",err)}
	defer segment()
	if release,err:=s.Hold(t.Context(),version(21,smart,"series"));!errors.Is(err,ErrSlotsInUse){
		if release!=nil{release()}
		t.Fatalf("second assigned origin not refused: %v",err)
	}
	if release,err:=s.holdCommercial(t.Context(),version(22,smart,"tv"));!errors.Is(err,ErrSlotsInUse){
		if release!=nil{release()}
		t.Fatalf("segmented live playback not refused: %v",err)
	}
	release,err:=s.Hold(t.Context(),version(23,other,"movie"))
	if err!=nil{t.Fatal("another subscription incorrectly limited",err)}
	release()
	// The original accounting must release an unused reservation so a
	// different DNS can start after Stop, without affecting another account.
	segment()
	first()
	if after, err := s.Hold(t.Context(), version(24, smart, "movie")); err != nil {
		t.Fatalf("subscription reservation not reusable after release: %v", err)
	} else {
		after()
	}
}
