import type { GitDiff } from '@/review/file/git-diff'

export interface UseReviewFilesSummaryResult {
  files: GitDiff[]
  loaded: boolean
  failed: boolean
  reload(): void
}
