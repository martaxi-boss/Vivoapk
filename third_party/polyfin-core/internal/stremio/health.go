package stremio

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/metrics"
)

// The failures Health reports, as codes the admin app translates.
const (
	// FailureUnreachable: no answer, the connection failed or broke.
	FailureUnreachable = "unreachable"
	// FailureTimeout: no answer within the time a request is given.
	FailureTimeout = "timeout"
	// FailurePrivateNetwork: the addon is on a local network, which the
	// request was not allowed to reach.
	FailurePrivateNetwork = "private_network"
	// FailureRateLimited: the addon asked to slow down (HTTP 429).
	FailureRateLimited = "rate_limited"
	// FailureServerError: the addon failed (HTTP 5xx).
	FailureServerError = "server_error"
	// FailureHTTPError: the addon refused the request (another HTTP error).
	FailureHTTPError = "http_error"
	// FailureInvalidResponse: the answer was too large to be read.
	FailureInvalidResponse = "invalid_response"
)

// healthLimit bounds the addons whose health is kept: past it, the one
// asked least recently is forgotten. Each keeps about 6 KB of counts (see
// traffic) and noticesKept notices.
const healthLimit = 1000

// FailureRun is the longest time between two failures of a run: a failure
// that comes longer after the one before starts a run anew (see
// Health.FailuresInRow).
const FailureRun = time.Hour

// Health is how the requests Polyfin made to an addon went since the
// server started, for apps and in the background: nothing is requested to
// learn it. An answer the addon gave, even "not found", is a success.
type Health struct {
	// LastSuccess and LastFailure are when a request last succeeded and
	// failed, zero when none did.
	LastSuccess time.Time
	LastFailure time.Time
	// Failure is the code of the last failure, one of the Failure
	// constants; empty when the last request succeeded. A refusal for its
	// rate of a background request leaves it as it was (see record).
	Failure string
	// ResponseTime is how long the last answer took to arrive whole.
	ResponseTime time.Duration
	// Requests and Failures count the requests and those that failed.
	Requests int
	Failures int
	// FailuresInRow counts the failures of the current run: the requests
	// that failed since the last success, each within FailureRun of the
	// one before. MostInRow is the most a run counted since the last
	// success.
	FailuresInRow int
	MostInRow     int
	// ByHand tells that the last request was an administrator's check
	// (see ByHand) whose failure is told at once, and CheckFailed that
	// one failed since the last success.
	ByHand      bool
	CheckFailed bool
	// CatalogsWaitUntil is when the wait the addon's host asked for ends,
	// its catalog pages not asked for meanwhile (see
	// Client.CatalogsWait); zero when none runs. The wait is the host's:
	// the addons it serves that were not refused wait too, and keep the
	// Failure of their own requests.
	CatalogsWaitUntil time.Time
	// Traffic counts the requests of the last hour and day by origin (see
	// WithOrigin).
	Traffic Traffic
	// Notices are the notices its answers carried within noticeLife, the
	// latest first, noticesKept at most.
	Notices []Notice
}

// healthRecords keeps the record of each addon, by healthKey: the address
// is a key only, never shown; and waits, the end of the wait each host
// asked for. now tells the time requests are recorded at.
type healthRecords struct {
	mu      sync.Mutex
	byAddon map[healthKey]*addonRecord
	waits   map[string]time.Time
	now     func() time.Time
}

// healthKey is what an addon's record is kept by: its base URL (see
// BaseURL), and whether its requests are confined to public addresses. A
// copy of an address confined, as a member's own, may fail where the
// server's copy, reaching the local network, is answered: each keeps its
// own record.
type healthKey struct {
	base     string
	confined bool
}

// addonRecord is what is kept of an addon's requests: its Health but for
// Traffic and Notices, which traffic and notices keep. traffic is counted
// without healthRecords.mu (see traffic.count).
type addonRecord struct {
	health  Health
	traffic traffic
	notices []Notice
}

