package bandwidth

import "time"

// The steps of the history and how far back it goes: an hour in steps of
// FineStep, a day in steps of CoarseStep. Spans past an hour are told in
// steps of whole minutes, MaxPoints at most.
const (
	FineStep   = 10 * time.Second
	CoarseStep = time.Minute
	// FineSpan and CoarseSpan are how far back each ring goes.
	FineSpan   = time.Hour
	CoarseSpan = 24 * time.Hour
	// MaxPoints bounds the steps History tells.
	MaxPoints = 360
)

// The rings keep one slot more than their span, the step under way, and
// the coarse ring three more, so that a day told in steps of four minutes
// still finds its first one.
const (
	fineSlots   = int(FineSpan/FineStep) + 1
	coarseSlots = int(CoarseSpan/CoarseStep) + 4
)

// slot is the bytes counted during the step numbered at: the step's start
// in Unix time divided by the step. A slot whose at is not the step asked
// was not recorded: the server was not running, or was asleep.
type slot struct {
	at    int64
	bytes int64
}

// history is what a Meters' total counted, step by step: in rings of
// fixed size, filled as Sample runs, with no allocation, and lost when the
// server stops. It is guarded by the lock of its Meters.
type history struct {
	fine   [fineSlots]slot
	coarse [coarseSlots]slot
	// last is the total at the last sample, started once one was taken.
	last    int64
	started bool
}

// record counts the bytes total grew by since the last sample in the
// steps of the instant before now, which they were counted up to.
func (h *history) record(now time.Time, total int64) {
	if !h.started {
		h.started, h.last = true, total
		// The steps under way are recorded from now on, even with nothing
		// counted.
		h.add(now, 0)
		return
	}
	h.add(now.Add(-time.Nanosecond), total-h.last)
	h.last = total
}

func (h *history) add(now time.Time, bytes int64) {
	addTo(h.fine[:], stepOf(now, FineStep), bytes)
	addTo(h.coarse[:], stepOf(now, CoarseStep), bytes)
}

// addTo adds bytes to the slot of step at in ring, which starts anew when
// it held an older step.
func addTo(ring []slot, at int64, bytes int64) {
	s := &ring[at%int64(len(ring))]
	if s.at != at {
		*s = slot{at: at}
	}
	s.bytes += bytes
}

// stepOf numbers the step of length step that t falls in.
func stepOf(t time.Time, step time.Duration) int64 {
	return t.Unix() / int64(step/time.Second)
}

// History is what meters counted over a span, step by step: Bytes, the
// oldest step first, each the bytes counted during its Step, or -1 for a
// step not recorded; End is when the last one ended, the start of the
// step under way, which is left out.
type History struct {
	Step  time.Duration
	End   time.Time
	Bytes []int64
}

// HistoryStep is the step History tells span in: FineStep for an hour or
// less, else whole minutes, as few as keep MaxPoints steps at most.
func HistoryStep(span time.Duration) time.Duration {
	if span <= FineSpan {
		return FineStep
	}
	minutes := (span + MaxPoints*CoarseStep - 1) / (MaxPoints * CoarseStep)
	return minutes * CoarseStep
}

// History tells what the meters' total counted over the span before now,
// up to CoarseSpan, in steps of HistoryStep(span). A nil Meters recorded
// nothing.
func (ms *Meters) History(span time.Duration, now time.Time) History {
	span = min(span, CoarseSpan)
	step := HistoryStep(span)
	end := stepOf(now, step)
	count := int(span / step)
	result := History{Step: step, End: time.Unix(end*int64(step/time.Second), 0), Bytes: make([]int64, count)}
	for i := range result.Bytes {
		result.Bytes[i] = -1
	}
	if ms == nil {
		return result
	}
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ring, base := ms.history.coarse[:], CoarseStep
	if step == FineStep {
		ring, base = ms.history.fine[:], FineStep
	}
	per := int64(step / base)
	first := (end - int64(count)) * per
	for i := range result.Bytes {
		for at := first + int64(i)*per; at < first+int64(i+1)*per; at++ {
			s := ring[at%int64(len(ring))]
			if s.at != at {
				continue
			}
			result.Bytes[i] = max(result.Bytes[i], 0) + s.bytes
		}
	}
	return result
}
