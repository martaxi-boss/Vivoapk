// Package oidc signs people in with an OpenID Connect provider, with the
// standard library alone: the provider's discovery document and keys
// (JWKS), the authorization code flow with PKCE, a state and a nonce, and
// the checks of the ID token, signed with RS256 or ES256 (OpenID Connect
// Core 1.0, sections 3.1 and 3.1.3.7).
//
// Nothing here logs, and no error holds a token, a code or a secret: an
// error tells which check failed, never what was checked.
package oidc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/moodiness/polyfin/internal/redirect"
)

const (
	// Skew is the difference between Polyfin's clock and the provider's
	// that the ID token's times allow.
	Skew = 2 * time.Minute
	// maxAnswer bounds what the provider's answers are read up to.
	maxAnswer = 1 << 20
	// metadataLife is how long the discovery document is kept.
	metadataLife = time.Hour
	// keysAgain is how long after the keys were fetched a token signed
	// with a key they lack fetches them again: a provider rotating its
	// keys is followed at once, and tokens naming made-up keys cannot have
	// Polyfin ask the provider at every attempt.
	keysAgain = 30 * time.Second
)

var (
	// ErrDiscovery reports a provider whose discovery document or keys
	// could not be read, or do not describe the issuer configured.
	ErrDiscovery = errors.New("the provider's discovery failed")
	// ErrExchange reports a code the provider's token endpoint refused, or
	// an answer without an ID token.
	ErrExchange = errors.New("the provider refused the code")
	// ErrToken reports an ID token refused: its form, its signature, or
	// one of its claims. Wrapped errors tell which.
	ErrToken = errors.New("invalid ID token")
)

// Config is the provider and Polyfin's client at it.
type Config struct {
	// Issuer is the provider's issuer identifier, exactly as its discovery
	// document and its ID tokens give it.
	Issuer string
	// ClientID and ClientSecret are Polyfin's client at the provider; a
	// public client has no secret, PKCE standing for it.
	ClientID     string
	ClientSecret string
	// RedirectURI is where the provider sends the browser back, exactly as
	// registered at the provider.
	RedirectURI string
	// Groups asks for the groups scope too, when the provider lists it.
	Groups bool
	// AllowHTTP accepts http:// addresses for the issuer and its
	// endpoints anywhere, not only on this machine (see AddressAllowed).
	AllowHTTP bool
}

// Flow is what a sign-in keeps between leaving for the provider and coming
// back: the state that ties the return to its start, the nonce the ID
// token must hold, and the PKCE code verifier.
type Flow struct {
	State    string
	Nonce    string
	Verifier string
}

// NewFlow makes a flow of fresh random values.
func NewFlow() Flow {
	return Flow{State: random(), Nonce: random(), Verifier: random()}
}

// random is 32 random bytes in base64url: 43 characters, a valid PKCE
// verifier (RFC 7636, section 4.1).
func random() string {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	return base64.RawURLEncoding.EncodeToString(raw)
}

// challenge is the S256 code challenge of verifier (RFC 7636, section 4.2).
func challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// metadata is what Polyfin reads of the discovery document (OpenID Connect
// Discovery 1.0, section 3).
type metadata struct {
	Issuer                string   `json:"issuer"`
	AuthorizationEndpoint string   `json:"authorization_endpoint"`
	TokenEndpoint         string   `json:"token_endpoint"`
	JWKSURI               string   `json:"jwks_uri"`
	ScopesSupported       []string `json:"scopes_supported"`
	TokenAuthMethods      []string `json:"token_endpoint_auth_methods_supported"`
}

// provider is what Polyfin keeps of the provider: its discovery document
// and its keys.
type provider struct {
	issuer   string
	metadata metadata
	fetched  time.Time
	keys     []key
	keysAt   time.Time
}

// Client follows one provider at a time, the one configured last, and
// keeps its discovery document and keys.
type Client struct {
	http *http.Client
	now  func() time.Time
	mu   sync.Mutex
	// current is the provider of the last issuer asked; its fields are
	// read and changed under mu.
	current *provider
}

