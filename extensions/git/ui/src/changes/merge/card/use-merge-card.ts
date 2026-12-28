import { useMemo } from 'react'
import { commitChanges, mergeIntoParent } from '@/changes/changes-api'
import { commitSelection, countChosen } from '@/changes/commit/commit-selection'
import { useCommitDraft } from '@/changes/commit/use-commit-draft'
import { canCommit, offersCommit } from '@/changes/merge/note/merge-facts'
import { mergeNotes } from '@/changes/merge/note/merge-notes'
import { useStrategyChoice } from '@/changes/merge/strategy/use-strategy-choice'
import { useMergeRun } from '@/changes/merge/use-merge-run'
import type { FollowedListing } from '@/listing/feed/followed-listing'
import { useListing } from '@/listing/feed/use-listing'
import type { MergeCardInput } from './merge-card-input'
import type { MergeCardState } from './merge-card-state'

function useTicked(
  { files, complete }: FollowedListing,
  skipped: ReadonlySet<string>,
): number | null {
  const chosen = useMemo(() => countChosen(files, skipped), [files, skipped])
  return complete ? chosen : null
}

export function useMergeCard(input: MergeCardInput): MergeCardState {
  const { folderId, refresh } = input
  const uncommitted = useListing(
    offersCommit(input.box) ? { wsId: folderId, uncommitted: true } : null,
  )
  const { clear, ...draft } = useCommitDraft()
  const ticked = useTicked(uncommitted, draft.skipped)
  const mergeRun = useMergeRun(refresh)
  const choice = useStrategyChoice({
    folderId,
    stored: input.box.strategy,
    refresh,
    fail: mergeRun.fail,
  })
  const work = mergeRun.running ?? input.box.work
  const box = { ...input.box, strategy: choice.strategy, work }

  const commit = () => {
    const message = draft.message.trim()
    if (message === '' || !canCommit(box, ticked)) return
    const selection = commitSelection(uncommitted.files, draft.skipped)
    const job = commitChanges(folderId, { message, ...selection })
    void mergeRun.run('committing', job.then(clear))
  }

  const merge = () => {
    void mergeRun.run('merging', mergeIntoParent(folderId))
  }

  return {
    box,
    ...draft,
    uncommitted,
    ticked,
    notes: mergeNotes(box, mergeRun),
    commit,
    merge,
    chooseStrategy: choice.choose,
  }
}
