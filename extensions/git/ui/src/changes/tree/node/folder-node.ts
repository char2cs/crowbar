import type { ChangedFile } from './changed-file'

export interface FolderNode {
  name: string
  path: string
  folders: Map<string, FolderNode>
  files: { label: string; file: ChangedFile }[]
}
