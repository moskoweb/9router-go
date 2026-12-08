### UI reform — mechanical `<button>` → `Button.svelte` migration (slice C)

Part of the AGENTS.md §6.I mandatory-primitive-usage push (parallel with
slices A/B working other directories). This slice covers
`web/src/components/connections/` (excluding `ProviderDetailView.svelte`,
owned by another in-flight decomposition effort), `web/src/components/combos/`
and `web/src/components/keys/`.

**Migrated: 55 of 136 raw `<button>` tags** (connections/ + combos/ + keys/,
excluding `ProviderDetailView.svelte`) now import and use
`web/src/lib/ui/Button.svelte` with the appropriate `variant`/`size`/`icon`/
`loading`/`disabled` props instead of hand-written Tailwind classes. Files
touched: `ModelBatchBar.svelte`, `ModelSearchBar.svelte` (partial),
`OAuthCallbackView.svelte`, `ProvidersOverviewGrid.svelte`,
`FreePiConnectModal.svelte`, `EditConnectionModal.svelte`,
`ModelImportPreview.svelte`, `ProviderHeaderOverridesModal.svelte`,
`ModelCapsEditorModal.svelte`, `ExportKeysModal.svelte`,
`CreateComboModal.svelte`, `ApiKeysTable.svelte`, `ApiKeyPolicyModal.svelte`.

**Not migrated: 81 raw `<button>` instances left as documented exceptions.**
Grouped by the shape that does not fit `Button.svelte`'s variant/size
contract (every case was evaluated individually; these are the recurring
patterns found, not a blanket skip):

1. **Icon-only compact controls inside a chip/row** (reveal/copy/remove/move
   up-down, `×` close on a tight inline chip). `Button`'s smallest size (`sm`)
   is `h-10 sm:h-7` with `px-3` — too tall/padded for a glyph nested inside an
   already-bordered chip (e.g. `ModelImportPreview.svelte` per-model chip
   actions, `ApiKeysTable.svelte` secret-cell reveal/copy buttons,
   `CreateComboModal.svelte` / `CapacityAdapterSection.svelte` model-list
   reorder arrows). Forcing these through `Button` needs `!important`
   overrides on nearly every size token, which defeats the component's own
   closed size scale (AGENTS.md §6.I.2). Left as-is.
2. **Toggle-pill / segmented-control selectors** — a row of mutually-exclusive
   options rendered as bordered pills whose active state is a dynamic
   border/bg/text color computed from local state, not one of `Button`'s six
   named variants (`ModelFilterChips.svelte` capability/status chips,
   `ShareProviderModal.svelte` scope/credential/model-mode/output-format
   selectors, `AddProviderFromLinkModal.svelte` endpoint-choice and
   model-mode pills, `AddConnectionModal.svelte` Mistral usage-type radio
   cards, `AddCompatibleNodeModal.svelte` provider-type radio cards,
   `ApiKeysTable.svelte` three-phase metric-ribbon filter pills,
   `SmartPolicyModal.svelte` threshold presets). These are a distinct,
   recurring primitive this repo does not have yet (a segmented-control /
   toggle-group component) — out of scope to invent here.
3. **Icon components from `lucide-svelte`, not a Material Symbols glyph
   name.** `Button.icon`/`iconRight` only accept a Material Symbols glyph
   string; several files (`FreebuffSessionBanner.svelte`,
   `ConnectionPickerModal.svelte`, `ComboPickerModal.svelte`,
   `ModelPickerModal.svelte`, `CreateComboModal.svelte`,
   `CapacityAdapterSection.svelte`, `ComboCard.svelte`, `ModelPill.svelte`,
   `ApiKeysTable.svelte`, `ApiKeyPolicyModal.svelte`) render `lucide-svelte`
   components (`X`, `ArrowUp`, `Eye`, etc.) inside the button body. `Button`
   still works as a wrapper via its `children` snippet for the ones with a
   text label, but a bare icon-only lucide button has no clean `Button` shape
   (see point 1) and was left alone.
4. **macOS-style traffic-light dots** (`AddConnectionModal.svelte`,
   `ModelPickerModal.svelte`) — a 16px colored circle with a hidden `✕`
   glyph, a decorative pattern specific to this modal chrome, not a generic
   action button.
5. **Disclosure/expand headers with peculiar multi-line layout**
   (`ProviderNodeLimitsField.svelte` capacity-limits section header,
   `AddProviderFromLinkModal.svelte` provider-card expand toggle,
   `ApiKeysTable.svelte` mobile card header) — the whole row is the click
   target with a title+subtitle+chevron layout that does not map to
   `Button`'s label+icon shape.
6. **Dynamic-tone banner buttons** (`FreebuffSessionBanner.svelte`) — color is
   computed per banner state (banned/blocked/active) via a `tone.button`
   string that must match the surrounding card's border/bg, not a fixed
   `Button` variant.
7. **High-density selection pills** (`ModelPill.svelte`, used ~1000s of times
   in picker modals) — deliberately flattened props for render performance
   (see in-repo comment); not migrated to avoid adding render overhead to a
   hot path.
8. **Inline-sentence link** (`ImportProviderModal.svelte` "browse" inside a
   paragraph) — contextual text link, not a standalone action button.

**Directories covered:** `web/src/components/connections/` (minus
`ProviderDetailView.svelte`), `web/src/components/combos/`,
`web/src/components/keys/`.

**No new `Button.svelte` variant/size was needed.** Every genuine action
button fit an existing variant (`primary`/`secondary`/`outline`/`ghost`/
`danger`) and size (`sm`/`md`/`lg`). The gaps found were a missing
*different* primitive (a segmented-control/toggle-pill component), not a
missing `Button` variant — noted here for whoever picks up that follow-up,
not implemented in this slice.

**Validation:** `go build ./...` clean (after the documented `web/dist` stub
per AGENTS.md §8). Manual review of every touched file for balanced
`<Button>`/`</Button>` tags, no duplicate `Button` imports, and Svelte 5 rune
syntax throughout (no legacy `on:click` / `export let` introduced). Full
`svelte-check` / `oxlint` / e2e battery deferred to the consolidated
end-of-wave review per explicit user instruction — not run here.
