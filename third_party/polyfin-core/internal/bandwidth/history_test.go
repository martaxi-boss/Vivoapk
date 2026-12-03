package bandwidth

import (
	"testing"
	"time"
)

// Each span is told in its steps, MaxPoints at most.
func TestHistoryStepsOfEachSpan(t *testing.T) {
	t.Parallel()
	for _, span := range []struct {
		span, step time.Duration
		points     int
	}{
		{15 * time.Minute, 10 * time.Second, 90},
		{time.Hour, 10 * time.Second, 360},
		{6 * time.Hour, time.Minute, 360},
		{24 * time.Hour, 4 * time.Minute, 360},
	} {
		history := New().History(span.span, time.Unix(1_700_000_000, 0))
		if history.Step != span.step || len(history.Bytes) != span.points {
			t.Errorf("%v: %d steps of %v, want %d of %v", span.span, len(history.Bytes), history.Step, span.points, span.step)
		}
	}
}

// recorder sends bytes through a meter, sampling every second as Run
// does, on a clock the test moves on.
type recorder struct {
	clock clock
	ms    *Meters
	m     *Meter
}

func newRecorder() *recorder {
	// A minute's start, so that each step holds whole seconds of one rate.
	r := &recorder{clock: clock{now: time.Unix(1_700_000_040, 0)}}
	r.ms = New()
	r.ms.now = r.clock.read
	r.m = r.ms.Hold("play")
	r.ms.Sample()
	return r
}

// send counts perSecond bytes each second for d.
func (r *recorder) send(perSecond int, d time.Duration) {
	for range int(d / time.Second) {
		r.m.Add(perSecond)
		r.clock.now = r.clock.now.Add(time.Second)
		r.ms.Sample()
	}
}

// The steps tell what was counted during each, those before the first
// sample unrecorded.
func TestHistoryTellsEachStep(t *testing.T) {
	t.Parallel()
	r := newRecorder()
	r.send(1000, time.Hour)
	r.send(2000, time.Hour)
	now := r.clock.now

	hour := r.ms.History(time.Hour, now)
	if !hour.End.Equal(now) {
		t.Errorf("the hour ends at %v, want %v", hour.End, now)
	}
	for i, bytes := range hour.Bytes {
		if bytes != 20_000 {
			t.Fatalf("step %d of the last hour: %d bytes, want 20000", i, bytes)
		}
	}
	quarter := r.ms.History(15*time.Minute, now)
	if len(quarter.Bytes) != 90 || quarter.Bytes[0] != 20_000 || quarter.Bytes[89] != 20_000 {
		t.Errorf("the last 15 minutes: %v", quarter.Bytes)
	}

	six := r.ms.History(6*time.Hour, now)
	var total int64
	for i, bytes := range six.Bytes {
		want := int64(-1)
		switch {
		case i >= 300:
			want = 120_000
		case i >= 240:
			want = 60_000
		}
		if bytes != want {
			t.Fatalf("minute %d of 6 hours: %d bytes, want %d", i, bytes, want)
		}
		total += max(bytes, 0)
	}
	if want := int64(3600*1000 + 3600*2000); total != want {
		t.Errorf("6 hours total %d bytes, want %d", total, want)
	}
}

// The rings roll over: a day later, the last day is still told whole, and
// a pause of the server is a gap of unrecorded steps.
func TestHistoryRollsOverAndTellsGaps(t *testing.T) {
	t.Parallel()
	r := newRecorder()
	r.send(500, 25*time.Hour)
	day := r.ms.History(24*time.Hour, r.clock.now)
	for i, bytes := range day.Bytes {
		if bytes != 4*60*500 {
			t.Fatalf("step %d of the day: %d bytes, want %d", i, bytes, 4*60*500)
		}
	}
	// Asleep for 20 minutes: nothing is sampled.
	r.clock.now = r.clock.now.Add(20 * time.Minute)
	r.send(500, 10*time.Minute)
	hour := r.ms.History(time.Hour, r.clock.now)
	gaps := 0
	for _, bytes := range hour.Bytes {
		if bytes == -1 {
			gaps++
		}
	}
	if gaps != 120 {
		t.Errorf("%d steps unrecorded in the last hour, want 120 for 20 minutes asleep", gaps)
	}
	if last := hour.Bytes[len(hour.Bytes)-1]; last != 5000 {
		t.Errorf("the last step: %d bytes, want 5000", last)
	}
}

// In the last minute of a step of four, the day's first step still lies
// whole in the coarse ring: its margin of three minutes beyond the day is
// needed then.
func TestHistoryKeepsTheDayInAStepsLastMinute(t *testing.T) {
	t.Parallel()
	r := newRecorder()
	r.send(500, 25*time.Hour+110*time.Second)
	if into := r.clock.now.Unix() % 240; into < 180 {
		t.Fatalf("%d s into the step, want its last minute", into)
	}
	day := r.ms.History(24*time.Hour, r.clock.now)
	for i, bytes := range day.Bytes {
		if bytes != 4*60*500 {
			t.Fatalf("step %d of the day: %d bytes, want %d", i, bytes, 4*60*500)
		}
	}
}

// A Meters that is nil recorded nothing, and tells it.
func TestHistoryOfNoMeters(t *testing.T) {
	t.Parallel()
	var ms *Meters
	history := ms.History(time.Hour, time.Unix(1_700_000_000, 0))
	if len(history.Bytes) != 360 || history.Bytes[0] != -1 {
		t.Errorf("no meters: %v", history.Bytes)
	}
}

// Sampling records the history with no allocation: it runs every second.
//
//nolint:paralleltest // testing.AllocsPerRun counts the allocations of the whole process
func TestSampleDoesNotAllocate(t *testing.T) {
	r := newRecorder()
	if allocs := testing.AllocsPerRun(1000, func() {
		r.m.Add(1000)
		r.clock.now = r.clock.now.Add(time.Second)
		r.ms.Sample()
	}); allocs != 0 {
		t.Errorf("%v allocations per Sample", allocs)
	}
}
