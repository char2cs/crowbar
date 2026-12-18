import type { ChangedFile } from '@/changes/tree/model/changed-file'
import type { MergeBox } from '@/changes/merge/card/merge-box'

export interface ChangesStatus {
  branch: string
  parent: string | null
  files: ChangedFile[]
  threads: Record<string, number>
  merge: MergeBox | null
  error: string | null
}
