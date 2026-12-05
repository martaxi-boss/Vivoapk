package iptv

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
)

// How a stream of a line-up failed when a channel was opened, as playback
// classifies it.
const (
	// FailureDead is an answer that is not a stream: an error status but a
	// refusal, a web page, an empty or short body, bytes of no known
	// container. It is left out of its channel for an hour, then six, then
	// a day (see deadBackoff).
	FailureDead = "dead"
	// FailureRefused is a provider that would not serve the stream now:
	// 401, 403, 429, 458, its connections all in use. It hides nothing:
	// the stream is tried again at the next start.
	FailureRefused = "refused"
	// FailureTimeout is a stream from which nothing came in time. A
	// provider can be slow once, as a proxy that starts a channel for its
	// first viewer is, and has it ready for the next try: a stream silent
	// once comes after the others, and is left out for timeoutBackoff only
	// once silent twice in a row, whether it played before or not.
	FailureTimeout = "timeout"
	// FailureDRM is a stream that needs a DRM Polyfin does not support:
	// its list names another licence than ClearKey, or it is encrypted
	// and its list gives no keys. FailureKeys is a stream its list's
	// ClearKey keys do not decrypt. Neither is a network failure: they are
	// left out of their channel as a dead stream is.
	FailureDRM  = "drm"
	FailureKeys = "keys"
)

// timeoutBackoff is how long a silent stream is left out of its channel.
const timeoutBackoff = 10 * time.Minute

// deadBackoff is how long a stream found dead failures times in a row is
// left out of its channel.
func deadBackoff(failures int) time.Duration {
	switch {
	case failures >= 3:
		return 24 * time.Hour
	case failures == 2:
		return 6 * time.Hour
	default:
		return time.Hour
	}
}

// health is what is known of a stream: when it last played at the address
// its health was found at, and its last failures in a row.
type health struct {
	okAt     *time.Time
	failure  *string
	failedAt *time.Time
	failures int
}

// hidden reports whether a stream that failed is left out of its channel
// at now.
func (h health) hidden(now time.Time) bool {
	if h.failure == nil || h.failedAt == nil {
		return false
	}
	switch *h.failure {
	case FailureDead, FailureDRM, FailureKeys:
		return now.Before(h.failedAt.Add(deadBackoff(h.failures)))
	case FailureTimeout:
		return h.failures >= 2 && now.Before(h.failedAt.Add(timeoutBackoff))
	}
	return false
}

// addressHash identifies the address a stream's health was found at: a
// list that gives the stream another address forgets it.
func addressHash(address string) string {
	sum := sha256.Sum256([]byte(address))
	return hex.EncodeToString(sum[:16])
}

