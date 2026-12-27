import type { MergeBox } from '@/changes/merge/card/merge-box'
import { confirmCopy } from '@/changes/merge/strategy/merge-strategies'

const MERGING_LABEL = 'Merging…'
const COMMITTING_LABEL = 'Committing…'
const COMMIT_LABEL = 'Commit'

export function mergeTitle(box: MergeBox): string {
  if (!box.parent) return 'Merge'
  return `${box.merged ? 'Merged into' : 'Merge into'} ${box.parent}`
}

export function offersMerge(box: MergeBox): boolean {
  return box.parent !== ''
}

export function showsMergeContent(box: MergeBox): boolean {
  return !box.merged
}

export function offersCommit(box: MergeBox): boolean {
  return box.uncommitted > 0
}

export function commitLabel(box: MergeBox, ticked: number | null): string {
  if (box.work === 'committing') return COMMITTING_LABEL
  if (ticked === null) return COMMIT_LABEL
  return ticked === 1 ? 'Commit 1 change' : `Commit ${ticked} changes`
}

export function canCommit(box: MergeBox, ticked: number | null): boolean {
  return box.work === 'idle' && Number(ticked) > 0
}

export function confirmLabel(box: MergeBox): string {
  if (box.work === 'merging') return MERGING_LABEL
  return confirmCopy(box.strategy)
}

export function canMerge(box: MergeBox): boolean {
  const unblocked = box.blocked === null
  return !box.merged && box.work === 'idle' && unblocked
}
