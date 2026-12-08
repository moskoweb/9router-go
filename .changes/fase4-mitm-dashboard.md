### Expose MITM proxy lifecycle on the dashboard (CLI Tools page)

- Added `GET /api/mitm/status`, `POST /api/mitm/enable`, and `POST
  /api/mitm/disable` (`internal/handlers/media/mitm.go`), wrapping the
  existing `internal/mitm.Manager` (previously reachable only via the
  `9router mitm enable|disable|status` CLI subcommands,
  `cmd/9router-go/commands.go`). No new privilege-escalation mechanism was
  added: the handler calls the same `Enable`/`Disable`/`Status` the CLI
  already called.
- **Security scope, strictly enforced**: `/api/mitm/enable` and
  `/api/mitm/disable` sit in the same `RequireAdminAuth` group as
  `/api/version/shutdown` and `/api/version/update` in
  `internal/handlers/router.go` — a valid dashboard session cookie or the
  local CLI token, never a plain client API key, never anonymous. Binding
  `:443` and writing `/etc/hosts` is at least as sensitive as the database
  backup export, so it gets the stricter of the two existing admin gates
  rather than the general dashboard-read gate. `/api/mitm/status` is a
  read-only probe (no mutation) and sits on the standard
  `RequireDashboardAuth` group instead, next to `/api/cli-tools/all-statuses`.
- Dashboard: `web/src/components/CliToolsView.svelte` now fetches real MITM
  status (running, cert installed, DNS redirect state) for the Antigravity
  MITM and Kiro MITM cards, replacing the previously static/informational
  cards. An Enable/Disable button is exposed with an explicit `confirm()`
  before either action, since both touch `/etc/hosts` and bind a system port.
- **Deliberate simplification (ponytail)**: this does not port upstream's
  cached/encrypted sudo-password flow
  (`getCachedPassword`/`setCachedPassword`/`loadEncryptedPassword` in
  `/root/projects/9router/src/app/api/cli-tools/antigravity-mitm/route.js`).
  When `Enable()` fails for lack of privilege, the operator sees Manager's own
  error text (which already names the `sudo <binary>` retry path — see
  `internal/mitm/manager.go` and `server.go`) instead of being prompted for a
  password inline from the dashboard. Add the secret-store flow once a safe
  pattern for persisting a step-up secret exists in this repo.
- Tests: `internal/handlers/media/mitm_test.go` and the MITM cases in
  `internal/handlers/router_test.go` use a `mitmManager` interface with a
  fake implementation — they never construct a real `mitm.Manager` and never
  call `mitm.Manager.Enable`/`Disable` for real, since that would bind `:443`,
  write to the host's `/etc/hosts`, and touch the system CA trust store.
  `TestSetupServerRouter_MITMEnableDisableRequireAdminAuth` only exercises the
  401 rejections (anonymous, client API key, bogus CLI token) against the
  production router; `TestMITMHandler_RequireAdminAuth_SessionReachesFakeManager`
  in the `media` package proves a valid session reaches the handler, mounting
  the real `RequireAdminAuth` middleware over the fake-backed handler instead.
