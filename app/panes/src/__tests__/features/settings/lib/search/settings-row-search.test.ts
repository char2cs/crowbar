import { describe, expect, it } from 'vitest'
import { settingRowMatchesQuery } from '@/features/settings/lib/search/settings-row-search'

describe('settingRowMatchesQuery', () => {
  it.each([
    ['an empty query', '', 'Font', 'size', true],
    ['a whitespace query', '   ', 'Font', 'size', true],
    ['a label match ignoring case', 'FONT', 'Font Size', undefined, true],
    ['a description match', 'pixels', 'Font', 'size in pixels', true],
    ['a non-string description', 'pixels', 'Font', 12, false],
    ['no match', 'zzz', 'Font', 'size', false],
  ])('%s', (_name, query, label, description, expected) => {
    expect(settingRowMatchesQuery(query, label, description)).toBe(expected)
  })
})
