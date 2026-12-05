package plays

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moodiness/polyfin/internal/accounts"
)

// ReceivedFlushEvery is how often ReceivedDays keeps what was received:
// Polyfin stopping without a word loses that much at most.
const ReceivedFlushEvery = time.Minute

// ReceivedDays keeps the bytes the whole server receives from sources as
// daily totals, by UTC day, while the settings keep a playback history,
// for as many days (see History.Sweep). The bytes are those the source
// cache and the relays read from the sources (see playback.Service.
// CountReceived): what the cache already holds is read from it, and
// counts for nothing.
type ReceivedDays struct {
	db       *pgxpool.Pool
	counted  func() int64
	settings func() accounts.Settings
	logger   *slog.Logger
	now      func() time.Time

	mu sync.Mutex
	// kept is what counted told at the last flush.
	kept int64
}

// NewReceivedDays keeps in db what counted tells: the bytes received since
// Polyfin started, a total that only grows.
func NewReceivedDays(db *pgxpool.Pool, counted func() int64, settings func() accounts.Settings, logger *slog.Logger) *ReceivedDays {
	return &ReceivedDays{db: db, counted: counted, settings: settings, logger: logger, now: time.Now}
}

// Flush adds what was received since the last flush to today's total. A
// failure is logged, and what it did not keep is kept by the next flush.
func (r *ReceivedDays) Flush(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := r.counted()
	bytes := total - r.kept
	if bytes <= 0 {
		return
	}
	if !r.settings().PlaybackHistory {
		// What is received while the history is off is not kept.
		r.kept = total
		return
	}
	if _, err := r.db.Exec(ctx, `INSERT INTO received_days (day, bytes) VALUES (($1::timestamptz AT TIME ZONE 'UTC')::date, $2)
		ON CONFLICT (day) DO UPDATE SET bytes = received_days.bytes + EXCLUDED.bytes`, r.now(), bytes); err != nil {
		r.logger.Warn("The bytes received from sources could not be kept", "error", err)
		return
	}
	r.kept = total
}

// Run flushes every ReceivedFlushEvery until ctx ends; the caller flushes
// once more as Polyfin stops.
func (r *ReceivedDays) Run(ctx context.Context) {
	ticker := time.NewTicker(ReceivedFlushEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.Flush(ctx)
		}
	}
}

// received sums the bytes kept for the days of f's period: from the day
// of its start, to the day before its end.
func (h *History) received(ctx context.Context, f Filter) (int64, error) {
	args := f.args()
	var bytes int64
	err := h.db.QueryRow(ctx, `SELECT coalesce(sum(bytes), 0) FROM received_days
		WHERE ($1::timestamptz IS NULL OR day >= ($1::timestamptz AT TIME ZONE 'UTC')::date)
			AND ($2::timestamptz IS NULL OR day < ($2::timestamptz AT TIME ZONE 'UTC')::date)`, args[0], args[2]).Scan(&bytes)
	return bytes, err
}
