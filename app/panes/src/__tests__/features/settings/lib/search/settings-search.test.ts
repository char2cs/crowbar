import { describe, expect, it } from 'vitest'
import { searchSettingRecords } from '@/features/settings/lib/search/settings-search'
import type { SettingSearchRecord } from '@/features/settings/types/search/setting-search-record'

const record = (id: string, patch: Partial<SettingSearchRecord>): SettingSearchRecord => ({
  id,
  tab: 'appearance',
  section: 'Section',
  label: id,
  description: '',
  ...patch,
})

const records = [
  record('Font size', { description: 'Adjust text' }),
  record('Theme', { keywords: ['colour'] }),
  record('Wrap', { description: 'font wrapping' }),
]

describe('searchSettingRecords', () => {
  it.each([
    ['a label match', 'theme', ['Theme']],
    ['a keyword match', 'colour', ['Theme']],
    ['no match', 'zzzz', []],
  ])('finds %s', (_name, query, ids) => {
    expect(searchSettingRecords(records, query).map((r) => r.id)).toEqual(ids)
  })

  it('ranks a label match above a description match', () => {
    expect(searchSettingRecords(records, 'font').map((r) => r.id)).toEqual(['Font size', 'Wrap'])
  })
})
