import type { GitDiff } from '@/review/file/git-diff'

export function getFileStatus(diff: GitDiff): string {
  if (diff.is_new) return 'added'
  if (diff.is_deleted) return 'deleted'
  if (diff.is_renamed) return 'renamed'
  return 'modified'
}
