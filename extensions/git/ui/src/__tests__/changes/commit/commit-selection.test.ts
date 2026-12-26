import { describe, expect, it } from 'vitest'
import { pathsToCommit } from '@/changes/commit/commit-selection'

describe('pathsToCommit', () => {
  it.each([
    [['a.ts', 'b.ts'], [], ['a.ts', 'b.ts']],
    [['a.ts', 'b.ts'], ['a.ts'], ['b.ts']],
    [['a.ts', 'b.ts'], ['gone.ts', 'a.ts'], ['b.ts']],
    [['a.ts'], ['a.ts'], []],
  ])('%j with %j skipped commits %j', (uncommitted, skipped, expected) => {
    expect(pathsToCommit(uncommitted, new Set(skipped))).toEqual(expected)
  })
})