// record accounts for a request for target to the addon manifestURL
// installs, confined to public addresses or not, started at started, which
// failed with the code failure, or succeeded when it is empty, and counts
// it in the metrics. A request the caller gave up on tells nothing of the
// addon. Nor does a refusal for its rate of background work's request, a
// follow-up's included: it paces that work (see library's pacing), the
// addon answering all the same. It is counted, as a failure of its origin,
// and leaves the addon's Failure, its run and the time of its last
// failure, which tells the run's, as they were.
func (h *healthRecords) record(ctx context.Context, manifestURL, target string, confined bool, started time.Time, failure string) {
	if errors.Is(ctx.Err(), context.Canceled) {
		return
	}
	now, took := h.now(), time.Since(started)
	base := BaseURL(manifestURL)
	metrics.AddonRequest(base, resourceOf(manifestURL, target), took, failure == "")
	key := healthKey{base, confined}
	h.mu.Lock()
	record := h.byAddon[key]
	if record == nil {
		if len(h.byAddon) >= healthLimit {
			h.forgetOldest()
		}
		record = &addonRecord{}
		h.byAddon[key] = record
	}
	health := &record.health
	health.Requests++
	switch {
	case failure == FailureRateLimited && originOf(ctx) != OriginApps:
		health.Failures++
	case failure != "":
		// Check all's refusal for its rate is told as any request's, at
		// the second failure in a row: the checks of the addons a host
		// serves may be refused together.
		health.Failure, health.ByHand = failure, byHand(ctx) && (failure != FailureRateLimited || !checkingAll(ctx))
		if health.FailuresInRow > 0 && now.Sub(health.LastFailure) > FailureRun {
			health.FailuresInRow = 0
		}
		health.Failures++
		health.FailuresInRow++
		health.MostInRow = max(health.MostInRow, health.FailuresInRow)
		health.CheckFailed = health.CheckFailed || health.ByHand
		health.LastFailure = now
	default:
		health.Failure, health.ByHand = "", byHand(ctx)
		health.FailuresInRow, health.MostInRow, health.CheckFailed = 0, 0, false
		health.LastSuccess = now
		health.ResponseTime = took
	}
	h.mu.Unlock()
	record.traffic.count(now, originOf(ctx), failure != "")
}

// noticed records the notices an answer of the addon manifestURL installs,
// confined to public addresses or not, carried, as kept (see noticesOf),
// to a request on ctx.
func (h *healthRecords) noticed(ctx context.Context, manifestURL string, confined bool, texts []string) {
	if len(texts) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if record := h.byAddon[healthKey{BaseURL(manifestURL), confined}]; record != nil {
		record.notices = note(record.notices, texts, originOf(ctx), time.Now())
	}
}

// resourceOf names the resource target asks of the addon manifestURL
// installs, as the metrics count it: manifest, catalog, meta, stream,
// subtitles, or other, for the addons of other protocols.
func resourceOf(manifestURL, target string) string {
	if target == manifestURL {
		return "manifest"
	}
	base, _ := SplitManifestURL(manifestURL)
	rest, ok := strings.CutPrefix(target, base+"/")
	resource, _, _ := strings.Cut(rest, "/")
	switch {
	case !ok:
		return "other"
	case resource == "catalog", resource == "meta", resource == "stream", resource == "subtitles":
		return resource
	}
	return "other"
}

// forgetOldest drops the addon asked least recently; h.mu is held.
func (h *healthRecords) forgetOldest() {
	var oldest healthKey
	var at time.Time
	found := false
	for key, record := range h.byAddon {
		health := &record.health
		last := health.LastSuccess
		if health.LastFailure.After(last) {
			last = health.LastFailure
		}
		if !found || last.Before(at) {
			oldest, at, found = key, last, true
		}
	}
	delete(h.byAddon, oldest)
}

// Health tells how the requests to the addon manifestURL installs went,
// those confined to public addresses or the others, as confined tells (see
// healthKey); false when none was made since the server started.
func (c *Client) Health(manifestURL string, confined bool) (Health, bool) {
	c.health.mu.Lock()
	defer c.health.mu.Unlock()
	record, ok := c.health.byAddon[healthKey{BaseURL(manifestURL), confined}]
	if !ok {
		return Health{}, false
	}
	now := time.Now()
	result := record.health
	result.Traffic, result.Notices = record.traffic.totals(now), recent(record.notices, now)
	if until := c.health.waits[HostOf(manifestURL)]; now.Before(until) {
		result.CatalogsWaitUntil = until
	}
	return result, true
}

// CatalogsWaitUntil tells when the wait the host of the addon manifestURL
// installs asked for ends (see CatalogsWait); false when none runs, the
// addon asked or not since the server started.
func (c *Client) CatalogsWaitUntil(manifestURL string) (time.Time, bool) {
	c.health.mu.Lock()
	defer c.health.mu.Unlock()
	until := c.health.waits[HostOf(manifestURL)]
	return until, time.Now().Before(until)
}

