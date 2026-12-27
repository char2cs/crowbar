import type { ChangedEntry } from './changed-entry'

export interface ChangedFolder {
  path: string
  label: string
  folders: readonly ChangedFolder[]
  files: readonly ChangedEntry[]
  total: number
}
