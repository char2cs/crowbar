import { describe, expect, it } from 'vitest'
import { isBranchRisk } from '@/discard/risk/branch-risk'

const risk = { uncommittedFiles: 1, unmergedCommits: 2 }

describe('isBranchRisk', () => {
  it.each([
    ['a branch with its counts', { branch: 'feat/a', risk }, true],
    ['null', null, false],
    ['a nameless branch', { risk }, false],
    ['a branch without counts', { branch: 'feat/a' }, false],
  ])('judges %s', (_name, value, expected) => {
    expect(isBranchRisk(value)).toBe(expected)
  })
})