// KeepHealth forgets the health of the addons whose base URL (see BaseURL)
// keep does not keep, as once they are removed: an address installed
// again starts anew.
func (c *Client) KeepHealth(keep func(base string) bool) {
	c.health.mu.Lock()
	defer c.health.mu.Unlock()
	for key := range c.health.byAddon {
		if !keep(key.base) {
			delete(c.health.byAddon, key)
		}
	}
}

type byHandKey struct{}

// ByHand marks ctx's requests as an administrator's check of an addon, the
// Check button's: Health tells its failure at once, where it waits for a
// second failure in a row of other requests (see Health.ByHand).
func ByHand(ctx context.Context) context.Context {
	return context.WithValue(ctx, byHandKey{}, true)
}

// byHand reports whether ctx's requests are marked by ByHand.
func byHand(ctx context.Context) bool {
	marked, _ := ctx.Value(byHandKey{}).(bool)
	return marked
}

type checkingAllKey struct{}

// CheckingAll marks ctx's requests as an administrator's check of every
// addon at once, Check all's: they are ByHand's, but for a refusal for
// their rate, which Health tells at a second failure in a row as any
// other request's.
func CheckingAll(ctx context.Context) context.Context {
	return context.WithValue(ByHand(ctx), checkingAllKey{}, true)
}

// checkingAll reports whether ctx's requests are marked by CheckingAll.
func checkingAll(ctx context.Context) bool {
	marked, _ := ctx.Value(checkingAllKey{}).(bool)
	return marked
}

// CatalogsWait records that the catalog pages of the addons on the host of
// manifestURL are not asked for until until, as one of them asked to wait,
// for Health to tell.
func (c *Client) CatalogsWait(manifestURL string, until time.Time) {
	c.health.mu.Lock()
	defer c.health.mu.Unlock()
	if c.health.waits == nil {
		c.health.waits = map[string]time.Time{}
	}
	host := HostOf(manifestURL)
	for key, end := range c.health.waits {
		if time.Now().After(end) {
			delete(c.health.waits, key)
		}
	}
	if until.After(c.health.waits[host]) {
		c.health.waits[host] = until
	}
}

// HostOf is the host, its port included, of the addon manifestURL
// installs: the server an addon's requests go to, whose limits all the
// addons it serves share. It is the base URL when there is no host.
func HostOf(manifestURL string) string {
	if parsed, err := url.Parse(manifestURL); err == nil && parsed.Host != "" {
		return strings.ToLower(parsed.Host)
	}
	return BaseURL(manifestURL)
}

// failureOf names the failure of a request that got no answer.
func failureOf(ctx context.Context, err error) string {
	switch {
	case errors.Is(err, ErrPrivateNetwork):
		return FailurePrivateNetwork
	case notInTime(err), errors.Is(ctx.Err(), context.DeadlineExceeded):
		return FailureTimeout
	default:
		return FailureUnreachable
	}
}

// notInTime reports whether err tells that no answer came within a
// limit: a deadline, or a limit of the connection's own, as that of its
// TLS handshake, which net/http tells by its Timeout method alone.
func notInTime(err error) bool {
	var limited interface{ Timeout() bool }
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &limited) && limited.Timeout()
}

// FailureOf names the failure of a request to an addon that returned err,
// with the codes Health reports, for a feature telling why an addon failed
// it: an answer "not found" is FailureHTTPError there, and an answer that
// could not be read, too large or not of the expected form,
// FailureInvalidResponse. It is empty for an error that is no addon's.
func FailureOf(err error) string {
	if _, waits := RetryAfter(err); waits || errors.Is(err, ErrAskedToWait) || errors.Is(err, ErrRateLimited) {
		return FailureRateLimited
	}
	if status := StatusOf(err); status != 0 {
		return cmp.Or(failureOfStatus(status), FailureHTTPError)
	}
	switch {
	case errors.Is(err, ErrInvalidResponse):
		return FailureInvalidResponse
	case errors.Is(err, ErrPrivateNetwork):
		return FailurePrivateNetwork
	case notInTime(err):
		return FailureTimeout
	case errors.Is(err, ErrUnreachable):
		return FailureUnreachable
	}
	return ""
}

// failureOfStatus names the failure an HTTP status tells, none for an
// answer the addon chose to give, such as "not found".
func failureOfStatus(status int) string {
	switch {
	case status == http.StatusTooManyRequests:
		return FailureRateLimited
	case status >= 500:
		return FailureServerError
	case status == http.StatusNotFound:
		return ""
	case status >= 400:
		return FailureHTTPError
	default:
		return ""
	}
}
