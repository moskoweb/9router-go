### feat(dashboard): Translator Workbench UI (`TranslatorWorkbenchView.svelte`)

Adds the Svelte 5 UI for the Translator Workbench debug tool whose backend
(`internal/handlers/media/translator_workbench.go`, four endpoints) shipped
in `.changes/fase5-translator-workbench.md` without a dashboard screen. This
fragment closes that gap: load/save/translate/send are now reachable from the
sidebar instead of curl.

#### New files

- `web/src/components/TranslatorWorkbenchView.svelte` — the screen itself.
  Eight tabs, one per allowed file (`1_req_client.json` …
  `7_res_client.json`), each with a `<textarea>` editor, a per-file Reload and
  Save button, and a status dot (loading / error / has-content).
  - **Load All** fetches all eight files in parallel
    (`Promise.all`/`GET /api/translator/load?file=<name>`). A 404 is treated
    as the normal "never saved" state (blank editor, no error toast) — only a
    non-404 failure surfaces as an error.
  - **Translate** drives the backend's three-step pipeline
    (`POST /api/translator/translate`, `{step, body}`): step 1 detects
    provider/model/format from `1_req_client.json` and is shown as badges;
    step 2 converts it to the OpenAI intermediate shape and writes the result
    straight into the `3_req_openai.json` panel; step 3 converts that
    intermediate to the target provider's wire shape (needs step 1's
    provider/model) and writes `4_req_target.json`. Each step switches the
    active tab to the file it just wrote, so the operator sees the result
    without a manual reload.
  - **Send is the sensitive one.** Clicking it never dispatches anything by
    itself: it opens `ConfirmModal` with an explicit "this sends a REAL
    request to the configured <provider> connection and spends that
    connected account's real quota — this is not a simulation" message. Only
    `onConfirm` calls `POST /api/translator/send` with `{provider, model,
    body, confirm: true}`. The Send button and the modal's own confirm
    button both disable the instant a request is in flight (`sending` state
    guard, checked again at the top of `confirmSend`), so a double-click
    cannot fire the request twice. The provider's raw reply is saved into the
    `5_res_provider.txt` panel.
  - A fixed warning banner at the top states in plain language that this is a
    developer/debug tool, that editing these files never touches real
    client/gateway traffic, and that Send is the one action with a real
    side effect.
- `web/src/api/endpoints/translator.ts` — thin client for the four
  endpoints: `loadTranslatorFile`, `saveTranslatorFile`, `translateDetect`
  (`step:1`), `translateToOpenAI` (`step:2`), `translateToTarget` (`step:3`),
  and `sendTranslatorWorkbench`. Field names (`file`, `content`, `step`,
  `body`, `provider`, `model`, `confirm`) were read back out of
  `internal/handlers/media/translator_workbench.go` to match the Go structs
  exactly (`translatorSaveRequest`, `translatorTranslateRequest`,
  `translatorSendRequest`). `sendTranslatorWorkbench` returns the raw
  `Response` rather than going through the shared `request<T>()` JSON helper,
  because `/send`'s success body is whatever the real executor wrote (SSE or
  JSON passthrough from the provider), not a fixed JSON envelope.

#### Wiring

- `web/src/lib/router.ts` — new `ActiveTab = 'translator-workbench'`,
  route `/dashboard/translator-workbench`, and a `pathToTab` substring
  fallback.
- `web/src/lib/nav.ts` — new sidebar entry in the `system` group,
  immediately after `console-log` (same debug-tooling cluster, `sync_alt`
  icon). Added to the `simple` preset's hidden list alongside `console-log`
  for the same reason: it is advanced/debug surface, not a feature a
  simplified sidebar should show by default. It is visible under `default`
  and `advanced`.
- `web/src/App.svelte` — imports the component, adds the page
  title/description entry, and routes `activeTab === 'translator-workbench'`
  to it, in the same place `console-log`/`terminal` route to `TerminalView`.
- `web/src/api/client.ts` — registers `translatorEndpoints` in the `api`
  export alongside the other endpoint modules.

#### Auth / visibility

No new auth path was added: the four endpoints are already gated server-side
by `RequireConsoleLogAuth` (full dashboard session or local CLI token; a
client engine API key is rejected — see `translator_workbench.go`'s own
comment on why `RequireDashboardAuth` would have been wrong here). The UI
adds no additional check and relies entirely on the existing gate; an
unauthenticated request from this screen gets the same 401 the backend
already returns to curl.

#### What was deliberately NOT done

- **No Monaco (or any other code-editor) wrapper was added.** Searched
  `web/src/lib/` and `web/src/components/` for `monaco`, `codemirror`, and
  any `<textarea>`-wrapping editor component before writing this screen (see
  session discovery below) — none exists anywhere in this dashboard today.
  No existing component to reuse per the task's own instruction ("REUSE-O"
  only applies if one exists), and `bun` was unavailable in this environment
  to add and vendor `monaco-editor` (or the lighter `@monaco-editor/loader`
  / CodeMirror) per §4.F/§6.F's dependency and weight-budget rules — adding
  an editor dependency without being able to `bun install` it, measure its
  bundle-size impact (§6.F), or vendor/instance its assets (§6.G, same class
  of work as the Material Symbols font) would be reckless. Plain `<textarea>`
  editors were used instead: monospaced (`font-mono text-xs`), `spellcheck`
  off, no wrap — the same honest, low-ceiling pattern
  `CustomJsonFields.svelte` already uses for its own JSON template textarea.
  `ponytail:` this is the ceiling — a JSON/text editor with syntax
  highlighting and bracket matching would be a real usability upgrade here;
  add it once `bun` is available to vendor Monaco (or CodeMirror, materially
  lighter) and the bundle-size cost can be measured per §6.F.
- **No svelte-check / build verification was run.** `bun` was unavailable in
  this sandbox. Verification here was manual: every Svelte 5 rune
  (`$state`, `$derived`, `$props` is unused — this component takes no
  props), every `onclick=`/no legacy `on:click`, no `<slot>`, matched
  tag/brace/paren counts (script open/close, `<div>`/`</div>` = 8/8,
  `<Card>`/`</Card>` = 2/2), and cross-checking every import path and export
  name against the files that define them (`ApiError`/`request` from
  `../api/client` → `../runtime`; `ConfirmModal`/`Button`/`Card`/`Badge`
  props against their own `$props()` signatures; `lucide-svelte` icon names
  against the exact names already imported elsewhere in this codebase).
  `go build ./...` and `go vet ./...` both pass (after the usual
  `web/dist/index.html` stub needed because `web/embed.go` is a
  `//go:embed all:dist` directive on a fresh checkout — see
  `AGENTS.md` §8). **This is a real gap**: `make vet-svelte` (the
  unresolved-identifier ratchet) and a live render were not run, so a typo in
  a prop name or an import that only fails at runtime would not have been
  caught here the way `QuotaTrackerView.svelte:300`'s regression was missed
  by every other gate (`AGENTS.md` §6.E). Run `make vet-svelte` and open the
  page in a browser before merging.
