import type { GitDiff } from './git-types'

export interface ImageContainerProps {
  label: string
  labelColor: string
  base64?: string
  alt: string
  zoom: number
}

export interface ImageDiffViewerProps {
  diff: GitDiff
  fileName: string
}
