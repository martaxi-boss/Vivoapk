package playback

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha256"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/cache"
)

// Keep the original randomized AES-GCM envelope. Reuse its ciphertext
// rather than deriving/reusing a nonce. The cache is volatile, bounded
// both by count and the original Polyfin memory budget, and sliding so
// frequently reloaded live-window addresses keep their identity.
const stableHLSIdle = 15 * time.Minute

type stableGrantKey struct {
	domain string
	scope Grant
}

type stableHLSLinks struct {
	mu sync.Mutex
	links *cache.Cache[[sha256.Size]byte, string]
	grants *cache.Cache[stableGrantKey, string]
}

func newStableHLSLinks() *stableHLSLinks {
	return &stableHLSLinks{
		links: cache.New[[sha256.Size]byte, string](32768, stableHLSIdle).
			Sized(16<<20, func(v string) int { return len(v)+192 }).Sliding(),
		grants: cache.New[stableGrantKey, string](4096, stableHLSIdle).
			Sized(2<<20, func(v string) int { return len(v)+256 }).Sliding(),
	}
}

// StableLink names an overlapping HLS segment consistently within a
// playback grant and the retained playlist window. A previous ciphertext
// still decrypts after eviction or restart; no URL-to-target database or
// plaintext provider addresses are kept in this cache.
func (s Signer) StableLink(grant, target string) string {
	if grant == "" || target == "" || len(target) > maxSealedTarget || s.stable == nil {
		return ""
	}
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte("vivoapk.playback.stable-link-cache.v1\x00" + cmp.Or(s.domain, grantDomain) + "\x00" + grant + "\x00" + target))
	var key [sha256.Size]byte
	copy(key[:], mac.Sum(nil))
	s.stable.mu.Lock()
	defer s.stable.mu.Unlock()
	if token, ok := s.stable.links.Get(key); ok {
		return token
	}
	token := s.SealLink(grant, target)
	if token != "" {
		s.stable.links.Put(key, token)
	}
	return token
}

// StableFileGrant is only for a token-authenticated commercial device
// without an existing signed playback grant. The caller supplies the
// exact authorized user, device and version, as in the original child
// grant. Reuse does not extend its signed time or skip any granted check.
func (s Signer) StableFileGrant(g Grant) string {
	if s.stable == nil || g.Device == (accounts.ID{}) || g.User == (accounts.ID{}) ||
		g.Version == (accounts.ID{}) || g.Key != (accounts.ID{}) || g.Signed.IsZero() {
		return s.Sign(g)
	}
	scope := g
	scope.Signed = time.Time{}
	key := stableGrantKey{cmp.Or(s.domain, grantDomain), scope}
	s.stable.mu.Lock()
	defer s.stable.mu.Unlock()
	if token, ok := s.stable.grants.Get(key); ok {
		if previous, err := s.Verify(token); err == nil && g.Signed.Sub(previous.Signed).Abs() < 24*time.Hour {
			return token
		}
	}
	token := s.Sign(g)
	s.stable.grants.Put(key, token)
	return token
}
