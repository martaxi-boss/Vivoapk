package plays

import (
	"io"
	"log/slog"
	"testing"
	"time"
)

// What the server receives is kept by day as it is flushed, nothing while
// the history is off, and swept with the playbacks; everyone's statistics
// sum the days of their period, one user's tell none.
func TestReceivedBytesAreKeptByDay(t *testing.T) {
	t.Parallel()
	h := newHistoryHarness(t)
	counted := int64(0)
	days := NewReceivedDays(h.db, func() int64 { return counted }, h.store.Settings, slog.New(slog.NewTextHandler(io.Discard, nil)))
	now := h.now
	days.now = func() time.Time { return now }
	at := func(ago time.Duration, received int64) {
		t.Helper()
		now = h.now.Add(-ago)
		counted += received
		days.Flush(t.Context())
	}
	day := 24 * time.Hour
	at(40*day, 1000)
	at(3*day, 200)
	at(3*day-time.Minute, 30)
	at(3*day-2*time.Minute, 0)
	at(time.Hour, 4)
	setHistory := func(on bool) {
		t.Helper()
		settings := h.store.Settings()
		settings.PlaybackHistory = on
		if _, err := h.store.UpdateSettings(t.Context(), settings); err != nil {
			t.Fatal(err)
		}
	}
	setHistory(false)
	at(time.Minute, 50000)
	setHistory(true)
	at(0, 5)

	received := func(f Filter) *int64 {
		t.Helper()
		st, err := h.Statistics(t.Context(), f, Day, time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		return st.Received
	}
	if week := received(Filter{Since: h.now.Add(-7 * day)}); week == nil || *week != 239 {
		t.Errorf("the week received %v, want 239", week)
	}
	if all := received(Filter{}); all == nil || *all != 1239 {
		t.Errorf("everything received %v, want 1239", all)
	}
	if own := received(Filter{Since: h.now.Add(-7 * day), User: &h.alice.ID}); own != nil {
		t.Errorf("alice's week received %v, want nothing told", *own)
	}

	settings := h.store.Settings()
	settings.PlaybackHistoryDays = 30
	if _, err := h.store.UpdateSettings(t.Context(), settings); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Sweep(t.Context()); err != nil {
		t.Fatal(err)
	}
	if all := received(Filter{}); all == nil || *all != 239 {
		t.Errorf("after the sweep, everything received %v, want 239", all)
	}
}
