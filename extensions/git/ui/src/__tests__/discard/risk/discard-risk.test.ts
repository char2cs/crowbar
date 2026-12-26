import { describe, expect, it } from 'vitest'
import { isDiscardRisk } from '@/discard/risk/discard-risk'

const valid = {
  label: 'Fix',
  branch: 'feat/x',
  defaultBranch: false,
  uncommittedFiles: 1,
  unmergedCommits: 2,
}

describe('isDiscardRisk', () => {
  it.each([
    ['a full risk', valid, true],
    ['null', null, false],
    ['a string', 'risk', false],
    ['a missing label', { ...valid, label: undefined }, false],
    ['a numeric branch', { ...valid, branch: 1 }, false],
    ['a string default flag', { ...valid, defaultBranch: 'no' }, false],
    ['a string file count', { ...valid, uncommittedFiles: '1' }, false],
    ['a missing commit count', { ...valid, unmergedCommits: undefined }, false],
  ])('judges %s', (_name, value, expected) => {
    expect(isDiscardRisk(value)).toBe(expected)
  })
})
