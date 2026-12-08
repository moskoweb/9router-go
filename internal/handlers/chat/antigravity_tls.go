package chat

import (
	"net/http"
	"net/url"
	"os"
	"sync"

	"9router/proxy/internal/log"
	"9router/proxy/internal/proxy"
	"9router/proxy/internal/proxy/tlsclient"
)

// Antigravity (Google Cloud Code Assist, cloudcode-pa.googleapis.com) is an
// OAuth session, not an API key, and runs this gateway from a datacenter IP —
// exactly the profile a WAF in front of a high-value OAuth endpoint is most
// likely to flag on Go's net/http TLS/HTTP2 fingerprint alone. This gives the
// antigravity lane the same Chrome-fingerprinted transport the deepseek-web,
// gemini-web, grok-web and opencode executors already use (tlsclient wraps
// github.com/bogdanfinn/tls-client; see internal/proxy/tlsclient/tlsclient.go
// for why the three OAuth lanes share one profile and one builder).
//
// Scope: only antigravity. gemini-cli shares this handler but authenticates
// against a different Google surface with a different risk profile and was
// not in the requested migration; its traffic is left on the ordinary pooled
// *http.Client.

const maxAntigravityTLSClients = 64

var (
	antigravityTLSMu      sync.Mutex
	antigravityTLSClients = make(map[string]*http.Client, maxAntigravityTLSClients)
)

// antigravityTLSTarget is a fixed placeholder used only to ask the
// connection's resolved client which proxy (if any) it dials through;
// mirrors stealthProxyFrom's own placeholder approach in
// internal/proxy/executor/stealth_headers.go.
const antigravityTLSTarget = "https://cloudcode-pa.googleapis.com"

// antigravityFingerprintedClient returns a Chrome-fingerprinted *http.Client
// for the antigravity provider, preserving whatever proxy pool the
// connection's ordinary client was already resolved to dial through.
//
// reference is the connection's pool-resolved *http.Client (httpClient in
// forwardGeminiNativeRequest): the proxy pool was already picked for this
// connection before this function runs, so the proxy URL is read back off it
// rather than re-resolved, the same pattern opencodeProxyFrom and
// stealthProxyFrom use for the other browser-fidelity transports in this
// codebase.
//
// A failure to build the fingerprinted client (e.g. an unparseable proxy
// URL) falls back to reference rather than failing the request: the
// fingerprint is a defence-in-depth measure layered onto a working path, not
// a requirement the request cannot proceed without — the same reasoning
// deepseek_web_transport.go documents for why its own stack is optional
// (DEEPSEEK_WEB_PLAIN_HTTP).
func antigravityFingerprintedClient(reference *http.Client) *http.Client {
	proxyURL := ""
	if reference != nil {
		if target, err := url.Parse(antigravityTLSTarget); err == nil {
			proxyURL = proxy.ProxyURLForTarget(reference, target)
		}
	}

	antigravityTLSMu.Lock()
	defer antigravityTLSMu.Unlock()
	if client, ok := antigravityTLSClients[proxyURL]; ok {
		return client
	}

	client, err := tlsclient.NewFingerprintedClient(proxyURL)
	if err != nil {
		log.Warn("antigravity", "fingerprinted TLS client build failed, falling back to plain HTTP", "error", err)
		return reference
	}
	if len(antigravityTLSClients) >= maxAntigravityTLSClients {
		for key, victim := range antigravityTLSClients {
			victim.CloseIdleConnections()
			delete(antigravityTLSClients, key)
			break
		}
	}
	antigravityTLSClients[proxyURL] = client
	return client
}

// antigravityPlainHTTP reports whether the fingerprinted stack is turned
// off, mirroring the escape hatch every other browser-fidelity transport in
// this codebase exposes (deepSeekWebPlainHTTP, opencodePlainHTTP).
func antigravityPlainHTTP() bool {
	return os.Getenv("ANTIGRAVITY_PLAIN_HTTP") == "1"
}
