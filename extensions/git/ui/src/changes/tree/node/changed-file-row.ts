import type { ChangedEntry } from '@/changes/tree/folder/changed-entry'

export interface ChangedFileRow {
  kind: 'file'
  path: string
  depth: number
  entry: ChangedEntry
}
