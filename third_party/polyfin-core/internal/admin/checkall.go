package admin

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/stremio"
)

// Check all asks every addon for its manifest, as Check does one, from
// System › Health's Addons. The copies of an address whose requests share
// a record (see stremio.Client.Health) are checked once. The servers the
// addons are reached at are checked checkAllHosts at a time, and a
// server's addons one at a time, the gap apart: a server limits the
// requests of every addon it serves together. An addon checked by hand
// less than checkInterval ago is left as it is, and so is one whose server
// asked to wait, its catalog pages or Polyfin's background requests. A
// refusal for its rate is told as any request's, at a second failure in
// a row (see stremio.CheckingAll); any other failure at once, as Check
// tells it. The run starts checks for the time given, then leaves the
// rest unchecked: a check under way ends within its request's own limit.

const (
	// checkAllHosts bounds the servers checked at once.
	checkAllHosts = 4
	// defaultCheckAllGap is the time between two checks of a server's
	// addons, and defaultCheckAllTime how long a run starts checks.
	defaultCheckAllGap  = 3 * time.Second
	defaultCheckAllTime = 2 * time.Minute
)

// The states of an addon in a Check all, and why one is left unchecked.
const (
	checkQueued   = "queued"
	checkChecking = "checking"
	checkChecked  = "checked"
	checkSkipped  = "skipped"

	skipCheckedLately = "checked_lately"
	skipServerWaits   = "server_waits"
	skipOutOfTime     = "out_of_time"
)

// checkAllJSON is a Check all: under way while Running, the addresses it
// checks, Total, and those Checked so far; and each addon of it, the
// enabled Stremio and Eclipse addons, the server's then users' own.
type checkAllJSON struct {
	Running    bool                `json:"running"`
	StartedAt  *time.Time          `json:"startedAt"`
	FinishedAt *time.Time          `json:"finishedAt"`
	Total      int                 `json:"total"`
	Checked    int                 `json:"checked"`
	Addons     []checkAllAddonJSON `json:"addons"`
}

// checkAllAddonJSON is an addon of a Check all: its State, and for one
// skipped, the Reason, with Until, for a server that asked to wait, when
// the wait ends.
type checkAllAddonJSON struct {
	ID     string     `json:"id"`
	State  string     `json:"state"`
	Reason string     `json:"reason,omitempty"`
	Until  *time.Time `json:"until,omitempty"`
}

// checkAllRun holds the last Check all, or the one under way.
type checkAllRun struct {
	mu    sync.Mutex
	state checkAllJSON
}

// snapshot is the run as it stands.
func (c *checkAllRun) snapshot() checkAllJSON {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.state
	state.Addons = slices.Clone(c.state.Addons)
	if state.Addons == nil {
		state.Addons = []checkAllAddonJSON{}
	}
	return state
}

// mark sets the state of the copies of record, counting it checked once
// it is.
func (c *checkAllRun) mark(record *checkRecord, state, reason string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, row := range record.rows {
		c.state.Addons[row].State, c.state.Addons[row].Reason = state, reason
	}
	if state == checkChecked {
		c.state.Checked++
	}
}

// checkRecord is an address a Check all checks once for its copies: its
// manifest URL, as its first copy has it, whether its requests are
// confined, the server it is reached at, and the rows of its copies.
type checkRecord struct {
	manifestURL string
	confined    bool
	host        string
	first       addons.Addon
	ids         []string
	rows        []int
}

// startCheckAll starts a Check all, unless one runs, and answers it.
func (h *handler) startCheckAll(w http.ResponseWriter, r *http.Request) {
	if h.Health.Addons == nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	records, rows, err := h.checkRecords(r.Context())
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	h.checkAll.mu.Lock()
	if h.checkAll.state.Running {
		h.checkAll.mu.Unlock()
		writeJSON(w, http.StatusOK, h.checkAll.snapshot())
		return
	}
	now := h.now()
	h.checkAll.state = checkAllJSON{Running: true, StartedAt: &now, Addons: rows}
	var queued []*checkRecord
	for _, record := range records {
		if until, waits := h.serverWaits(record); waits {
			for _, row := range record.rows {
				rows[row].State, rows[row].Reason, rows[row].Until = checkSkipped, skipServerWaits, &until
			}
			continue
		}
		if allowed, _ := h.checks.allowAll(record.ids, now); !allowed {
			for _, row := range record.rows {
				rows[row].State, rows[row].Reason = checkSkipped, skipCheckedLately
			}
			continue
		}
		queued = append(queued, record)
	}
	h.checkAll.state.Total = len(queued)
	h.checkAll.mu.Unlock()
	// The run goes on once the administrator leaves the page; each of its
	// requests is bounded, and it starts none past checkAllTime.
	go h.runCheckAll(context.WithoutCancel(r.Context()), queued)
	writeJSON(w, http.StatusOK, h.checkAll.snapshot())
}

