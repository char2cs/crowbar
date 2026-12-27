import type { FilePart } from './shape/file-part'
import type { HunkShape } from './shape/hunk-shape'

export interface ListedFile {
  path: string
  oldPath?: string
  status: 'added' | 'modified' | 'deleted' | 'renamed' | 'untracked'
  additions: number
  deletions: number
  hunks: HunkShape[]
  parts?: FilePart[]
  isPartial: boolean
  isBinary: boolean
  oldMode?: string
  newMode?: string
}
