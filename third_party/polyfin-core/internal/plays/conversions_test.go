package plays

import (
	"bytes"
	"encoding/csv"
	"testing"
	"time"
)

// A playback converted for a while keeps what was converted at any time:
// an app switching audio track runs a conversion of the audio alone after
// one of both.
func TestAPlaybackKeepsWhatItsConversionsConverted(t *testing.T) {
	t.Parallel()
	c := newClock()
	tracker, told := c.tracker(t)
	audioOnly := report(ReportStart, movie, 0, false, Conversion)
	audioOnly.Converted = Converted{Audio: true}
	tracker.Report(audioOnly)
	c.advance(10 * time.Second)
	both := report(ReportProgress, movie, 10*time.Second, false, Conversion)
	both.Converted = Converted{Video: true, Audio: true}
	tracker.Report(both)
	c.advance(10 * time.Second)
	tracker.Report(report(ReportStop, movie, 20*time.Second, false, DirectStream))
	changes := *told
	if len(changes) != 2 || changes[0].Playback.Converted != (Converted{Audio: true}) {
		t.Fatalf("changes %+v, want a start converting the audio, then a stop", changes)
	}
	if p := changes[1].Playback; p.Method != Conversion || p.Converted != (Converted{Video: true, Audio: true}) {
		t.Errorf("the playback stopped as %q converting %+v, want a conversion of both", p.Method, p.Converted)
	}
}

// The history keeps whether a conversion converted the video and whether
// it converted the audio, and the statistics name the conversions by what
// they converted: the video, the audio alone, or, for those kept before
// Polyfin told them apart, a conversion with no detail.
func TestConversionsAreToldByWhatTheyConverted(t *testing.T) {
	t.Parallel()
	h := newHistoryHarness(t)
	start := h.now.Add(-2 * time.Hour)
	keep := func(title Title, played time.Duration, method string, converted Converted) {
		t.Helper()
		h.Record(t.Context(), Change{Kind: Stopped, Playback: Playback{User: h.alice.ID, UserName: "alice", App: "Web", DeviceName: "Phone",
			Title: title, Started: start, LastReport: start.Add(played), Ended: start.Add(played), Played: played, Method: method,
			Converted: converted}})
	}
	keep(movie, time.Hour, Conversion, Converted{Video: true, Audio: true})
	keep(other, 50*time.Minute, Conversion, Converted{Video: true})
	keep(pilot, 40*time.Minute, Conversion, Converted{Audio: true})
	keep(news, 30*time.Minute, DirectStream, Converted{})
	// A conversion kept before Polyfin told what it converted.
	if _, err := h.db.Exec(t.Context(), `INSERT INTO playback_history (user_id, item_id, kind, name, started_at, ended_at, played_seconds, method)
		VALUES ($1, $2, 'movie', 'Old', $3, $3, 1200, 'conversion')`, h.alice.ID, movie.Item, start); err != nil {
		t.Fatal(err)
	}

	st, err := h.Statistics(t.Context(), Filter{Since: h.now.Add(-24 * time.Hour)}, Day, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]Group{}
	for _, m := range st.Methods {
		methods[m.Name] = m
	}
	want := map[string]Group{
		VideoConversion: {Name: VideoConversion, Plays: 2, Played: 110 * time.Minute},
		AudioConversion: {Name: AudioConversion, Plays: 1, Played: 40 * time.Minute},
		Conversion:      {Name: Conversion, Plays: 1, Played: 20 * time.Minute},
		DirectStream:    {Name: DirectStream, Plays: 1, Played: 30 * time.Minute},
	}
	if len(methods) != len(want) {
		t.Errorf("methods %+v, want %+v", st.Methods, want)
	}
	for name, group := range want {
		if methods[name] != group {
			t.Errorf("method %s: %+v, want %+v", name, methods[name], group)
		}
	}

	entries, _, err := h.Entries(t.Context(), Filter{}, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	converted := map[string]*Converted{}
	for _, e := range entries {
		converted[e.Title.Name] = e.Converted
	}
	switch {
	case converted["Night Train"] == nil || *converted["Night Train"] != (Converted{Video: true, Audio: true}),
		converted["Pilot"] == nil || *converted["Pilot"] != (Converted{Audio: true}):
		t.Errorf("Night Train converted %+v, Pilot %+v; want both, then the audio alone", converted["Night Train"], converted["Pilot"])
	case converted["News"] != nil || converted["Old"] != nil:
		t.Errorf("News converted %+v, Old %+v; want neither told", converted["News"], converted["Old"])
	}

	var out bytes.Buffer
	if err := h.WriteCSV(t.Context(), &out, Filter{}); err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(&out).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	columns := map[string]int{}
	for i, name := range records[0] {
		columns[name] = i
	}
	rows := map[string][2]string{}
	for _, r := range records[1:] {
		rows[r[columns["title"]]] = [2]string{r[columns["video_converted"]], r[columns["audio_converted"]]}
	}
	if rows["Pilot"] != [2]string{"false", "true"} || rows["Old"] != [2]string{"", ""} {
		t.Errorf("CSV: Pilot %v, Old %v; want false/true, then nothing told", rows["Pilot"], rows["Old"])
	}
}