// ReportStream records how a stream of a channel (its Stremio identifier)
// answered when it was opened: failure is one of the Failure codes, or
// TunerFailureBusy, a refusal as every tuner was in use; empty when it
// played. The stream is the channel's stream at address; a channel that is
// not one of the source's, or a stream it no longer has, records nothing.
// A tuner's failure other than its tuners being in use shows under
// System › Health until a stream of it plays.
func (s *Service) ReportStream(ctx context.Context, source accounts.ID, channel, address, failure string) error {
	key, ok := strings.CutPrefix(channel, prefix(source))
	if !ok || playsAsVOD(key) || strings.HasPrefix(key, "series:") {
		return nil
	}
	if err := s.reportTuner(ctx, source, failure); err != nil {
		return err
	}
	if failure == TunerFailureBusy {
		failure = FailureRefused
	}
	// Compare opened addresses but update only the exact persisted values.
	// A refresh can replace ciphertext concurrently; its newer rows are left alone.
	rows, err := s.db.Query(ctx, `SELECT coalesce(s.custom_url, e.url, '')
		FROM iptv_streams s LEFT JOIN vivoapk_iptv_entries e ON e.addon_id = s.addon_id AND e.key = s.key
		WHERE s.addon_id = $1 AND s.channel_id = $2`, source, key)
	if err != nil {
		return err
	}
	var stored string
	var matches []string
	if _, err := pgx.ForEachRow(rows, []any{&stored}, func() error {
		if address != "" && s.addons.OpenAddress(stored) == address {
			matches = append(matches, stored)
		}
		return nil
	}); err != nil {
		return err
	}
	if len(matches) == 0 {
		return nil
	}
	hash := addressHash(address)
	match := `s.addon_id = $1 AND s.channel_id = $2 AND coalesce(s.custom_url,
		(SELECT e.url FROM vivoapk_iptv_entries e WHERE e.addon_id = s.addon_id AND e.key = s.key)) = ANY($3::text[])`
	if failure == "" {
		_, err = s.db.Exec(ctx, `UPDATE iptv_streams s SET health_url = $4, ok_at = $5, failure = NULL, failed_at = NULL, failures = 0
			WHERE `+match, source, key, matches, hash, s.now())
	} else {
		// The time it played belongs to the address: a failure at another
		// one forgets it.
		_, err = s.db.Exec(ctx, `UPDATE iptv_streams s SET failures = CASE WHEN s.health_url = $4 AND s.failure = $6 THEN s.failures + 1 ELSE 1 END,
			ok_at = CASE WHEN s.health_url = $4 THEN s.ok_at END, health_url = $4, failure = $6, failed_at = $5 WHERE `+match, source, key, matches, hash, s.now(), failure)
	}
	return err
}

// StreamHealth is how a stream of a line-up last answered, for the admin
// app: OKAt the last time it played; Failure, FailedAt and Failures its
// last failures in a row; HiddenUntil when it is left out of its channel
// until then.
type StreamHealth struct {
	OKAt        *time.Time `json:"okAt"`
	Failure     string     `json:"failure"`
	FailedAt    *time.Time `json:"failedAt"`
	Failures    int        `json:"failures"`
	HiddenUntil *time.Time `json:"hiddenUntil"`
}

// streamHealth describes a stream's health at now; it is empty when it was
// found at another address than the stream's.
func streamHealth(address, checked string, h health, now time.Time) StreamHealth {
	if checked == "" || checked != addressHash(address) {
		return StreamHealth{}
	}
	result := StreamHealth{OKAt: h.okAt, FailedAt: h.failedAt, Failures: h.failures}
	if h.failure != nil {
		result.Failure = *h.failure
		if h.hidden(now) {
			until := h.failedAt.Add(timeoutBackoff)
			if *h.failure != FailureTimeout {
				until = h.failedAt.Add(deadBackoff(h.failures))
			}
			result.HiddenUntil = &until
		}
	}
	return result
}

// DeadChannels reports which of the channels items, by item identifier,
// play nothing now: those of a line-up with turned-on streams that are all
// left out of them as found dead or silent (see Streams), until their
// backoff ends.
func (s *Service) DeadChannels(ctx context.Context, items []accounts.ID) (map[accounts.ID]bool, error) {
	rows, err := s.db.Query(ctx, `SELECT l.item_id, coalesce(s.custom_url, e.url), coalesce(s.health_url, ''), s.failure, s.failed_at, s.failures
		FROM iptv_lineup l JOIN iptv_streams s ON s.addon_id = l.addon_id AND s.channel_id = l.id
		LEFT JOIN vivoapk_iptv_entries e ON e.addon_id = s.addon_id AND e.key = s.key
		WHERE l.item_id = ANY($1::uuid[]) AND s.enabled AND (s.custom_url IS NOT NULL OR e.url IS NOT NULL)`, items)
	if err != nil {
		return nil, err
	}
	dead, playing := map[accounts.ID]bool{}, map[accounts.ID]bool{}
	now := s.now()
	var item accounts.ID
	var address, checked string
	var h health
	_, err = pgx.ForEachRow(rows, []any{&item, &address, &checked, &h.failure, &h.failedAt, &h.failures}, func() error {
		address = s.addons.OpenAddress(address)
		if address != "" && (checked != addressHash(address) || !h.hidden(now)) {
			playing[item] = true
		}
		dead[item] = true
		return nil
	})
	maps.DeleteFunc(dead, func(item accounts.ID, _ bool) bool { return playing[item] })
	return dead, err
}

