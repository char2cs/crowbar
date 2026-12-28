import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { useBranchStats } from '@/review/pane/use-branch-stats'

const FILES = [
  listed('a.ts', { additions: 3, deletions: 1 }),
  listed('logo.png', { additions: -1, deletions: -1 }),
  listed('b.ts', { additions: 2, deletions: 5 }),
]

describe('useBranchStats', () => {
  it.each([
    { name: 'nothing before the first files', loaded: false, complete: false, stats: undefined },
    { name: 'only the files so far', loaded: true, complete: false, stats: { files: '3+' } },
    {
      name: 'the files and lines of a finished list',
      loaded: true,
      complete: true,
      stats: { files: '3', lines: { additions: 5, deletions: 6 } },
    },
  ])('counts $name', ({ loaded, complete, stats }) => {
    const listing = { files: FILES, loaded, complete, failed: false }
    const { result } = renderHook(() => useBranchStats(listing))
    expect(result.current).toEqual(stats)
  })
})
