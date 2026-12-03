package jellyfin

import (
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/forwarded"
	"github.com/moodiness/polyfin/internal/quickconnect"
)

// Why Polyfin refused an app's Quick Connect sign-in or poll, as the log
// names it (see quickConnectRefusals).
const (
	refusedOff = "Quick Connect is off"
	// refusedExpired is a secret the store does not hold: expired, replaced
	// by a newer request of the device or the address, forgotten at a
	// restart, or never given.
	refusedExpired  = "expired or unknown"
	refusedPending  = "not approved yet"
	refusedDenied   = "denied or taken back"
	refusedCanceled = "canceled by the app"
	refusedUsed     = "already used"
	refusedDevice   = "approved for another device"
	refusedRemoved  = "account removed"
	refusedAccount  = "account refused"
	refusedNetwork  = "network refused"
)

const (
	// refusalInterval is how often one refusal is logged again, for one
	// reason and address.
	refusalInterval = time.Minute
	// maxRefusals bounds the refusals remembered. Once that many were
	// logged within the interval, others go unlogged until some expire.
	maxRefusals = 1000
)

// quickConnectRefusals logs why Polyfin refused an app's Quick Connect
// sign-in or poll, which the app shows only as a failure, such as "Unable
// to connect to server" under its code: the reason, the app and device it
// names, its address and the user, once known. Never the secret nor the
// code. Each message and reason is logged at most once a minute for one
// client, an IPv6 /64 counted as one as the store counts them
// (quickconnect.ClientOf), so that an app trying again, or a client
// guessing secrets, does not flood the log. A poll still waiting for its
// approval is no refusal.
type quickConnectRefusals struct {
	logger *slog.Logger
	now    func() time.Time

	mu     sync.Mutex
	logged map[refusalKey]time.Time
}

// refusalKey is what one refusal is logged once a minute for: client is
// quickconnect.ClientOf's.
type refusalKey struct {
	message, reason, client string
}

func newQuickConnectRefusals(logger *slog.Logger, now func() time.Time) *quickConnectRefusals {
	return &quickConnectRefusals{logger: logger, now: now, logged: map[refusalKey]time.Time{}}
}

// signIn logs a refused sign-in from the app c names; user is the
// approver's name, empty until it is looked up.
func (q *quickConnectRefusals) signIn(r *http.Request, c credentials, reason, user string) {
	q.log("A Quick Connect sign-in was refused", r, &c, reason, user)
}

// poll logs a refused poll of a request, whose credentials are read only
// when it is logged.
func (q *quickConnectRefusals) poll(r *http.Request, reason string) {
	q.log("A Quick Connect poll was refused", r, nil, reason, "")
}

// log logs message for the request r of the app c names, or that r's
// credentials name when c is nil. The names were bounded as they were read
// (see parseParameters).
func (q *quickConnectRefusals) log(message string, r *http.Request, c *credentials, reason, user string) {
	address := forwarded.Client(r)
	key := refusalKey{message: message, reason: reason, client: quickconnect.ClientOf(address)}
	now := q.now()
	q.mu.Lock()
	if at, ok := q.logged[key]; ok && now.Sub(at) < refusalInterval {
		q.mu.Unlock()
		return
	}
	if len(q.logged) >= maxRefusals {
		for logged, at := range q.logged {
			if now.Sub(at) >= refusalInterval {
				delete(q.logged, logged)
			}
		}
	}
	if len(q.logged) >= maxRefusals {
		q.mu.Unlock()
		return
	}
	q.logged[key] = now
	q.mu.Unlock()
	if c == nil {
		c = new(readCredentials(r, true))
	}
	attrs := []any{"reason", reason, "client", c.Client, "device", c.Device, "address", address}
	if user != "" {
		attrs = append(attrs, "user", user)
	}
	q.logger.Info(message, attrs...)
}

// signInRefusal names why a request found by its secret, or its absence
// (err), signs in no device as deviceID. An approved request that signs
// it in has none.
func signInRefusal(request quickconnect.Request, err error, deviceID string) string {
	switch {
	case err != nil:
		return refusedExpired
	case request.State == quickconnect.Pending:
		return refusedPending
	case request.State == quickconnect.Denied:
		return refusedDenied
	case request.State == quickconnect.Canceled:
		return refusedCanceled
	case request.State == quickconnect.Collected:
		return refusedUsed
	case request.State != quickconnect.Approved:
		return refusedPending
	case request.SignedIn != "" && request.SignedIn != deviceID:
		return refusedDevice
	}
	return ""
}
