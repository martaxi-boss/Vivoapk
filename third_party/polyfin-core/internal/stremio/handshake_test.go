package stremio_test

import (
	"context"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/stremio"
	"github.com/moodiness/polyfin/internal/stremio/reachtest"
)

// stalling listens on the loopback, accepting connections but never
// finishing a TLS handshake.
func stalling(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		var conns []net.Conn
		defer func() {
			for _, conn := range conns {
				_ = conn.Close()
			}
		}()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conns = append(conns, conn)
		}
	}()
	return listener.Addr().String()
}

// A relay, which no limit of its own bounds, keeps net/http's limit of 10
// seconds for a TLS handshake: only the requests for an addon's resources
// are given their whole time for it.
func TestARelaysHandshakeKeepsItsOwnLimit(t *testing.T) {
	t.Parallel()
	client := stremio.NewClient("test")
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	started := time.Now()
	response, err := client.Open(ctx, http.MethodGet, "https://"+stalling(t)+"/video.mp4", nil, false)
	if err == nil {
		_ = response.Body.Close()
	}
	if took := time.Since(started); err == nil || took > 15*time.Second || !strings.Contains(err.Error(), "TLS handshake timeout") {
		t.Errorf("after %v: %v", took, err)
	}
}

// An addon on the internet, whose requests are confined to public
// addresses as hosted addons' are, that accepts the connection but does
// not finish its TLS handshake did not answer in time, and is given the
// request's whole time, as one on the local network is (see
// TestAHandshakeNotFinishedIsATimeoutAtTheRequestsLimit).
func TestAHostedAddonsHandshakeNotFinishedIsATimeoutAtTheRequestsLimit(t *testing.T) {
	t.Parallel()
	address := stalling(t)
	client := stremio.NewClient("test")
	limit := 10*time.Second + 500*time.Millisecond
	client.SetTimeouts(limit, limit)
	public := reachtest.New(client).Public(t, "http://"+address)
	manifest := "https://" + strings.TrimPrefix(public, "http://") + "/manifest.json"
	started := time.Now()
	_, err := client.Manifest(t.Context(), manifest, true)
	if took := time.Since(started); took < limit || stremio.FailureOf(err) != stremio.FailureTimeout {
		t.Errorf("after %v: %v, %s", took, err, stremio.FailureOf(err))
	}
	if health, _ := client.Health(manifest, true); health.Failure != stremio.FailureTimeout {
		t.Errorf("health: %+v", health)
	}
}
