package oidc_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moodiness/polyfin/internal/oidc"
	"github.com/moodiness/polyfin/internal/oidc/oidctest"
)

// network answers Polyfin's requests in place of the network, and keeps
// the addresses asked. A discovery document names the issuer asked, its
// endpoints under it, and its keys at jwks, under the issuer when empty;
// moved, when set, sends the discovery document there instead.
type network struct {
	mu    sync.Mutex
	asked []string
	jwks  string
	moved string
}

func (n *network) RoundTrip(request *http.Request) (*http.Response, error) {
	n.mu.Lock()
	n.asked = append(n.asked, request.URL.String())
	n.mu.Unlock()
	answer := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Request: request, Body: io.NopCloser(strings.NewReader("{}"))}
	issuer, isDiscovery := strings.CutSuffix(request.URL.String(), "/.well-known/openid-configuration")
	switch {
	case isDiscovery && n.moved != "" && !strings.HasPrefix(request.URL.String(), n.moved):
		answer.StatusCode = http.StatusFound
		answer.Header.Set("Location", n.moved+request.URL.Path)
	case isDiscovery:
		jwks := n.jwks
		if jwks == "" {
			jwks = issuer + "/jwks"
		}
		document, _ := json.Marshal(map[string]any{"issuer": issuer, "authorization_endpoint": issuer + "/authorize",
			"token_endpoint": issuer + "/token", "jwks_uri": jwks})
		answer.Body = io.NopCloser(strings.NewReader(string(document)))
	}
	return answer, nil
}

func (n *network) addresses() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.asked...)
}

func clientOver(n *network) *oidc.Client {
	return oidc.New(&http.Client{Transport: n}, time.Now)
}

// An http:// issuer off this machine is not asked anything: its answers
// would cross the network unprotected.
func TestAnHTTPIssuerElsewhereIsNotAsked(t *testing.T) {
	t.Parallel()
	for _, issuer := range []string{"http://id.example.org", "http://192.168.1.20:9000/realms/home", "http://localhost.example.org"} {
		n := &network{}
		cfg := oidc.Config{Issuer: issuer, ClientID: "polyfin", RedirectURI: redirect}
		if _, err := clientOver(n).AuthorizationURL(t.Context(), cfg, oidc.NewFlow()); !errors.Is(err, oidc.ErrDiscovery) {
			t.Errorf("%s: %v", issuer, err)
		}
		if asked := n.addresses(); len(asked) != 0 {
			t.Errorf("%s: asked %v", issuer, asked)
		}
	}
}

// A proxy is never asked for an address on this machine, whichever case
// localhost is written in; it still carries the requests elsewhere.
func TestAddressesOnThisMachineSkipTheProxy(t *testing.T) {
	t.Parallel()
	var proxied atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		proxied.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(proxy.Close)
	proxyURL, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	provider := oidctest.New(t, "polyfin", "client secret")
	port := strings.TrimPrefix(provider.URL, "http://127.0.0.1")
	client := oidc.New(&http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}, time.Now)
	for _, issuer := range []string{provider.URL, "http://localhost" + port, "http://LOCALHOST" + port, "http://Localhost" + port, "http://[::1]" + port} {
		cfg := oidc.Config{Issuer: issuer, ClientID: "polyfin", RedirectURI: redirect}
		// Only 127.0.0.1 is the issuer the provider names; the others
		// fail on its discovery document, or on no answer, never at the
		// proxy.
		_, err := client.AuthorizationURL(t.Context(), cfg, oidc.NewFlow())
		if issuer == provider.URL && err != nil {
			t.Errorf("%s: %v", issuer, err)
		}
		if got := proxied.Load(); got != 0 {
			t.Fatalf("%s: the proxy was asked %d times", issuer, got)
		}
	}
	cfg := oidc.Config{Issuer: "http://id.example.org", ClientID: "polyfin", RedirectURI: redirect, AllowHTTP: true}
	if _, err := client.AuthorizationURL(t.Context(), cfg, oidc.NewFlow()); !errors.Is(err, oidc.ErrDiscovery) || proxied.Load() != 1 {
		t.Errorf("an address elsewhere: %v, the proxy asked %d times", err, proxied.Load())
	}
}

// An https:// issuer whose discovery document names an http:// endpoint
// elsewhere is refused, and so is a discovery document an https:// issuer
// sends to an http:// address: the keys are not fetched in clear.
func TestAnHTTPSIssuerKeepsToHTTPS(t *testing.T) {
	t.Parallel()
	cfg := oidc.Config{Issuer: "https://id.example.org", ClientID: "polyfin", RedirectURI: redirect}
	for name, n := range map[string]*network{
		"keys over http":       {jwks: "http://keys.example.org/jwks"},
		"discovery moved away": {moved: "http://id.example.org"},
	} {
		if _, err := clientOver(n).AuthorizationURL(t.Context(), cfg, oidc.NewFlow()); !errors.Is(err, oidc.ErrDiscovery) {
			t.Errorf("%s: %v", name, err)
		}
		for _, address := range n.addresses() {
			if strings.HasPrefix(address, "http://") {
				t.Errorf("%s: asked %s", name, address)
			}
		}
	}
	if _, err := clientOver(&network{}).AuthorizationURL(t.Context(), cfg, oidc.NewFlow()); err != nil {
		t.Errorf("https throughout: %v", err)
	}
}

// With AllowHTTP, an http:// issuer elsewhere and its http:// endpoints
// are asked as an https:// one.
func TestAllowHTTPAcceptsAnHTTPIssuerElsewhere(t *testing.T) {
	t.Parallel()
	n := &network{}
	cfg := oidc.Config{Issuer: "http://id.example.org", ClientID: "polyfin", RedirectURI: redirect, AllowHTTP: true}
	address, err := clientOver(n).AuthorizationURL(t.Context(), cfg, oidc.NewFlow())
	if err != nil || !strings.HasPrefix(address, "http://id.example.org/authorize?") {
		t.Errorf("%q %v", address, err)
	}
}

// Polyfin reaches the provider at an https:// address, or an http:// one
// on this machine; with allowHTTP, at an http:// address anywhere.
func TestAddressAllowed(t *testing.T) {
	t.Parallel()
	for address, want := range map[string][2]bool{
		"https://id.example.org":               {true, true},
		"https://192.168.1.20/realms/home":     {true, true},
		"http://localhost:9000":                {true, true},
		"http://LOCALHOST":                     {true, true},
		"http://127.0.0.1:9000/application/o/": {true, true},
		"http://127.8.9.10":                    {true, true},
		"http://[::1]:9000":                    {true, true},
		"http://[::ffff:127.0.0.1]":            {true, true},
		"http://id.example.org":                {false, true},
		"http://localhost.example.org":         {false, true},
		"http://10.0.0.2:8080":                 {false, true},
		"http://[fd00::2]":                     {false, true},
		"ftp://id.example.org":                 {false, false},
		"https://":                             {false, false},
		"id.example.org":                       {false, false},
	} {
		for i, allowHTTP := range []bool{false, true} {
			if got := oidc.AddressAllowed(address, allowHTTP); got != want[i] {
				t.Errorf("%s, allowHTTP %v: %v", address, allowHTTP, got)
			}
		}
	}
}