// New returns a client that reaches the provider with client and tells
// the time with now. It follows the redirects client follows, but none
// from an https:// address, or an http:// one on this machine, to an
// http:// one elsewhere: the keys and tokens of a provider at such an
// address are never fetched in clear. Its proxy, if any, is asked for no
// address on this machine (see direct).
func New(client *http.Client, now func() time.Time) *Client {
	own := *client
	own.Transport = direct(client.Transport)
	follow := client.CheckRedirect
	own.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if allowedURL(via[0].URL, false) && !allowedURL(request.URL, false) {
			return fmt.Errorf("%w: a redirect to an http address", ErrDiscovery)
		}
		if follow != nil {
			return follow(request, via)
		}
		// Go's client's own rule, without CheckRedirect.
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	return &Client{http: &own, now: now}
}

// direct returns transport, http.DefaultTransport when nil, with a proxy
// that is never asked for an address on this machine, however its name is
// written: Go's own rule passes localhost in lower case alone, and a proxy
// would carry the request across the network.
func direct(transport http.RoundTripper) http.RoundTripper {
	if transport == nil {
		transport = http.DefaultTransport
	}
	t, ok := transport.(*http.Transport)
	if !ok || t.Proxy == nil {
		return transport
	}
	t = t.Clone()
	proxy := t.Proxy
	t.Proxy = func(request *http.Request) (*url.URL, error) {
		if loopback(request.URL.Hostname()) {
			return nil, nil
		}
		return proxy(request)
	}
	return t
}

// AuthorizationURL is the provider's page the browser goes to: the
// authorization code flow with PKCE (S256), flow's state and nonce, and
// the scopes openid, profile and email, those two when the provider lists
// them or lists no scope, and groups when cfg asks for it and the provider
// lists it.
func (c *Client) AuthorizationURL(ctx context.Context, cfg Config, flow Flow) (string, error) {
	m, err := c.discover(ctx, cfg)
	if err != nil {
		return "", err
	}
	scopes := []string{"openid"}
	for _, scope := range []string{"profile", "email"} {
		if len(m.ScopesSupported) == 0 || slices.Contains(m.ScopesSupported, scope) {
			scopes = append(scopes, scope)
		}
	}
	if cfg.Groups && slices.Contains(m.ScopesSupported, "groups") {
		scopes = append(scopes, "groups")
	}
	address, err := url.Parse(m.AuthorizationEndpoint)
	if err != nil {
		return "", ErrDiscovery
	}
	query := address.Query()
	query.Set("response_type", "code")
	query.Set("client_id", cfg.ClientID)
	query.Set("redirect_uri", cfg.RedirectURI)
	query.Set("scope", strings.Join(scopes, " "))
	query.Set("state", flow.State)
	query.Set("nonce", flow.Nonce)
	query.Set("code_challenge", challenge(flow.Verifier))
	query.Set("code_challenge_method", "S256")
	address.RawQuery = query.Encode()
	return address.String(), nil
}

// SignIn exchanges the code the provider gave the browser for an ID token,
// with flow's code verifier, and returns the token's claims once it passes
// every check (see Verify).
func (c *Client) SignIn(ctx context.Context, cfg Config, code string, flow Flow) (Claims, error) {
	m, err := c.discover(ctx, cfg)
	if err != nil {
		return nil, err
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {cfg.RedirectURI},
		"code_verifier": {flow.Verifier},
		"client_id":     {cfg.ClientID},
	}
	// client_secret_basic is the default method (OpenID Connect Discovery
	// 1.0, token_endpoint_auth_methods_supported); a provider that lists
	// only client_secret_post gets the secret in the form.
	post := cfg.ClientSecret != "" && len(m.TokenAuthMethods) > 0 &&
		!slices.Contains(m.TokenAuthMethods, "client_secret_basic") && slices.Contains(m.TokenAuthMethods, "client_secret_post")
	if post {
		form.Set("client_secret", cfg.ClientSecret)
	}
	// The form holds the code and the verifier, and the secret for some:
	// it goes to no other host a redirect names.
	request, err := http.NewRequestWithContext(redirect.SecretBody(ctx), http.MethodPost, m.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, ErrDiscovery
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")
	if cfg.ClientSecret != "" && !post {
		// RFC 6749, section 2.3.1: both form-encoded before the encoding.
		request.SetBasicAuth(url.QueryEscape(cfg.ClientID), url.QueryEscape(cfg.ClientSecret))
	}
	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: the token endpoint did not answer", ErrExchange)
	}
	defer response.Body.Close()
	var answer struct {
		IDToken string `json:"id_token"`
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: the token endpoint answered %d", ErrExchange, response.StatusCode)
	}
	if json.NewDecoder(io.LimitReader(response.Body, maxAnswer)).Decode(&answer) != nil || answer.IDToken == "" {
		return nil, fmt.Errorf("%w: no ID token", ErrExchange)
	}
	return c.Verify(ctx, cfg, answer.IDToken, flow.Nonce)
}

