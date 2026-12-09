import type { ChangedFile } from './changed-file'
import type { MergeBox } from './merge-box'

export interface ChangesStatus {
  branch: string
  parent: string | null
  files: ChangedFile[]
  threads: Record<string, number>
  merge: MergeBox | null
  error: string | null
}
