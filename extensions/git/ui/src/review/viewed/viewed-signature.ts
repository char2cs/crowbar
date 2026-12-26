import type { ViewedChange } from '@/frame/viewed-change'
import type { GitDiff } from '@/review/file/git-diff'

export function fileSignature(file: GitDiff): string {
  const kind = file.is_new ? 'A' : file.is_deleted ? 'D' : file.is_renamed ? 'R' : 'M'
  return `${kind}|${file.old_path ?? ''}|${file.additions ?? 0}|${file.deletions ?? 0}`
}

export function isFileViewed(viewed: Readonly<Record<string, string>>, file: GitDiff): boolean {
  return viewed[file.file_path] === fileSignature(file)
}

function signedFiles(files: readonly GitDiff[]): ViewedChange['files'] {
  return files.map((file) => ({ path: file.file_path, signature: fileSignature(file) }))
}

export function markChange(files: readonly GitDiff[]): ViewedChange {
  return { files: signedFiles(files), viewed: true }
}

export function clearChange(files: readonly GitDiff[]): ViewedChange {
  return { files: signedFiles(files), viewed: false }
}

export function applyViewedChange(
  current: Readonly<Record<string, string>>,
  change: ViewedChange,
): Record<string, string> {
  const touched = new Set(change.files.map((file) => file.path))
  const kept = Object.entries(current).filter(([path]) => !touched.has(path))
  const marked = change.viewed ? change.files.map((file) => [file.path, file.signature]) : []
  return Object.fromEntries([...kept, ...marked])
}
