### UI reform — `web/src/components/media/*` (never touched in prior waves)

Migrated the last untouched directory in the dashboard UI-consistency reform
to the shared `lib/ui/` primitives, per `AGENTS.md` §6.C/§6.I.

**`MediaProviderDetail.svelte`**
- 15 manually-styled inputs → `Input.svelte` (Prompt/Input/State/Question/
  Query/Country/Language/URL/Max results/Max chars/Sticky limit/new- and
  edit-connection Display Name/API Key fields).
- 4 `Select`/`Combobox` instances given explicit `size="md"` (model combobox,
  connection combobox, search-type select, fetch-format select).
- 3 raw buttons migrated: the connection active/disabled/locked pill → `Button`
  (outline, tinted on active state), and the curl "Copy" trigger → `Button`
  (ghost, icon swaps to `check` on copy) — matching the existing pattern
  already used for the same control in `SttExampleCard`/`TtsExampleCard`.
- 1 checkbox (`isEditingActive`, a genuine on/off "Active" switch in the Edit
  Connection modal) → `Toggle`.
- 1 raw button (email-privacy mask toggle) kept as-is: it needs `aria-pressed`
  and `Button.svelte` does not forward unlisted attributes to its underlying
  `<button>`. Documented inline with the same reasoning already established
  for `ConsoleLogStream`'s wrap toggle, `ApiKeysTable`'s filter pills and
  `SecurityPanel`'s detector chips.

**`SttExampleCard.svelte`**
- 8 manually-styled inputs → `Input.svelte` (model-id fallback text field,
  language, prompt, temperature, speaker count).
- 3 `Select` instances given explicit `size="md"` (model, response format,
  timestamps granularity).
- 1 raw button (Tunnel toggle, no `aria-pressed`) → `Button`.
- 2 checkboxes (`tagAudioEvents`, `diarize` — genuine feature toggles, not
  multi-select) → `Toggle`.
- `type="file"` audio input left raw and documented with a `ponytail:` comment:
  `Input.svelte` has no file-input affordance (no `file:*` slot styling, no
  `FileList` typing), matching every other `type="file"` input already in the
  tree (`ProfileSettingsView`, `JailbreakView`, `ImportProviderModal`).

**`TtsExampleCard.svelte`**
- 4 manually-styled inputs → `Input.svelte` (self-hosted model id, voice ID,
  text-to-speak, language-search modal field).
- 2 `Select`/`Combobox` instances given explicit `size="md"` (model combobox,
  output-format select).
- 1 raw button (Tunnel toggle) → `Button`; 1 raw button (language-browse
  trigger, no toggle semantics) → `Button`.
- Voice chips (toggle pills needing `aria-pressed`) kept as raw `<button>`,
  documented with the same `Button.svelte`-does-not-forward-attrs reasoning.

**`NoAuthProxyCard.svelte`**
- 2 `Select`/`Combobox` instances given explicit `size="md"` (proxy pool
  combobox, rotation-strategy select).

**`MediaKindView.svelte`, `MediaWebView.svelte`, `MediaModelCard.svelte`,
`MediaConnectionCard.svelte`** (found during the sweep, not pre-enumerated)
- 2 icon+text action buttons in `MediaKindView` → `Button`.
- 2 icon-only buttons in `MediaWebView` → `IconButton`/`Button`.
- 2 icon-only buttons in `MediaModelCard` → `IconButton`.
- 1 icon+text button in `MediaConnectionCard` → `Button` (using its native
  `loading` prop instead of a hand-written `animate-spin` class).
- 3 `<Card class="p-N ...">` instances switched to the `padding` prop
  (`MediaModelCard` `p-3.5`→`padding="xs"`, `MediaConnectionCard` `p-4`→
  `padding="sm"`), per §6.I.2 (no arbitrary px values where a prop exists).

### Verification
- `go build ./...` — clean.
- `svelte-check --tsconfig tsconfig.app.json` — 0 errors (baseline unchanged).
- `oxlint --deny-warnings` — 0/0.
- `bun test src scripts` — 1167 pass / 0 fail (unchanged from before this
  change).
- `web/e2e/mediaAddConnection.test.ts`, `mediaProviderDeeplink.test.ts`,
  `modalEscapeStack.test.ts` (the only e2e specs touching `media-providers/*`
  or STT/TTS) run against a freshly built `9router-go` binary + bundle: 4/4
  pass.
