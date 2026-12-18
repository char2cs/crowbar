import type { MergeBox } from './merge-box'
import type { MergeNote } from '@/changes/merge/note/merge-note'
import type { MergeStrategy } from '@/changes/merge/strategy/merge-strategy'

export interface MergeCardState {
  box: MergeBox
  message: string
  skipped: ReadonlySet<string>
  paths: string[]
  notes: MergeNote[]
  setMessage(message: string): void
  togglePath(path: string): void
  commit(): void
  merge(): void
  chooseStrategy(strategy: MergeStrategy): void
}
