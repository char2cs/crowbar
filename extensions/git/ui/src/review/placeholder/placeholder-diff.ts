import type { FileDiffMetadata } from '@pierre/diffs'
import type { ReviewPiece } from '@/review/piece/review-piece'
import { changeTypeOf } from './change-type'
import { placeholderHunks, sumBy } from './placeholder-hunks'

export function placeholderDiff(piece: ReviewPiece): FileDiffMetadata {
  const { path, oldPath, oldMode, newMode } = piece.file
  const hunks = placeholderHunks(piece)
  return {
    name: path,
    prevName: oldPath,
    type: changeTypeOf(piece),
    prevMode: oldMode,
    mode: newMode,
    hunks,
    splitLineCount: sumBy(hunks, (hunk) => hunk.splitLineCount),
    unifiedLineCount: sumBy(hunks, (hunk) => hunk.unifiedLineCount),
    isPartial: true,
    deletionLines: [],
    additionLines: [],
  }
}

function isEmpty({ deletionLines, additionLines }: FileDiffMetadata): boolean {
  return deletionLines.length + additionLines.length === 0
}

export function isSamePlaceholder(shown: FileDiffMetadata, next: FileDiffMetadata): boolean {
  const sameLines =
    shown.unifiedLineCount === next.unifiedLineCount && shown.splitLineCount === next.splitLineCount
  const sameShape = sameLines && shown.hunks.length === next.hunks.length
  const sameKind = sameShape && shown.type === next.type
  return sameKind && [shown, next].every(isEmpty)
}
