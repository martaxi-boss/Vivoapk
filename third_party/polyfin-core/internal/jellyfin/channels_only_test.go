package jellyfin

import "testing"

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
