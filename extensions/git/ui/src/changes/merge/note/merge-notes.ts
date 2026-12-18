import type { MergeBox } from '@/changes/merge/card/merge-box'
import type { MergeNote } from './merge-note'
import { conflictNote } from './conflict-note'

interface LocalOutcome {
  conflicts: boolean
  failure: string | null
}

export function mergeNotes(box: MergeBox, local: LocalOutcome): MergeNote[] {
  const muted = [box.blocked, box.working, local.conflicts ? conflictNote(box.parent) : null]
  const negative = [box.error, local.failure]
  return [
    ...muted.filter((text) => text !== null).map((text): MergeNote => ({ text, tone: 'muted' })),
    ...negative
      .filter((text) => text !== null)
      .map((text): MergeNote => ({ text, tone: 'negative' })),
  ]
}
