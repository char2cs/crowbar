import { describe, expect, it } from 'vitest'
import type { ReviewFileSummary } from '@/review/file/review-file-summary'
import { reviewFilesSummaryToChangedFiles } from '@/review/file/summary/review-file-summary-to-git-diff'

function summaryFile(
  path: string,
  status: ReviewFileSummary['status'],
  extra: Partial<ReviewFileSummary> = {},
): ReviewFileSummary {
  return { path, status, additions: 0, deletions: 0, uncommitted: false, staged: false, ...extra }
}

describe('reviewFilesSummaryToChangedFiles', () => {
  const cases = [
    {
      name: 'returns a stable empty array for empty/nullish input',
      run: () => {
        const a = reviewFilesSummaryToChangedFiles([])
        const b = reviewFilesSummaryToChangedFiles(undefined)
        const c = reviewFilesSummaryToChangedFiles(null)
        expect(a).toEqual([])
        expect(a).toBe(b)
        expect(b).toBe(c)
      },
    },
    {
      name: 'maps added and untracked to is_new',
      run: () => {
        const [added, untracked] = reviewFilesSummaryToChangedFiles([
          summaryFile('a.ts', 'added', { additions: 5 }),
          summaryFile('b.ts', 'untracked', { uncommitted: true }),
        ])
        expect(added.is_new).toBe(true)
        expect(added.additions).toBe(5)
        expect(untracked.is_new).toBe(true)
      },
    },
    {
      name: 'maps deleted and modified with their counts',
      run: () => {
        const [deleted, modified] = reviewFilesSummaryToChangedFiles([
          summaryFile('gone.ts', 'deleted', { deletions: 9 }),
          summaryFile('keep.ts', 'modified', { additions: 3, deletions: 1, uncommitted: true }),
        ])
        expect(deleted.is_deleted).toBe(true)
        expect(deleted.deletions).toBe(9)
        expect(modified.is_new).toBe(false)
        expect(modified.is_deleted).toBe(false)
        expect(modified.is_renamed).toBe(false)
        expect(modified.additions).toBe(3)
      },
    },
    {
      name: 'maps renamed carrying the old path',
      run: () => {
        const [renamed] = reviewFilesSummaryToChangedFiles([
          summaryFile('new.ts', 'renamed', { old_path: 'old.ts' }),
        ])
        expect(renamed.is_renamed).toBe(true)
        expect(renamed.old_path).toBe('old.ts')
        expect(renamed.file_path).toBe('new.ts')
      },
    },
    {
      name: 'preserves the -1 binary counts (SidebarFileRowCounts hides counts <= 0)',
      run: () => {
        const [bin] = reviewFilesSummaryToChangedFiles([
          summaryFile('logo.png', 'modified', { additions: -1, deletions: -1 }),
        ])
        expect(bin.additions).toBe(-1)
        expect(bin.deletions).toBe(-1)
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})
