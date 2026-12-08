// Package tlsclient builds an *http.Client whose TLS ClientHello mimics a
// real Chrome browser, for OAuth executors that talk to WAF-protected
// endpoints from a datacenter IP (Claude/Anthropic OAuth, Antigravity/Google
// Cloud Code, Kiro/AWS CodeWhisperer).
//
// Why this exists: Go's net/http writes its own distinctive TLS ClientHello
// and HTTP/2 SETTINGS. A request from a datacenter IP carrying that
// fingerprint is an easy signal for a WAF in front of a high-value OAuth
// endpoint to flag, independent of credentials or headers. The three
// providers above are all personal/corporate OAuth sessions, which makes
// them the highest-value targets for exactly that kind of block — and
// already the costliest to lose (a banned OAuth account is not a rotated API
// key).
//
// The fix already lives in this repository for three other providers
// (deepseek-web, gemini-web, grok-web, opencode): github.com/bogdanfinn/
// tls-client + github.com/bogdanfinn/utls, a pure-Go uTLS stack that can
// replay a specific browser's handshake byte for byte (AGENTS.md §4.F: a
// pure-Go dependency already in go.mod, no new import, no cgo). This package
// is the single reusable builder for the three OAuth callers, rather than a
// fourth copy of the transport each executor in deepseek_web_transport.go /
// opencode_stealth.go built for itself.
//
// Interface shape, and why it is *http.Client and not tls_client.HttpClient:
// tls_client.HttpClient speaks github.com/bogdanfinn/fhttp's *Request/
// *Response, which is a different (if structurally similar) type from
// net/http's. Every call site this package's clients are handed to —
// proxy.ForwardGemini, proxy.ForwardOpenAI (via proxy.DoRequest), the gzip
// gate in proxy.shouldGzipRequest, the proxy/strict-replay logic in
// proxy.go — is written against *http.Client concretely, and changing that
// across the shared forwarding path the whole provider catalog uses is out
// of scope for three OAuth lanes. So this package does the inverse of what
// deepseek_web_transport.go/opencode_stealth.go do: instead of keeping the
// fhttp types and converting responses back to *http.Response at the
// executor's call boundary, it wraps the tls-client HttpClient in an
// http.RoundTripper that performs that conversion on every call, and hands
// back a genuine *http.Client{Transport: that round tripper}. Every existing
// caller keeps working unmodified; the fingerprint lives entirely inside the
// transport.
//
// The cost of that choice: proxy.ProxyURLForTarget's assumption (unwrap down
// to a *http.Transport to read its Proxy func) does not see through this
// RoundTripper, so a client built by NewFingerprintedClient reports no
// detectable proxy to that helper. That already degrades safely today for
// every other unknown RoundTripper (unwrapHTTPTransport's default case
// returns nil, and callers treat "no proxy detected" as "direct, nothing to
// replay around"): this package's callers must resolve a proxy and pass it
// into NewFingerprintedClient's proxyURL argument themselves, as the
// deepseek-web/opencode transports already do via stealthProxyFrom /
// opencodeProxyFrom, rather than rely on the generic client-introspection
// path.
package tlsclient

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	fhttp "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

// chromeProfile is the Chrome build the fingerprint is taken from, the same
// newest-pure-Go-profile choice deepSeekWebTLSProfile documents in
// internal/proxy/executor/deepseek_web_transport.go: it is named once so a
// later profile bump only has to change one line, and the decision ("use the
// same profile as the already-proven deepseek-web lane rather than invent a
// new one") lives next to the value it governs.
var chromeProfile = profiles.Chrome_152_PSK

// NewFingerprintedClient builds an *http.Client whose TLS ClientHello mimics
// Chrome, for an OAuth executor that talks to a WAF-protected endpoint from a
// datacenter IP. proxyURL may be empty for a client that dials direct.
//
// The dialer, redirect and cookie-jar configuration mirror
// newDeepSeekTransport (internal/proxy/executor/deepseek_web_transport.go)
// exactly — the one browser-fidelity transport in this codebase that has run
// in production — rather than inventing a second configuration: a 10s dial
// timeout, no redirect following (the callers here are JSON APIs, not
// documents; a redirect would hide the real answer behind a login page), and
// an empty cookie jar (these OAuth endpoints authenticate on the Bearer
// token the caller sets per request, not a browser-issued cookie, so the jar
// exists only to satisfy the option and never gets seeded).
//
// A single shared Chrome profile is used for all three callers (Claude
// OAuth, Antigravity, Kiro) rather than a parameter per provider: the WAF
// signal these endpoints are being hardened against is "does this look like
// any real browser", not a per-site fingerprint choice, so the three OAuth
// lanes have no reason to present different Chrome versions to three
// different Google/Anthropic/AWS edges. A provider that is later found to
// need a distinct profile can add a parameter then; adding one now with a
// single caller would be an unused abstraction (AGENTS.md §4.D).
func NewFingerprintedClient(proxyURL string) (*http.Client, error) {
	options := []tls_client.HttpClientOption{
		tls_client.WithTimeoutSeconds(0),
		tls_client.WithClientProfile(chromeProfile),
		tls_client.WithRandomTLSExtensionOrder(),
		tls_client.WithCookieJar(tls_client.NewCookieJar()),
		tls_client.WithDialer(net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}),
		tls_client.WithNotFollowRedirects(),
	}
	if trimmed := strings.TrimSpace(proxyURL); trimmed != "" {
		options = append(options, tls_client.WithProxyUrl(trimmed))
	}
	inner, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(), options...)
	if err != nil {
		return nil, fmt.Errorf("tlsclient: build fingerprinted TLS client: %w", err)
	}
	return &http.Client{
		// No redirect-following of its own: redirects are already disabled
		// inside the tls-client transport above (WithNotFollowRedirects), and
		// a second layer here would only redescribe the same decision.
		Transport: &roundTripper{inner: inner},
	}, nil
}

