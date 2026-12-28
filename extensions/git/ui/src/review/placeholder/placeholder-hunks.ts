import type { Hunk } from '@pierre/diffs'
import type { ListedFile } from '@/listing/listed-file'
import type { FilePart } from '@/listing/shape/file-part'
import type { HunkShape } from '@/listing/shape/hunk-shape'
import type { ReviewPiece } from '@/review/piece/review-piece'

interface HunkCursor {
  unified: number
  split: number
  additions: number
  deletions: number
  oldEnd: number
}

export function sumBy<T>(items: readonly T[], of: (item: T) => number): number {
  return items.reduce((total, item) => total + of(item), 0)
}

function distributeContext(shapes: readonly HunkShape[], deletions: number): number[] {
  const caps = shapes.map((s) => Math.min(s.oldLines, s.newLines))
  const capTotal = sumBy(caps, (c) => c)
  if (capTotal === 0 || deletions < 0) return caps.map(() => 0)

  const oldTotal = sumBy(shapes, (s) => s.oldLines)
  const contextTotal = Math.min(Math.max(oldTotal - deletions, 0), capTotal)
  return caps.map((cap) => Math.round((contextTotal * cap) / capTotal))
}

function nextHunk(cursor: HunkCursor, shape: HunkShape, context: number): Hunk {
  const shared = Math.min(context, shape.oldLines, shape.newLines)
  const additionLines = shape.newLines - shared
  const deletionLines = shape.oldLines - shared
  const hunk: Hunk = {
    collapsedBefore: Math.max(0, shape.oldStart - cursor.oldEnd),
    additionStart: shape.newStart,
    additionCount: shape.newLines,
    additionLines,
    additionLineIndex: cursor.additions,
    deletionStart: shape.oldStart,
    deletionCount: shape.oldLines,
    deletionLines,
    deletionLineIndex: cursor.deletions,
    hunkContent: [],
    hunkSpecs: `@@ -${shape.oldStart},${shape.oldLines} +${shape.newStart},${shape.newLines} @@`,
    splitLineStart: cursor.split,
    splitLineCount: shared + Math.max(additionLines, deletionLines),
    unifiedLineStart: cursor.unified,
    unifiedLineCount: shared + additionLines + deletionLines,
    noEOFCRDeletions: false,
    noEOFCRAdditions: false,
  }
  advance(cursor, shape, hunk)
  return hunk
}

function advance(cursor: HunkCursor, shape: HunkShape, hunk: Hunk): void {
  cursor.unified += hunk.unifiedLineCount
  cursor.split += hunk.splitLineCount
  cursor.additions += shape.newLines
  cursor.deletions += shape.oldLines
  cursor.oldEnd = shape.oldStart + shape.oldLines
}

function buildHunks(shapes: readonly HunkShape[], context: readonly number[]): Hunk[] {
  const cursor: HunkCursor = { unified: 0, split: 0, additions: 0, deletions: 0, oldEnd: 1 }
  return shapes.map((shape, i) => nextHunk(cursor, shape, context[i]))
}

function buildTailHunk(hunks: readonly Hunk[], additions: number, deletions: number): Hunk {
  const previous = hunks[hunks.length - 1]
  return {
    collapsedBefore: 0,
    additionStart: previous != null ? previous.additionStart + previous.additionCount : 1,
    additionCount: additions,
    additionLines: additions,
    additionLineIndex: previous != null ? previous.additionLineIndex + previous.additionCount : 0,
    deletionStart: previous != null ? previous.deletionStart + previous.deletionCount : 1,
    deletionCount: deletions,
    deletionLines: deletions,
    deletionLineIndex: previous != null ? previous.deletionLineIndex + previous.deletionCount : 0,
    hunkContent: [],
    splitLineStart: previous != null ? previous.splitLineStart + previous.splitLineCount : 0,
    splitLineCount: Math.max(additions, deletions),
    unifiedLineStart: previous != null ? previous.unifiedLineStart + previous.unifiedLineCount : 0,
    unifiedLineCount: additions + deletions,
    noEOFCRDeletions: false,
    noEOFCRAdditions: false,
  }
}

function withTailHunk(hunks: Hunk[], file: ListedFile): Hunk[] {
  if (!file.isPartial) return hunks
  const additions = Math.max(0, file.additions - sumBy(hunks, (h) => h.additionLines))
  const deletions = Math.max(0, file.deletions - sumBy(hunks, (h) => h.deletionLines))
  return additions + deletions === 0
    ? hunks
    : [...hunks, buildTailHunk(hunks, additions, deletions)]
}

function shapeOf({ oldStart, newStart, context, added, removed }: FilePart): HunkShape {
  return { oldStart, newStart, oldLines: context + removed, newLines: context + added }
}

export function placeholderHunks({ file, part, number }: ReviewPiece): Hunk[] {
  if (!part) {
    return withTailHunk(buildHunks(file.hunks, distributeContext(file.hunks, file.deletions)), file)
  }
  const [hunk] = buildHunks([shapeOf(part)], [part.context])
  return [number === 1 ? hunk : { ...hunk, collapsedBefore: 0 }]
}
