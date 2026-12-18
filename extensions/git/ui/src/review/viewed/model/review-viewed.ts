import type { GitDiff } from '@/review/file/git-diff'

export interface ReviewViewed {
  viewed: Readonly<Record<string, string>>
  loaded: boolean
  failed: boolean
  markViewed(files: readonly GitDiff[]): void
  unmarkViewed(files: readonly GitDiff[]): void
}