// roundTripper adapts a tls_client.HttpClient (which speaks fhttp's request
// and response types) to the standard http.RoundTripper interface, so a
// *http.Client built on it is indistinguishable, at every call site in this
// repository, from one built on net/http's own transport.
type roundTripper struct {
	inner tls_client.HttpClient
}

func (rt *roundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	freq, err := toFHTTPRequest(req)
	if err != nil {
		return nil, fmt.Errorf("tlsclient: build upstream request: %w", err)
	}
	fresp, err := rt.inner.Do(freq)
	if err != nil {
		return nil, err
	}
	return toHTTPResponse(fresp), nil
}

// CloseIdleConnections lets the shared caller path
// (internal/proxy/proxy.go's send, which retries a dead keep-alive socket by
// calling client.CloseIdleConnections before redialing) reach the real
// connection pool. Without this, *http.Client.CloseIdleConnections silently
// does nothing for a Transport that does not implement the interface it
// probes for, and a retry after a reaped idle socket would redial into the
// same dead pool.
func (rt *roundTripper) CloseIdleConnections() {
	rt.inner.CloseIdleConnections()
}

// toFHTTPRequest converts a net/http.Request into the fhttp.Request the
// wrapped tls-client transport expects, preserving the method, URL, header,
// context and body. The body is read into memory and GetBody is populated
// with a fresh reader per call: tls_client.HttpClient.Do takes an *fhttp.
// Request value, not a net/http one, so the bytes must cross the type
// boundary once per RoundTrip call regardless, and GetBody is what lets
// internal/proxy.send's own dead-keep-alive retry rebuild the body for a
// second attempt through this same RoundTripper.
func toFHTTPRequest(req *http.Request) (*fhttp.Request, error) {
	var bodyBytes []byte
	if req.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read request body: %w", err)
		}
	}
	freq, err := fhttp.NewRequestWithContext(req.Context(), req.Method, req.URL.String(), bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	for name, values := range req.Header {
		for _, v := range values {
			freq.Header.Add(name, v)
		}
	}
	if req.Host != "" {
		freq.Host = req.Host
	}
	freq.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(bodyBytes)), nil
	}
	freq.ContentLength = int64(len(bodyBytes))
	return freq, nil
}

// toHTTPResponse converts an fhttp.Response back into the net/http.Response
// shape every caller in this repository reads (the streaming path hands the
// body straight to the SSE reader; the JSON path reads it into an envelope).
// Mirrors deepSeekHTTPResponse in
// internal/proxy/executor/deepseek_web_transport.go, the existing
// fhttp->net/http conversion this package intentionally does not duplicate a
// third time by generalizing — see that file for why.
func toHTTPResponse(resp *fhttp.Response) *http.Response {
	header := make(http.Header, len(resp.Header))
	for name, values := range resp.Header {
		header[http.CanonicalHeaderKey(name)] = append(header[http.CanonicalHeaderKey(name)], values...)
	}
	return &http.Response{
		Status:        resp.Status,
		StatusCode:    resp.StatusCode,
		Proto:         resp.Proto,
		ProtoMajor:    resp.ProtoMajor,
		ProtoMinor:    resp.ProtoMinor,
		Header:        header,
		Body:          resp.Body,
		ContentLength: resp.ContentLength,
		Close:         resp.Close,
		Uncompressed:  resp.Uncompressed,
	}
}

// ChromeProfileForTest exposes the configured profile to this package's own
// tests without widening the exported surface for production callers, which
// have no reason to know which Chrome build is behind NewFingerprintedClient.
var ChromeProfileForTest = func() profiles.ClientProfile { return chromeProfile }

// ParseProxyURL validates a proxy URL the same way the rest of this
// codebase's proxy-pool resolution does (scheme and host both present),
// so a caller can fail fast with a clear error instead of a confusing
// TLS-client construction failure deep inside tls_client.NewHttpClient.
func ParseProxyURL(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("tlsclient: invalid proxy url %q: %w", raw, err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("tlsclient: proxy url %q has no scheme or host", raw)
	}
	return parsed, nil
}
