import { describe, expect, it } from 'vitest'
import { isRiskCounts } from '@/discard/risk/risk-counts'

const valid = { uncommittedFiles: 1, unmergedCommits: 2 }

describe('isRiskCounts', () => {
  it.each([
    ['both counts', valid, true],
    ['null', null, false],
    ['a number', 3, false],
    ['a string file count', { ...valid, uncommittedFiles: '1' }, false],
    ['a missing commit count', { ...valid, unmergedCommits: undefined }, false],
  ])('judges %s', (_name, value, expected) => {
    expect(isRiskCounts(value)).toBe(expected)
  })
})
