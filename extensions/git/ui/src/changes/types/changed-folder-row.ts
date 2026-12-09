import type { FolderMark } from './folder-mark'

export interface ChangedFolderRow {
  kind: 'folder'
  path: string
  label: string
  depth: number
  expanded: boolean
  marks: FolderMark[]
  viewed: number
}
