import { commitChanges, mergeIntoParent } from '@/changes/changes-api'
import { canCommit } from '@/changes/merge/note/merge-facts'
import { mergeNotes } from '@/changes/merge/note/merge-notes'
import type { MergeCardInput } from './merge-card-input'
import type { MergeCardState } from './merge-card-state'
import { useCommitDraft } from '@/changes/commit/use-commit-draft'
import { useMergeRun } from '@/changes/merge/use-merge-run'
import { useStrategyChoice } from '@/changes/merge/strategy/use-strategy-choice'

async function mergeNotingConflicts(folderId: string, onConflicts: () => void): Promise<void> {
  const outcome = await mergeIntoParent(folderId)
  if (outcome.conflictsPending) onConflicts()
}

export function useMergeCard(input: MergeCardInput): MergeCardState {
  const { folderId, refresh } = input
  const draft = useCommitDraft(input.box.uncommitted)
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
    const subject = draft.message.trim()
    if (subject === '' || !canCommit(box, draft.paths.length)) return
    const skipped = box.uncommitted.filter((path) => draft.skipped.has(path))
    const job = commitChanges(folderId, { message: subject, paths: draft.paths, skipped })
    void mergeRun.run('committing', job.then(draft.clear))
  }

  const merge = () => {
    mergeRun.clearConflicts()
    void mergeRun.run('merging', mergeNotingConflicts(folderId, mergeRun.noteConflicts))
  }

  return {
    box,
    ...draft,
    notes: mergeNotes(box, mergeRun),
    commit,
    merge,
    chooseStrategy: choice.choose,
  }
}
