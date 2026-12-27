import { parsePatchFiles } from '@pierre/diffs'
import type { FileDiffMetadata, Hunk } from '@pierre/diffs'
import type { ReviewPiece } from '@/review/piece/review-piece'
import { changeTypeOf } from '@/review/placeholder/change-type'

interface PatchText {
  text: string
  whole: boolean
  cacheKey: string
}

function parsedFile({ text, cacheKey }: PatchText): FileDiffMetadata | undefined {
  try {
    return parsePatchFiles(text, cacheKey)
      .flatMap((parsed) => parsed.files)
      .at(0)
  } catch {
    return undefined
  }
}

function movedUp(hunk: Hunk, rows: number): Hunk {
  return {
    ...hunk,
    splitLineStart: hunk.splitLineStart - rows,
    unifiedLineStart: hunk.unifiedLineStart - rows,
  }
}

function withoutLead(diff: FileDiffMetadata): FileDiffMetadata {
  const lead = diff.hunks.at(0)?.collapsedBefore ?? 0
  const [first, ...rest] = diff.hunks.map((hunk) => movedUp(hunk, lead))
  if (!first) return diff
  return {
    ...diff,
    hunks: [{ ...first, collapsedBefore: 0 }, ...rest],
    splitLineCount: diff.splitLineCount - lead,
    unifiedLineCount: diff.unifiedLineCount - lead,
  }
}

function asPart(diff: FileDiffMetadata, piece: ReviewPiece): FileDiffMetadata {
  const typed = { ...diff, type: changeTypeOf(piece) }
  return piece.number === 1 ? typed : withoutLead(typed)
}

export function parsePiece(piece: ReviewPiece, patch: PatchText): FileDiffMetadata | undefined {
  const parsed = parsedFile(patch)
  if (!parsed) return undefined
  const { path, oldPath } = piece.file
  const named = { ...parsed, name: path, prevName: oldPath, isPartial: !patch.whole }
  return piece.part ? asPart(named, piece) : named
}
