import type { ChangedEntry } from './changed-entry'

export interface FolderNode {
  name: string
  path: string
  folders: Map<string, FolderNode>
  files: ChangedEntry[]
}
