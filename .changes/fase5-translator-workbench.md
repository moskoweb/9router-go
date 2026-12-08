### feat(dashboard): port the Translator Workbench editor (load/save/translate/send)

Ports the editor half of upstream's Translator Debug tool
(`src/app/api/translator/{load,save,translate,send}/route.js` and the
`dashboard/translator` page). The console-log streaming half of the same
dashboard area was already ported; this adds the manual step-by-step
load/edit/save/translate/send workflow for the eight intermediate files a
request/response translation produces.

#### New endpoints (`internal/handlers/media/translator_workbench.go`)

- `GET /api/translator/load?file=<name>` — reads one of the eight allowed
  files; 404 before a file has ever been saved, 400 for a name outside the
  allowlist.
- `POST /api/translator/save` — `{file, content}`; writes atomically via
  `internal/atomicfile.WriteFile` (temp file in the same directory, then
  rename), so a crash mid-write never leaves a half-written file.
- `POST /api/translator/translate` — `{step, body}` (steps 1-3: detect
  provider/format, source→OpenAI intermediate, OpenAI intermediate→target).
  Calls the project's real `internal/translator` functions
  (`TranslateClaudeToOpenAI`, `GeminiClientToChatRequest`,
  `executor.EnsureClaudeMessagesFor`) and the real `ChatHandler.ResolveModel` —
  no parallel translation logic.
- `POST /api/translator/send` — `{provider, model, body, confirm}`; dispatches
  through the real `internal/proxy/executor` registry to the connection's
  configured upstream. Requires `confirm:true` in the body **in addition to**
  the dashboard-session gate: this is the one endpoint with a real side
  effect (it spends a real connected account's quota), so it is not enough to
  be authenticated — the caller must also say explicitly that they mean it.

#### Storage: `DATA_DIR/translator`, not `process.cwd()/logs/translator`

Upstream wrote the eight files under the Next.js process's working directory.
This project already centralizes all on-disk operator state under
`DATA_DIR` (`internal/config.ResolveDataDir`, the same pattern as
`DATA_DIR/uploads` for the dashboard logo), so the files live under
`DATA_DIR/translator` instead.

#### Security: closed allowlist, defense in depth

The eight file names
(`1_req_client.json`, `2_req_source.json`, `3_req_openai.json`,
`4_req_target.json`, `5_res_provider.txt`, `6_res_openai.txt`,
`7_res_client.txt`, `7_res_client.json`) are checked by exact map lookup
*before* any path is built (`translatorWorkbenchPath`) — a traversal
(`../etc/passwd`, `/etc/passwd`) or an unrecognized name is rejected at that
single choke point, never reaching `filepath.Join`. Every load/save/translate
call goes through this one function so there is exactly one place to audit.

Routes are gated with `RequireConsoleLogAuth` (full dashboard session or the
local CLI token; `requireLogin=false` admits an unauthenticated local
install, same as the console-log viewer) rather than `RequireDashboardAuth`,
which also admits an engine API key — a client key must never unlock a debug
tool that reads/writes files and can dispatch a real provider request.

#### Dashboard UI: not implemented, documented pending

No Svelte component was added (`web/src/components/TranslatorWorkbenchView.svelte`
does not exist yet). The backend is complete and tested; the UI is explicit
scope left for a follow-up, matching the task's priority (a complete, correct
backend over a half-built UI). An operator can drive the four endpoints today
with curl or any HTTP client while authenticated to the dashboard.

#### Tests (`internal/handlers/media/translator_workbench_test.go`, `internal/handlers/router_test.go`)

- Allowlist: valid names resolve under the workbench dir; traversal/absolute/
  unknown/empty names are rejected with 400 and never touch the filesystem.
- Load/save round-trip, including overwrite.
- Auth: all four routes 401 for both an anonymous caller and a valid engine
  API key, both as bare handlers behind `RequireConsoleLogAuth` and through
  the real `SetupServerRouter` wiring; `requireLogin=false` admits the open
  local dashboard.
- `translate` step 2 is asserted against the real `TranslateClaudeToOpenAI`
  output (not a hand-written expectation), proving the endpoint calls the
  real translator rather than a parallel implementation.
- `send` requires `confirm:true`; the confirmed path is exercised against an
  `httptest` fake upstream (never a real provider), proving it dispatches
  through the real executor registry.
