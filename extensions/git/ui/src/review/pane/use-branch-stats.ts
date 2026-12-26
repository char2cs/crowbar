import { useMemo } from 'react'
import type { GitDiff } from '@/review/file/git-diff'

function totalOf(files: readonly GitDiff[], key: 'additions' | 'deletions'): number {
  return files.reduce((sum, file) => sum + Math.max(file[key] ?? 0, 0), 0)
}

export function useBranchStats(files: readonly GitDiff[]) {
  return useMemo(
    () => ({
      files: files.length,
      additions: totalOf(files, 'additions'),
      deletions: totalOf(files, 'deletions'),
    }),
    [files],
  )
}
