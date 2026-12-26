import type { MergeBox } from './merge-box'

export interface MergeCardInput {
  folderId: string
  box: MergeBox
  refresh(): void
}
