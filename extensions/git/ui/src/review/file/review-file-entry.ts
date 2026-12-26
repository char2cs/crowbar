import type { FileOutline } from './file-outline'
import type { GitDiff } from './git-diff'

export interface ReviewFileEntry {
  path: string
  kind: 'diff' | 'image' | 'binary'
  file: GitDiff
  outline?: FileOutline
}
