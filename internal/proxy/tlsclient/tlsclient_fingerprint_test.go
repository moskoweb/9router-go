package tlsclient

import (
	"net/http"
	"testing"

	tls "github.com/bogdanfinn/utls"
)

// specFacts is the part of a ClientHelloSpec a fingerprint is computed from.
// Mirrors internal/proxy/executor/opencode_stealth_fingerprint_test.go's
// factsOf/specFacts exactly, so a regression here is caught the same way a
// regression in the OpenCode stealth profile already is.
type specFacts struct {
	alpn      []string
	curves    []tls.CurveID
	keyShares []tls.CurveID
	sigalgs   []tls.SignatureScheme
}

func factsOf(t *testing.T, spec tls.ClientHelloSpec) specFacts {
	t.Helper()
	var facts specFacts
	for _, ext := range spec.Extensions {
		switch e := ext.(type) {
		case *tls.ALPNExtension:
			facts.alpn = e.AlpnProtocols
		case *tls.SupportedCurvesExtension:
			facts.curves = e.Curves
		case *tls.KeyShareExtension:
			for _, ks := range e.KeyShares {
				facts.keyShares = append(facts.keyShares, ks.Group)
			}
		case *tls.SignatureAlgorithmsExtension:
			facts.sigalgs = e.SupportedSignatureAlgorithms
		}
	}
	return facts
}

func containsCurve(curves []tls.CurveID, want tls.CurveID) bool {
	for _, c := range curves {
		if c == want {
			return true
		}
	}
	return false
}

// TestChromeProfile_Fingerprint pins the shape of the ClientHello
// NewFingerprintedClient sends, so a future tls-client/utls bump that
// silently changes the Chrome_152_PSK profile (or a local edit that swaps
// the profile this package uses) fails this test instead of fails silently
// in production months later as a WAF block nobody can explain.
func TestChromeProfile_Fingerprint(t *testing.T) {
	spec, err := ChromeProfileForTest().GetClientHelloSpec()
	if err != nil {
		t.Fatalf("GetClientHelloSpec: %v", err)
	}
	facts := factsOf(t, spec)

	t.Run("ALPN offers h2 then http/1.1, matching a real Chrome negotiation order", func(t *testing.T) {
		if len(facts.alpn) != 2 || facts.alpn[0] != "h2" || facts.alpn[1] != "http/1.1" {
			t.Errorf("ALPN = %v, want [h2 http/1.1]", facts.alpn)
		}
	})

	t.Run("supported curves lead with GREASE then the post-quantum hybrid group", func(t *testing.T) {
		// Chrome sends a GREASE value first in every extension list that
		// enumerates a choice, so it is not the real first preference — the
		// hybrid group right after it is.
		if len(facts.curves) < 2 || facts.curves[1] != tls.X25519MLKEM768 {
			t.Errorf("curves = %v, want GREASE then X25519MLKEM768", facts.curves)
		}
		if !containsCurve(facts.curves, tls.X25519) {
			t.Error("curves must still include classical X25519")
		}
	})

	t.Run("key shares send GREASE, the hybrid group, then the classical fallback", func(t *testing.T) {
		if len(facts.keyShares) != 3 || facts.keyShares[1] != tls.X25519MLKEM768 || facts.keyShares[2] != tls.X25519 {
			t.Errorf("key shares = %v, want [GREASE X25519MLKEM768 X25519]", facts.keyShares)
		}
	})

	t.Run("signature algorithms carry the full Chrome 152 ladder", func(t *testing.T) {
		if len(facts.sigalgs) != 12 {
			t.Fatalf("sigalgs = %d entries, want 12 (GREASE + 3 ML-DSA + 8 classical)", len(facts.sigalgs))
		}
		last := facts.sigalgs[len(facts.sigalgs)-1]
		if last != tls.PKCS1WithSHA512 {
			t.Errorf("last sigalg = %v, want PKCS1WithSHA512", last)
		}
	})

	t.Run("cipher suites and extension count are pinned", func(t *testing.T) {
		if len(spec.CipherSuites) != 16 {
			t.Errorf("cipher suites = %d, want 16 (GREASE + 15 real)", len(spec.CipherSuites))
		}
		if len(spec.Extensions) != 20 {
			t.Errorf("extensions = %d, want 20", len(spec.Extensions))
		}
	})
}

// TestNewFingerprintedClient_BuildsWithAndWithoutProxy pins the one
// behavioral contract this package exists to satisfy: both forms must
// construct successfully, the direct one for a connection with no proxy
// pool assigned and the proxied one for a connection that has one.
func TestNewFingerprintedClient_BuildsWithAndWithoutProxy(t *testing.T) {
	t.Run("no proxy", func(t *testing.T) {
		client, err := NewFingerprintedClient("")
		if err != nil {
			t.Fatalf("NewFingerprintedClient(\"\"): %v", err)
		}
		if client == nil || client.Transport == nil {
			t.Fatal("expected a non-nil *http.Client with a Transport")
		}
	})

	t.Run("with proxy", func(t *testing.T) {
		client, err := NewFingerprintedClient("http://proxy.example.internal:8080")
		if err != nil {
			t.Fatalf("NewFingerprintedClient(proxy): %v", err)
		}
		if client == nil || client.Transport == nil {
			t.Fatal("expected a non-nil *http.Client with a Transport")
		}
	})
}

// TestRoundTripper_IsHTTPClient confirms the returned value satisfies every
// call site in this repository's shared forwarding path — they all take a
// concrete *http.Client, never an interface — by typing it as one at compile
// time, and that the Transport honours CloseIdleConnections, which
// internal/proxy.send's dead-keep-alive retry depends on.
func TestRoundTripper_IsHTTPClient(t *testing.T) {
	client, err := NewFingerprintedClient("")
	if err != nil {
		t.Fatalf("NewFingerprintedClient: %v", err)
	}
	var _ *http.Client = client

	closer, ok := client.Transport.(interface{ CloseIdleConnections() })
	if !ok {
		t.Fatal("transport must implement CloseIdleConnections for internal/proxy.send's retry path")
	}
	closer.CloseIdleConnections() // must not panic
}

func TestParseProxyURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		wantNil bool
	}{
		{name: "empty is nil, no error", input: "", wantNil: true},
		{name: "valid http proxy", input: "http://user:pass@proxy.example:8080"},
		{name: "missing scheme", input: "proxy.example:8080", wantErr: true},
		{name: "missing host", input: "http://", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseProxyURL(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseProxyURL(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if tt.wantNil && got != nil {
				t.Errorf("ParseProxyURL(%q) = %v, want nil", tt.input, got)
			}
		})
	}
}
