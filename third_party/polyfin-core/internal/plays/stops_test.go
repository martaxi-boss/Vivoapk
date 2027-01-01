package plays

import (
	"testing"
	"time"
)

// titles lists the kinds of the changes told with their titles' names.
func titles(changes []Change) []string {
	var found []string
	for _, c := range changes {
		found = append(found, c.Kind+" "+c.Playback.Title.Name)
	}
	return found
}

// A stop of a title the device does not play, as after Polyfin restarted,
// is told as a playback that played nothing, with what the report tells,
// once: the same stop again tells nothing more.
func TestAStopOfWhatTheDeviceDoesNotPlayIsToldOnce(t *testing.T) {
	t.Parallel()
	c := newClock()
	tracker, told := c.tracker(t)
	stop := report(ReportStop, movie, 40*time.Minute, false, DirectPlay)
	stop.Sent = 5000
	tracker.Report(stop)
	c.advance(time.Second)
	tracker.Report(stop)
	if want := []string{Stopped + " Night Train"}; !equal(titles(*told), want) {
		t.Fatalf("told %v, want %v", titles(*told), want)
	}
	p := (*told)[0].Playback
	if p.Played != 0 || p.Sent != 0 || p.Position != 40*time.Minute || p.Method != DirectPlay || p.DeviceName != "Phone" ||
		!p.Started.Equal(p.Ended) || !(*told)[0].At().Equal(c.now.Add(-time.Second)) {
		t.Errorf("the stop told: %+v", p)
	}
}

// A stop of the title the device played before another ends nothing: the
// title it plays plays on, and its own stop is told once.
func TestALateStopOfTheTitleBeforeEndsNothing(t *testing.T) {
	t.Parallel()
	c := newClock()
	tracker, told := c.tracker(t)
	tracker.Report(report(ReportStart, movie, 0, false, ""))
	c.advance(10 * time.Second)
	tracker.Report(report(ReportStart, other, 0, false, ""))
	c.advance(10 * time.Second)
	tracker.Report(report(ReportStop, movie, 10*time.Second, false, ""))
	tracker.Report(report(ReportProgress, movie, 10*time.Second, false, ""))
	if !tracker.Playing(other.Item) {
		t.Error("the title playing was ended by the late stop, or the last progress, of the one before")
	}
	c.advance(10 * time.Second)
	tracker.Report(report(ReportProgress, other, 20*time.Second, false, ""))
	tracker.Report(report(ReportStop, other, 20*time.Second, false, ""))
	want := []string{Started + " Night Train", Stopped + " Night Train", Started + " Morning Boat", Stopped + " Morning Boat"}
	if !equal(titles(*told), want) {
		t.Fatalf("told %v, want %v", titles(*told), want)
	}
	if played := (*told)[3].Playback.Played; played != 20*time.Second {
		t.Errorf("the title playing played %v, want 20s", played)
	}
}

// A stop of a playback Sweep ended is not told again.
func TestAStopAfterTheSweepIsNotToldAgain(t *testing.T) {
	t.Parallel()
	c := newClock()
	tracker, told := c.tracker(t)
	tracker.Report(report(ReportStart, movie, 0, false, ""))
	c.advance(StaleAfter)
	tracker.Sweep()
	c.advance(time.Minute)
	tracker.Report(report(ReportStop, movie, 0, false, ""))
	if want := []string{Started, Stopped}; !equal(kinds(*told), want) {
		t.Errorf("told %v, want %v", kinds(*told), want)
	}
}

// A progress report of the title a stop just ended, overtaking or trailing
// it, starts nothing, and leaves nothing to sweep; a start of it plays it
// anew, and so does a progress report a minute after the stop.
func TestAProgressTrailingItsStopStartsNothing(t *testing.T) {
	t.Parallel()
	c := newClock()
	tracker, told := c.tracker(t)
	tracker.Report(report(ReportStart, movie, 0, false, ""))
	c.advance(10 * time.Second)
	tracker.Report(report(ReportStop, movie, 10*time.Second, false, ""))
	c.advance(time.Second)
	tracker.Report(report(ReportProgress, movie, 10*time.Second, false, ""))
	c.advance(StaleAfter)
	tracker.Sweep()
	if want := []string{Started, Stopped}; !equal(kinds(*told), want) {
		t.Fatalf("told %v after a trailing progress, want %v", kinds(*told), want)
	}

	tracker.Report(report(ReportStart, movie, 0, false, ""))
	c.advance(10 * time.Second)
	tracker.Report(report(ReportStop, movie, 10*time.Second, false, ""))
	tracker.Report(report(ReportStart, movie, 10*time.Second, false, ""))
	if want := []string{Started, Stopped, Started, Stopped, Started}; !equal(kinds(*told), want) {
		t.Fatalf("told %v after a start following the stop, want %v", kinds(*told), want)
	}

	c.advance(10 * time.Second)
	tracker.Report(report(ReportStop, movie, 20*time.Second, false, ""))
	c.advance(trailingAfterEnd)
	tracker.Report(report(ReportProgress, movie, 20*time.Second, false, ""))
	if want := []string{Started, Stopped, Started, Stopped, Started, Stopped, Started}; !equal(kinds(*told), want) {
		t.Errorf("told %v after a progress a minute after the stop, want %v", kinds(*told), want)
	}
}

// Only a stop report holds back the progress reports after it: a playback
// Sweep ended starts again from the next one.
func TestAProgressAfterTheSweepStartsAgain(t *testing.T) {
	t.Parallel()
	c := newClock()
	tracker, told := c.tracker(t)
	tracker.Report(report(ReportStart, movie, 0, false, ""))
	c.advance(StaleAfter)
	tracker.Sweep()
	tracker.Report(report(ReportProgress, movie, 0, false, ""))
	if want := []string{Started, Stopped, Started}; !equal(kinds(*told), want) {
		t.Errorf("told %v, want %v", kinds(*told), want)
	}
}

// The playbacks ended are forgotten an hour after they ended.
func TestEndedPlaybacksAreForgotten(t *testing.T) {
	t.Parallel()
	c := newClock()
	tracker, _ := c.tracker(t)
	tracker.Report(report(ReportStart, movie, 0, false, ""))
	tracker.Report(report(ReportStop, movie, 0, false, ""))
	c.advance(forgetEndedAfter)
	tracker.Sweep()
	tracker.mu.Lock()
	defer tracker.mu.Unlock()
	if len(tracker.lastEnded) != 0 {
		t.Errorf("ended playbacks kept: %v", tracker.lastEnded)
	}
}
