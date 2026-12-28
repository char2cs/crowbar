import type { MergeBox } from '@/changes/merge/card/merge-box'

export interface ChangesStatus {
  branch: string
  parent: string | null
  threads: Record<string, number>
  merge: MergeBox | null
  error: string | null
}
