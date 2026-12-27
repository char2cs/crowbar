import type { ChangedFolder } from '@/changes/tree/folder/changed-folder'

export interface ChangedFolderRow {
  kind: 'folder'
  path: string
  depth: number
  folder: ChangedFolder
  expanded: boolean
}
