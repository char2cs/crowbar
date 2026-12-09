import type { ViewedChange } from '@/frame/viewed-change'
import type { GitDiff } from '../types/git-types'

export function fileSignature(file: GitDiff): string {
  const kind = file.is_new ? 'A' : file.is_deleted ? 'D' : file.is_renamed ? 'R' : 'M'
  return `${kind}|${file.old_path ?? ''}|${file.additions ?? 0}|${file.deletions ?? 0}`
}

export function isFileViewed(viewed: Readonly<Record<string, string>>, file: GitDiff): boolean {
  return viewed[file.file_path] === fileSignature(file)
}

export function viewedChangeOf(files: readonly GitDiff[], viewed: boolean): ViewedChange {
  return {
    files: files.map((file) => ({ path: file.file_path, signature: fileSignature(file) })),
    viewed,
  }
}

export function applyViewedChange(
  current: Readonly<Record<string, string>>,
  change: ViewedChange,
): Record<string, string> {
  const next = { ...current }
  for (const { path, signature } of change.files) {
    if (change.viewed) next[path] = signature
    else delete next[path]
  }
  return next
}
