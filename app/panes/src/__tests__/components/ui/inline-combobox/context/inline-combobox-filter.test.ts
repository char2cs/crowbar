import { describe, expect, it } from 'vitest'
import { defaultInlineComboboxFilter } from '@/components/ui/inline-combobox/context/inline-combobox-filter'

describe('defaultInlineComboboxFilter', () => {
  it.each([
    [{ value: 'h1', label: 'Heading 1' }, 'head', true],
    [{ value: 'h1', keywords: ['title'] }, 'titl', true],
    [{ value: 'h1', group: 'Basic blocks' }, 'basic', true],
    [{ value: 'h1', label: 'Heading 1' }, 'zzz', false],
    [{ value: 'h1' }, 'h1', true],
  ])('matches %j against %j: %s', (item, search, expected) => {
    expect(defaultInlineComboboxFilter(item, search)).toBe(expected)
  })
})
