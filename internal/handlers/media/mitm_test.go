package media

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"9router/proxy/internal/auth"
	"9router/proxy/internal/middleware"
)

// fakeMITMManager stands in for *mitm.Manager so these tests never touch
// /etc/hosts, never bind :443, and never shell out to sudo — exactly what the
// real Manager does and exactly what a CI/sandbox environment without root
// cannot do cleanly.
type fakeMITMManager struct {
	enableErr  error
	disableErr error
	status     map[string]any
	enableN    int
	disableN   int
}

func (f *fakeMITMManager) Enable() error {
	f.enableN++
	return f.enableErr
}

func (f *fakeMITMManager) Disable() error {
	f.disableN++
	return f.disableErr
}

func (f *fakeMITMManager) Status() map[string]any {
	if f.status != nil {
		return f.status
	}
	return map[string]any{
		"running":      false,
		"ca_installed": false,
		"mitm_dir":     "/tmp/mitm",
		"dns":          map[string]bool{"example.com": false},
	}
}

func TestMITMHandler_HandleStatus(t *testing.T) {
	fake := &fakeMITMManager{status: map[string]any{
		"running":      true,
		"ca_installed": true,
		"mitm_dir":     "/data/mitm",
		"dns":          map[string]bool{"cloudcode-pa.googleapis.com": true},
	}}
	h := newMITMHandlerForTest(fake)

	req := httptest.NewRequest(http.MethodGet, "/api/mitm/status", nil)
	rec := httptest.NewRecorder()
	h.HandleStatus(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`"running":true`, `"certExists":true`, `"mitmDir":"/data/mitm"`, `"dnsStatus"`} {
		if !strings.Contains(body, want) {
			t.Errorf("response body missing %q: %s", want, body)
		}
	}
}

// TestMITMHandler_HandleEnable_Success pins the happy path: Manager.Enable
// returning nil answers 200 with success:true and does not touch Disable.
func TestMITMHandler_HandleEnable_Success(t *testing.T) {
	fake := &fakeMITMManager{}
	h := newMITMHandlerForTest(fake)

	req := httptest.NewRequest(http.MethodPost, "/api/mitm/enable", nil)
	rec := httptest.NewRecorder()
	h.HandleEnable(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if fake.enableN != 1 {
		t.Errorf("Enable called %d times, want 1", fake.enableN)
	}
	if !strings.Contains(rec.Body.String(), `"success":true`) {
		t.Errorf("expected success:true, got %s", rec.Body.String())
	}
}

// TestMITMHandler_HandleEnable_PermissionFailure is the realistic case in any
// sandbox without root/CAP_NET_BIND_SERVICE: Manager.Enable fails to bind
// :443 or write /etc/hosts, and the handler must surface that error as a
// graceful HTTP response (never a panic), carrying Manager's own message
// (which already names the sudo invocation to retry with — see
// internal/mitm/manager.go and server.go).
func TestMITMHandler_HandleEnable_PermissionFailure(t *testing.T) {
	fake := &fakeMITMManager{enableErr: errors.New("listen 127.0.0.1:443: bind: permission denied (try: sudo or CAP_NET_BIND_SERVICE)")}
	h := newMITMHandlerForTest(fake)

	req := httptest.NewRequest(http.MethodPost, "/api/mitm/enable", nil)
	rec := httptest.NewRecorder()
	h.HandleEnable(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "sudo") {
		t.Errorf("expected the operator-facing sudo hint to survive into the response, got %s", rec.Body.String())
	}
}

func TestMITMHandler_HandleDisable(t *testing.T) {
	fake := &fakeMITMManager{}
	h := newMITMHandlerForTest(fake)

	req := httptest.NewRequest(http.MethodPost, "/api/mitm/disable", nil)
	rec := httptest.NewRecorder()
	h.HandleDisable(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if fake.disableN != 1 {
		t.Errorf("Disable called %d times, want 1", fake.disableN)
	}
}

func TestMITMHandler_HandleDisable_Error(t *testing.T) {
	fake := &fakeMITMManager{disableErr: errors.New("remove DNS entries: exit status 1")}
	h := newMITMHandlerForTest(fake)

	req := httptest.NewRequest(http.MethodPost, "/api/mitm/disable", nil)
	rec := httptest.NewRecorder()
	h.HandleDisable(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
}

// TestMITMHandler_RequireAdminAuth_SessionReachesFakeManager is the "valid
// session passes" half of the security contract pinned by
// TestSetupServerRouter_MITMEnableDisableRequireAdminAuth in
// internal/handlers (router_test.go), which only asserts the rejections —
// deliberately, because that router wires the process-wide
// media.NewMITMHandler() singleton over the REAL mitm.Manager (binds :443,
// writes /etc/hosts, touches the system CA trust store). This test mounts
// the exact same middleware.RequireAdminAuth() in front of a
// fake-backed handler instead, so a passing credential is proven to reach
// the handler without ever constructing a real Manager, writing to the
// filesystem outside the test process, or binding a socket.
func TestMITMHandler_RequireAdminAuth_SessionReachesFakeManager(t *testing.T) {
	t.Setenv("JWT_SECRET", "mitm-handler-test-secret")

	fake := &fakeMITMManager{}
	h := newMITMHandlerForTest(fake)

	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAdminAuth())
		r.Post("/api/mitm/enable", h.HandleEnable)
		r.Post("/api/mitm/disable", h.HandleDisable)
	})

	token, err := auth.Sign("mitm-handler-test-secret", time.Now())
	if err != nil {
		t.Fatalf("sign session token: %v", err)
	}

	for _, path := range []string{"/api/mitm/enable", "/api/mitm/disable"} {
		t.Run(path, func(t *testing.T) {
			// Anonymous still rejected through the real middleware.
			anonRec := httptest.NewRecorder()
			r.ServeHTTP(anonRec, httptest.NewRequest(http.MethodPost, path, nil))
			if anonRec.Code != http.StatusUnauthorized {
				t.Fatalf("anonymous POST %s status = %d, want 401", path, anonRec.Code)
			}

			// A valid session reaches the fake-backed handler and gets 200,
			// proving auth is not what blocks the production route — the only
			// thing standing between a session and the handler is this gate.
			sess := httptest.NewRequest(http.MethodPost, path, nil)
			sess.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
			sessRec := httptest.NewRecorder()
			r.ServeHTTP(sessRec, sess)
			if sessRec.Code != http.StatusOK {
				t.Fatalf("session-authenticated POST %s status = %d, want 200: %s", path, sessRec.Code, sessRec.Body.String())
			}
		})
	}

	if fake.enableN != 1 {
		t.Errorf("fake Enable called %d times, want 1", fake.enableN)
	}
	if fake.disableN != 1 {
		t.Errorf("fake Disable called %d times, want 1", fake.disableN)
	}
}