// discover returns the provider's discovery document, fetched again once
// metadataLife old. The document must name the issuer configured,
// exactly, and give its endpoints. The issuer and the endpoints must be
// addresses cfg allows (see AddressAllowed): the issuer is not asked
// otherwise.
func (c *Client) discover(ctx context.Context, cfg Config) (metadata, error) {
	issuer := cfg.Issuer
	if !AddressAllowed(issuer, cfg.AllowHTTP) {
		return metadata{}, fmt.Errorf("%w: the issuer is an http address", ErrDiscovery)
	}
	c.mu.Lock()
	p := c.current
	if p != nil && p.issuer == issuer && c.now().Sub(p.fetched) < metadataLife {
		m := p.metadata
		c.mu.Unlock()
		return m, m.endpointsAllowed(cfg.AllowHTTP)
	}
	c.mu.Unlock()
	var m metadata
	if err := c.get(ctx, strings.TrimSuffix(issuer, "/")+"/.well-known/openid-configuration", &m); err != nil {
		return metadata{}, err
	}
	if m.Issuer != issuer {
		return metadata{}, ErrDiscovery
	}
	if err := m.endpointsAllowed(cfg.AllowHTTP); err != nil {
		return metadata{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.current == nil || c.current.issuer != issuer || c.current.metadata.JWKSURI != m.JWKSURI {
		c.current = &provider{issuer: issuer}
	}
	c.current.metadata, c.current.fetched = m, c.now()
	return m, nil
}

// endpointsAllowed is ErrDiscovery when an endpoint of m is not an
// address allowHTTP allows (see AddressAllowed).
func (m metadata) endpointsAllowed(allowHTTP bool) error {
	for _, address := range []string{m.AuthorizationEndpoint, m.TokenEndpoint, m.JWKSURI} {
		if !AddressAllowed(address, allowHTTP) {
			return fmt.Errorf("%w: an endpoint is not an allowed address", ErrDiscovery)
		}
	}
	return nil
}

// AddressAllowed reports whether Polyfin reaches the provider at address:
// an https:// address with a host, or an http:// one on this machine, at
// localhost, in any case, or a loopback IP address, which no network
// carries; with allowHTTP, any http:// address with a host. Over http://
// elsewhere, the provider's answers, its keys and tokens among them, cross
// the network unprotected.
func AddressAllowed(address string, allowHTTP bool) bool {
	parsed, err := url.Parse(address)
	return err == nil && allowedURL(parsed, allowHTTP)
}

func allowedURL(address *url.URL, allowHTTP bool) bool {
	if address.Host == "" {
		return false
	}
	switch address.Scheme {
	case "https":
		return true
	case "http":
		return allowHTTP || loopback(address.Hostname())
	}
	return false
}

// loopback reports whether host, an address's host name, is this machine.
func loopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.Unmap().IsLoopback()
}

// get reads the JSON document at address into into.
func (c *Client) get(ctx context.Context, address string, into any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return ErrDiscovery
	}
	request.Header.Set("Accept", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return ErrDiscovery
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return ErrDiscovery
	}
	if json.NewDecoder(io.LimitReader(response.Body, maxAnswer)).Decode(into) != nil {
		return ErrDiscovery
	}
	return nil
}
