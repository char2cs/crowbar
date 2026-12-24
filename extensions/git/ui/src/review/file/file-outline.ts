import type { HunkShape } from './hunk-shape'

export interface FileOutline {
  path: string
  oldPath?: string
  hunks: HunkShape[]
  isPartial: boolean
  isBinary: boolean
  oldMode?: string
  newMode?: string
}
