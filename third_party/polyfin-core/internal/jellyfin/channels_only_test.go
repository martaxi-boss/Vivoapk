package jellyfin

import (
	"net/http/httptest"
	"testing"
)

func TestChannelsOnlyDisplayState(t *testing.T) {
	state := unsavedDisplayState()
	state.Custom = map[string]*string{"landing-livetv": new("programs"), "other": new("keep")}
	state.HomeSections = []homeSection{{Index: 1, Type: 4}, {Index: 8, Type: 8}, {Index: 9, Type: 3}}
	got := channelsOnlyDisplayState(state)
	if got.Custom["landing-livetv"] == nil || *got.Custom["landing-livetv"] != "channels" || *got.Custom["other"] != "keep" {
		t.Fatal("channel landing preference or unrelated preference lost")
	}
	want := map[int]int{0: 1, 1: 4, 4: 0, 5: 0, 6: 6, 8: 0, 9: 0}
	for _, section := range got.HomeSections {
		if kind, ok := want[section.Index]; ok {
			if section.Type != kind {
				t.Fatalf("section %d = %d, want %d", section.Index, section.Type, kind)
			}
			delete(want, section.Index)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing home sections: %v", want)
	}
	h := &Handler{Options: Options{ChannelsOnly: true}}
	if h.recordable() {
		t.Fatal("recording must be disabled even without DVR service")
	}
}

// The query alone distinguishes the paged listing from the native lineup.
func TestChannelsOnlyPagedListing(t *testing.T) {
	const observed = "/LiveTv/Channels?StartIndex=0&Fields=PrimaryImageAspectRatio&EnableImageTypes=Primary"
	for _, tc := range []struct {
		path string
		want bool
	}{
		{observed, true},
		{"/LiveTv/Channels?startindex=100&fields=primaryimageaspectratio&enableimagetypes=primary", true},
		{observed + "&Limit=25", false},
		{observed + "&Limit=0", false},
		{observed + "&Limit=-1", false},
		{observed + "&AddCurrentProgram=true", false},
		{observed + "&AddCurrentProgram=false", false},
		{"/LiveTv/Channels", false},
		{"/LiveTv/Channels?StartIndex=0", false},
		{"/LiveTv/Channels?StartIndex=0&Fields=MediaSources&EnableImageTypes=Primary", false},
	} {
		if got := channelsOnlyPagedListing(httptest.NewRequest("GET", tc.path, nil)); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.path, got, tc.want)
		}
	}
}
