import type { GitDiff } from './git-diff'

export interface UseReviewFilesSummaryResult {
  files: GitDiff[]
  loaded: boolean
  failed: boolean
}
