import type { GitDiff } from './git-diff'

export interface ImageDiffViewerProps {
  diff: GitDiff
  fileName: string
}