// checkAllState answers the last Check all, or the one under way.
func (h *handler) checkAllState(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.checkAll.snapshot())
}

// checkRecords lists the addresses a Check all checks, with the rows of
// every enabled Stremio and Eclipse addon, queued.
func (h *handler) checkRecords(ctx context.Context) ([]*checkRecord, []checkAllAddonJSON, error) {
	scopes, err := h.ownedScopes(ctx)
	if err != nil {
		return nil, nil, err
	}
	type key struct {
		base     string
		confined bool
	}
	byKey := map[key]*checkRecord{}
	var records []*checkRecord
	rows := []checkAllAddonJSON{}
	for _, scope := range scopes {
		list, err := h.Addons.Addons(ctx, scope.Scope)
		if err != nil {
			return nil, nil, err
		}
		for _, addon := range list {
			if !addon.Enabled || !addon.Stremio() && !addon.Eclipse() {
				continue
			}
			confined := addon.Confined(scope.Member)
			k := key{stremio.BaseURL(addon.ManifestURL), confined}
			record := byKey[k]
			if record == nil {
				record = &checkRecord{manifestURL: addon.ManifestURL, confined: confined, host: stremio.HostOf(addon.ManifestURL),
					first: addon}
				byKey[k] = record
				records = append(records, record)
			}
			id := addon.ID.String()
			record.ids = append(record.ids, id)
			record.rows = append(record.rows, len(rows))
			rows = append(rows, checkAllAddonJSON{ID: id, State: checkQueued})
		}
	}
	return records, rows, nil
}

// serverWaits reports whether the server of record asked to wait, for its
// catalog pages or Polyfin's background requests, and until when.
func (h *handler) serverWaits(record *checkRecord) (time.Time, bool) {
	if until, ok := h.Health.Addons.CatalogsWaitUntil(record.manifestURL); ok {
		return until, true
	}
	if h.Health.BackgroundPause != nil {
		if until, reason, ok := h.Health.BackgroundPause(record.first); ok && reason == stremio.FailureRateLimited {
			return until, true
		}
	}
	return time.Time{}, false
}

// runCheckAll checks records, by server, as Check all does, and ends the
// run.
func (h *handler) runCheckAll(ctx context.Context, records []*checkRecord) {
	deadline := time.Now().Add(h.checkAllTime)
	var hosts [][]*checkRecord
	index := map[string]int{}
	for _, record := range records {
		i, ok := index[record.host]
		if !ok {
			i = len(hosts)
			index[record.host] = i
			hosts = append(hosts, nil)
		}
		hosts[i] = append(hosts[i], record)
	}
	slots := make(chan struct{}, checkAllHosts)
	var wg sync.WaitGroup
	for _, served := range hosts {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			for i, record := range served {
				if i > 0 {
					time.Sleep(h.checkAllGap)
				}
				if !time.Now().Before(deadline) {
					for _, left := range served[i:] {
						h.checkAll.mark(left, checkSkipped, skipOutOfTime)
					}
					return
				}
				h.checkAll.mark(record, checkChecking, "")
				// The answer is recorded whatever it is (see stremio.CheckingAll).
				_, _ = h.Health.Addons.Manifest(stremio.CheckingAll(ctx), record.manifestURL, record.confined)
				h.checkAll.mark(record, checkChecked, "")
			}
		})
	}
	wg.Wait()
	h.checkAll.mu.Lock()
	defer h.checkAll.mu.Unlock()
	now := h.now()
	h.checkAll.state.Running, h.checkAll.state.FinishedAt = false, &now
}
