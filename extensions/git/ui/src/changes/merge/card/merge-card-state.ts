import type { MergeBox } from './merge-box'
import type { CommitDraft } from '@/changes/commit/commit-draft'
import type { MergeNote } from '@/changes/merge/note/merge-note'
import type { MergeStrategy } from '@/changes/merge/strategy/merge-strategy'
import type { FollowedListing } from '@/listing/feed/followed-listing'

export interface MergeCardState extends Omit<CommitDraft, 'clear'> {
  box: MergeBox
  uncommitted: FollowedListing
  ticked: number | null
  notes: MergeNote[]
  commit(): void
  merge(): void
  chooseStrategy(strategy: MergeStrategy): void
}
