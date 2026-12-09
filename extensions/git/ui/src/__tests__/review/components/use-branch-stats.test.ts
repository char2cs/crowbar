import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useBranchStats } from '@/review/components/use-branch-stats'
import type { GitDiff } from '@/review/types/git-diff'

function diff(additions?: number, deletions?: number): GitDiff {
  return { additions, deletions } as GitDiff
}

describe('useBranchStats', () => {
  it.each([
    { files: [], expected: { files: 0, additions: 0, deletions: 0 } },
    { files: [diff(3, 1), diff(2, 5)], expected: { files: 2, additions: 5, deletions: 6 } },
    {
      files: [diff(undefined, -1), diff(4, undefined)],
      expected: { files: 2, additions: 4, deletions: 0 },
    },
  ])('totals $expected for the changed files', ({ files, expected }) => {
    const { result } = renderHook(() => useBranchStats(files))

    expect(result.current).toEqual(expected)
  })
})
