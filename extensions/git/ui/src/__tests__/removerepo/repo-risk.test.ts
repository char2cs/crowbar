import { describe, expect, it } from 'vitest'
import { isRepoRisk } from '@/removerepo/repo-risk'

const counts = { uncommittedFiles: 1, unmergedCommits: 2 }
const valid = { ...counts, branches: [{ branch: 'feat/a', risk: counts }], threads: 2 }

describe('isRepoRisk', () => {
  it.each([
    ['a full risk', valid, true],
    ['no branch at risk', { ...valid, branches: [] }, true],
    ['null', null, false],
    ['a number', 3, false],
    ['a missing commit count', { ...valid, unmergedCommits: undefined }, false],
    ['missing branches', counts, false],
    ['a missing thread count', { ...valid, threads: undefined }, false],
    ['an empty branch entry', { ...valid, branches: [null] }, false],
  ])('judges %s', (_name, value, expected) => {
    expect(isRepoRisk(value)).toBe(expected)
  })
})
