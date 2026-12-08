### Chrome-fingerprinted TLS transport for Antigravity OAuth (partial: Claude, Kiro pending)

- Added `internal/proxy/tlsclient`, a single reusable builder
  (`NewFingerprintedClient(proxyURL string) (*http.Client, error)`) for OAuth
  executors that talk to WAF-protected endpoints from a datacenter IP. It
  wraps `github.com/bogdanfinn/tls-client` + `github.com/bogdanfinn/utls`
  (both already direct dependencies — no new module added, per AGENTS.md
  §4.F) behind a genuine `http.RoundTripper`, so the returned value is a real
  `*http.Client` usable at every existing call site unmodified. The transport
  config (profile, dialer timeouts, no-redirect, empty cookie jar) mirrors
  `internal/proxy/executor/deepseek_web_transport.go`'s already-proven
  `newDeepSeekTransport` exactly, reusing `profiles.Chrome_152_PSK` — the
  same profile, not a new one.
- Wired the builder into the **Antigravity** (Google Cloud Code Assist)
  OAuth lane only (`internal/handlers/chat/antigravity_tls.go`,
  `forwardGeminiNativeRequest` in `gemini_handler.go`). The fingerprinted
  client is cached per resolved proxy URL (bounded, 64 entries, same
  random-eviction pattern as `opencodeClients`/`proxyClients`), preserves
  whichever proxy pool the connection's ordinary client was already
  resolved to dial through (`proxy.ProxyURLForTarget`), and falls back to
  the plain pooled client on a build error or when `ANTIGRAVITY_PLAIN_HTTP=1`
  is set — the same escape-hatch pattern every other browser-fidelity
  transport in this repo exposes (`DEEPSEEK_WEB_PLAIN_HTTP`,
  `OPENCODE_PLAIN_HTTP`). `gemini-cli`, which shares the same handler but
  authenticates against a different Google surface, is unaffected — it was
  not part of the requested scope and keeps the ordinary pooled client.
- **Interface compatibility decision**: `tls_client.HttpClient` speaks
  `github.com/bogdanfinn/fhttp`'s request/response types, not `net/http`'s.
  Every call site these clients are handed to — `proxy.ForwardGemini`,
  `proxy.ForwardOpenAI`/`proxy.DoRequest`, the gzip gate in
  `proxy.shouldGzipRequest`, the proxy/strict-replay logic in `proxy.go` — is
  written against a concrete `*http.Client`, shared by the whole provider
  catalog (60+ providers), not an interface. Rather than widen that shared
  surface for three OAuth lanes, `tlsclient.NewFingerprintedClient` does the
  conversion the other direction: an `http.RoundTripper` wraps the
  `tls_client.HttpClient` and converts `net/http.Request`/`.Response` to and
  from `fhttp`'s types on every call, then hands back
  `&http.Client{Transport: thatRoundTripper}`. Every existing caller
  signature is therefore untouched — no `ForwardKiro`/`ForwardGemini`/
  `ForwardOpenAI` signature change was needed for the provider that *is*
  migrated. The adapter also implements `CloseIdleConnections()`, which
  `internal/proxy.send`'s dead-keep-alive retry depends on.
- **Known cost of that choice**: `proxy.ProxyURLForTarget`'s
  `unwrapHTTPTransport` cannot see through the new `http.RoundTripper` to
  read a proxy back off it (the same way it already cannot see through any
  other unrecognized `RoundTripper` — this is not a new gap, it degrades the
  same way the existing default case does). `antigravityFingerprintedClient`
  resolves the proxy from the connection's *original* pooled client before
  building the fingerprinted one, and passes it in explicitly, so the
  operator's proxy assignment is preserved. A caller that needs the
  fingerprinted client's own resolved proxy back out of it (there is none
  today) would need a new accessor.
- Tests: `internal/proxy/tlsclient/tlsclient_fingerprint_test.go`, following
  the `opencode_stealth_fingerprint_test.go` pattern exactly — extracts
  `specFacts` (ALPN, curves, key shares, signature algorithms) from the
  resulting `tls.ClientHelloSpec` and pins them against the real
  `Chrome_152_PSK` profile values (GREASE-first ordering included), so a
  future `tls-client`/`utls` bump that silently changes the profile fails
  this test instead of failing silently as an unexplained WAF block months
  later. Also covers `NewFingerprintedClient("")` and
  `NewFingerprintedClient("http://proxy:8080")` both constructing without
  error, and that the returned value type-checks as `*http.Client` and
  implements `CloseIdleConnections()`.

**Pending (not migrated in this change): Claude OAuth, Kiro.** Both dispatch
through the shared `proxy.DoRequest`/`proxy.send` path
(`internal/proxy/proxy.go`), which ~60 non-OAuth providers also use for
proxy-replay-on-failure, insecure-TLS-retry-on-cert-failure, and
dead-keep-alive-retry logic, all written against a concrete `*http.Client`
and reached from deep inside that shared function rather than from a single
call site an executor controls. Antigravity's `proxy.ForwardGemini` is a
narrower, OAuth-dedicated function with no such shared retry machinery,
which is why it was the safe first migration. Giving Claude and Kiro the
same transport needs either: (a) a second, Kiro/Claude-specific forwarding
path mirroring `ForwardGemini`'s shape instead of going through
`proxy.DoRequest`, or (b) teaching `proxy.send`'s retry paths to recognize
this package's `RoundTripper` the way they already special-case
`forbidDirectReplayTransport`/`FallbackTransport`. Both are a larger,
separate change than the surgically-scoped one requested here, and
touching the shared `proxy.go` retry logic for three OAuth lanes risks the
~60 non-OAuth providers that also depend on it. Flagged for a follow-up PR.
