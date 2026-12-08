package media

import (
	"net/http"
	"sync"

	"9router/proxy/internal/config"
	"9router/proxy/internal/handlerutil"
	"9router/proxy/internal/mitm"
)

// mitmManager is the subset of *mitm.Manager this handler calls. Defined as an
// interface (not the concrete type) so tests can substitute a fake that never
// touches /etc/hosts, never binds :443, and never shells out to sudo — which
// is exactly what Enable/Disable do on the real Manager.
type mitmManager interface {
	Enable() error
	Disable() error
	Status() map[string]any
}

// MITMHandler exposes internal/mitm.Manager's lifecycle over HTTP for the
// dashboard's CLI Tools page (Antigravity MITM / Kiro MITM cards). Manager
// already does everything sensitive — hosts file writes, root CA install,
// binding port 443 — so this handler's only job is to translate its calls and
// errors into HTTP, behind the route-level auth gate (see router.go: these
// three routes sit in the same RequireAdminAuth group as /api/version/shutdown
// and /api/version/update, i.e. a valid dashboard session or the local CLI
// token — never a plain client API key).
//
// ponytail: this does not implement the cached/encrypted sudo-password flow
// the upstream Next route carries (getCachedPassword/setCachedPassword/
// loadEncryptedPassword). When Enable fails for lack of privilege, the
// operator sees the error Manager already returns — which names `sudo
// <binary>` — instead of being prompted for a password inline from the
// dashboard. Add the secret-store flow once a safe pattern for persisting a
// step-up secret exists in this repo.
type MITMHandler struct {
	// mu guards mgr: Enable/Disable/Status can race from concurrent dashboard
	// clicks (double-click, two browser tabs), and mitm.Manager keeps no lock
	// of its own around its internal server reference.
	mu  sync.Mutex
	mgr mitmManager
}

var (
	mitmHandlerOnce sync.Once
	mitmHandlerInst *MITMHandler
)

// NewMITMHandler returns the process-wide MITM handler. A singleton is
// required rather than a per-request handler: mitm.Manager holds the live TLS
// listener across the Enable/Disable calls, so building a fresh Manager per
// request would forget the running server and Disable could never stop it.
func NewMITMHandler() *MITMHandler {
	mitmHandlerOnce.Do(func() {
		mitmHandlerInst = &MITMHandler{mgr: mitm.NewManager(config.ResolveDataDir())}
	})
	return mitmHandlerInst
}

// newMITMHandlerForTest builds a handler around a caller-supplied manager,
// never the process singleton, so tests can assert behavior without the real
// Enable/Disable ever running.
func newMITMHandlerForTest(mgr mitmManager) *MITMHandler {
	return &MITMHandler{mgr: mgr}
}

// HandleStatus handles GET /api/mitm/status. Reports the shape the dashboard
// card reads: running state, whether the root CA is installed, the data
// directory, and per-domain DNS redirect status.
func (h *MITMHandler) HandleStatus(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	raw := h.mgr.Status()
	h.mu.Unlock()

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"running":    raw["running"],
		"certExists": raw["ca_installed"],
		"mitmDir":    raw["mitm_dir"],
		"dnsStatus":  raw["dns"],
	})
}

// HandleEnable handles POST /api/mitm/enable: installs /etc/hosts redirects,
// ensures the root CA, and starts the TLS proxy on :443. A failure (most
// commonly missing root/CAP_NET_BIND_SERVICE) is reported with Manager's own
// error text, which already names the sudo invocation to retry with.
func (h *MITMHandler) HandleEnable(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	err := h.mgr.Enable()
	h.mu.Unlock()
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
}

// HandleDisable handles POST /api/mitm/disable: stops the TLS proxy and
// removes the /etc/hosts redirects. The root CA is deliberately left
// installed (mitm.Manager.Disable does not remove it — removing it would
// break any TLS session already using it).
func (h *MITMHandler) HandleDisable(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	err := h.mgr.Disable()
	h.mu.Unlock()
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
}
