/**
 * Pure filtering + label-resolution logic shared by `Combobox.svelte`.
 *
 * Pulled out of the component so it is testable with plain `bun:test` (no
 * Svelte runtime, no DOM) the same way `menuPosition.ts` is tested — the
 * project has no component-rendering test harness installed, and this is the
 * part of the component dense enough to be worth pinning on its own.
 */

export interface FilterableOption {
  value: string
  label: string
  disabled?: boolean
}

/**
 * Case-insensitive substring match against each option's label. bits-ui's
 * Combobox does not filter its own item list — it only tracks the typed
 * `inputValue` — so this is the one place that decides which options render.
 * An empty query (the field untouched, or cleared) returns every option,
 * same as opening a native `<select>` shows the full list.
 */
export function filterOptionsByLabel<T extends FilterableOption>(
  options: readonly T[],
  query: string,
): T[] {
  const q = query.trim().toLowerCase()
  if (!q) return [...options]
  return options.filter((o) => o.label.toLowerCase().includes(q))
}

/** The label to show for a value, falling back to the raw value if unmatched. */
export function labelForValue<T extends FilterableOption>(
  options: readonly T[],
  value: string,
): string {
  return options.find((o) => o.value === value)?.label ?? ''
}
