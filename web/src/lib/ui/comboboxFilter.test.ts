import { describe, expect, test } from 'bun:test'
import { filterOptionsByLabel, labelForValue, type FilterableOption } from './comboboxFilter'

const OPTIONS: FilterableOption[] = [
  { value: 'gpt-4o', label: 'GPT-4o' },
  { value: 'gpt-4o-mini', label: 'GPT-4o mini' },
  { value: 'claude-opus', label: 'Claude Opus' },
  { value: 'gemini-pro', label: 'Gemini Pro', disabled: true },
]

describe('filterOptionsByLabel', () => {
  test('returns every option for an empty query', () => {
    expect(filterOptionsByLabel(OPTIONS, '')).toEqual(OPTIONS)
  })

  test('returns every option for a whitespace-only query', () => {
    expect(filterOptionsByLabel(OPTIONS, '   ')).toEqual(OPTIONS)
  })

  test('matches a case-insensitive substring of the label', () => {
    const result = filterOptionsByLabel(OPTIONS, 'gpt-4o mini'.slice(0, 3))
    expect(result.map((o) => o.value)).toEqual(['gpt-4o', 'gpt-4o-mini'])
  })

  test('is case-insensitive', () => {
    const result = filterOptionsByLabel(OPTIONS, 'CLAUDE')
    expect(result.map((o) => o.value)).toEqual(['claude-opus'])
  })

  test('returns an empty array when nothing matches', () => {
    expect(filterOptionsByLabel(OPTIONS, 'does-not-exist')).toEqual([])
  })

  test('keeps a disabled option in the filtered results — disabling is a render concern, not a filter concern', () => {
    const result = filterOptionsByLabel(OPTIONS, 'gemini')
    expect(result).toHaveLength(1)
    expect(result[0]?.disabled).toBe(true)
  })

  test('does not mutate the source array', () => {
    const copy = [...OPTIONS]
    filterOptionsByLabel(OPTIONS, 'gpt')
    expect(OPTIONS).toEqual(copy)
  })
})

describe('labelForValue', () => {
  test('resolves the label for a known value', () => {
    expect(labelForValue(OPTIONS, 'claude-opus')).toBe('Claude Opus')
  })

  test('returns an empty string for an unknown value', () => {
    expect(labelForValue(OPTIONS, 'unknown-model')).toBe('')
  })

  test('returns an empty string for an empty value', () => {
    expect(labelForValue(OPTIONS, '')).toBe('')
  })
})
