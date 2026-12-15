import { describe, expect, it } from 'vitest'
import { isRepoRisk } from '@/removerepo/repo-risk'

const valid = { label: 'billing', uncommittedFiles: 1, unmergedCommits: 2 }

describe('isRepoRisk', () => {
  it.each([
    ['a full risk', valid, true],
    ['null', null, false],
    ['a number', 3, false],
    ['a missing label', { ...valid, label: undefined }, false],
    ['a string file count', { ...valid, uncommittedFiles: '1' }, false],
    ['a missing commit count', { ...valid, unmergedCommits: undefined }, false],
  ])('judges %s', (_name, value, expected) => {
    expect(isRepoRisk(value)).toBe(expected)
  })
})
