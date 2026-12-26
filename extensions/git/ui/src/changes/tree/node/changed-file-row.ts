import type { ChangedFile } from './changed-file'

export interface ChangedFileRow {
  kind: 'file'
  file: ChangedFile
  name: string
  depth: number
  threads: number
  viewed: boolean
}