// ForgetStreamHealth clears what is known of the health of the streams of
// a channel of the scope's source, by its item identifier, so that they are
// all tried at its next start: the admin app's "try again". Playback is
// told too (see UseRetry), which tries again at once those it left out.
func (s *Service) ForgetStreamHealth(ctx context.Context, scope addons.Scope, source, item accounts.ID) error {
	if err := s.owned(ctx, scope, source); err != nil {
		return err
	}
	tag, err := s.db.Exec(ctx, `UPDATE iptv_streams s SET health_url = NULL, ok_at = NULL, failure = NULL, failed_at = NULL, failures = 0
		FROM iptv_lineup l WHERE l.addon_id = $1 AND l.item_id = $2 AND s.addon_id = l.addon_id AND s.channel_id = l.id`, source, item)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		var exists bool
		if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM iptv_lineup WHERE addon_id = $1 AND item_id = $2)", source, item).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return addons.ErrNotFound
		}
	}
	if s.retry != nil {
		s.retry(source, item)
	}
	return nil
}

// Connections is how many streams of a source may play at once: as its
// Xtream server said at the last download, 0 for no limit or when it did
// not say; a tuner's tuner count. An unknown source has no limit.
func (s *Service) Connections(ctx context.Context, source accounts.ID) (Limit, error) {
	var limit, siblingLimit *int
	var expires *time.Time
	var kind, issuer string
	var owner *accounts.ID
	var entitled int
	var epoch int64
	var active bool
	err := s.db.QueryRow(ctx, `SELECT i.max_connections, a.kind, a.owner_id,
		coalesce(u.provider_issuer, ''), coalesce(u.max_playbacks, 0),
		a.enabled AND coalesce(NOT u.is_disabled AND (u.ends_at IS NULL OR u.ends_at > clock_timestamp()), true),
		u.ends_at, coalesce(u.subscription_epoch,0), CASE WHEN u.provider_issuer=$2 THEN
			(SELECT min(i2.max_connections) FROM iptv_sources i2 JOIN addons a2 ON a2.id=i2.addon_id
			WHERE a2.owner_id=a.owner_id AND a2.enabled AND a2.kind='xtream' AND i2.max_connections>0)
		END
		FROM iptv_sources i JOIN addons a ON a.id = i.addon_id
		LEFT JOIN users u ON u.id = a.owner_id WHERE i.addon_id = $1`, source, accounts.MegaOTTIssuer).
		Scan(&limit, &kind, &owner, &issuer, &entitled, &active, &expires, &epoch, &siblingLimit)
	if errors.Is(err, pgx.ErrNoRows) {
		if addons.SubscriptionSourceID(source) {
			return Limit{}, ErrLoginRefused
		}
		return Limit{}, nil
	}
	if err != nil {
		return Limit{}, err
	}
	if issuer == accounts.MegaOTTIssuer {
		if !active || owner == nil || entitled <= 0 {
			return Limit{}, ErrLoginRefused
		}
		// Use the authorization limit shared by both origins. A lower
		// limit reported by the selected source remains authoritative.
		if limit != nil && *limit > 0 {
			entitled = min(entitled, *limit)
		}
		if siblingLimit != nil && *siblingLimit > 0 {
			entitled = min(entitled, *siblingLimit)
		}
		return Limit{Connections: entitled, Subscription: *owner, ExpiresAt: expires, Epoch: epoch}, nil
	}
	if addons.SubscriptionSourceID(source) {
		return Limit{}, ErrLoginRefused
	}
	if limit == nil {
		return Limit{}, nil
	}
	return Limit{Connections: *limit, Tuners: kind == addons.KindHDHomeRun}, nil
}
