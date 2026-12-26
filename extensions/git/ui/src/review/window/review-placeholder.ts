import { parsePatchFiles } from '@pierre/diffs'
import type { ChangeTypes, FileDiffMetadata, Hunk } from '@pierre/diffs'
import type { FileOutline } from '@/review/file/file-outline'
import type { GitDiff } from '@/review/file/git-diff'
import type { HunkShape } from '@/review/file/hunk-shape'
import type { ReviewFileEntry } from '@/review/file/review-file-entry'
import { isImagePath } from '@/review/image/image-path'
import { PATCH_LINE_CAP } from '@/review/window/plan/patch-window'

const FNV_OFFSET_BASIS = 0x811c9dc5

const FNV_PRIME = 0x01000193

const PATH_SEPARATOR_MIX = 0x2f

const SIGNATURE_RADIX = 36

interface HunkCursor {
  unified: number
  split: number
  additions: number
  deletions: number
  oldEnd: number
}

export function partitionReviewFiles(
  files: readonly GitDiff[],
  outline: readonly FileOutline[],
): ReviewFileEntry[] {
  const byPath = new Map(outline.map((entry) => [entry.path, entry] as const).reverse())
  return files.map((file) => entryOf(file, byPath.get(file.file_path)))
}

function entryOf(file: GitDiff, shape: FileOutline | undefined): ReviewFileEntry {
  const path = file.file_path
  const binary = shape?.isBinary ?? file.is_binary ?? false
  if (!binary) return { path, kind: 'diff', file, outline: shape }
  const image = file.is_image ?? isImagePath(path)
  return { path, kind: image ? 'image' : 'binary', file, outline: shape }
}

export function buildPlaceholderFileDiff(
  file: GitDiff,
  outline: FileOutline | undefined,
): FileDiffMetadata {
  const shapes = outline?.hunks ?? []
  const shaped = trimToPatchCap(
    buildPlaceholderHunks(shapes, distributeContext(shapes, file.deletions)),
  )
  const hunks = withTailHunk(shaped, file, outline)

  const name = outline?.path ?? file.file_path
  const prevName = outline?.oldPath ?? file.old_path
  return {
    name,
    prevName: prevName != null && prevName !== name ? prevName : undefined,
    type: changeTypeOf(file),
    prevMode: outline?.oldMode,
    mode: outline?.newMode,
    hunks,
    splitLineCount: sumBy(hunks, (h) => h.splitLineCount),
    unifiedLineCount: sumBy(hunks, (h) => h.unifiedLineCount),
    isPartial: true,
    deletionLines: [],
    additionLines: [],
  }
}

function withTailHunk(hunks: Hunk[], file: GitDiff, outline: FileOutline | undefined): Hunk[] {
  const room = PATCH_LINE_CAP - sumBy(hunks, (h) => h.unifiedLineCount)
  if (!outline?.isPartial || room <= 0) return hunks
  const missingAdditions = Math.max(
    0,
    countOf(file.additions) - sumBy(hunks, (h) => h.additionLines),
  )
  const missingDeletions = Math.max(
    0,
    countOf(file.deletions) - sumBy(hunks, (h) => h.deletionLines),
  )
  if (missingAdditions + missingDeletions <= 0) return hunks
  return [...hunks, reserveAtMost(buildTailHunk(hunks, missingAdditions, missingDeletions), room)]
}

function countOf(value: number | undefined): number {
  return typeof value === 'number' && value > 0 ? value : 0
}

function sumBy<T>(items: readonly T[], of: (item: T) => number): number {
  return items.reduce((total, item) => total + of(item), 0)
}

function changeTypeOf(file: GitDiff): ChangeTypes {
  if (file.is_new) return 'new'
  if (file.is_deleted) return 'deleted'
  if (file.is_renamed) return 'rename-changed'
  return 'change'
}

function trimToPatchCap(hunks: Hunk[]): Hunk[] {
  const kept: Hunk[] = []
  let unified = 0
  for (const hunk of hunks) {
    if (unified + hunk.unifiedLineCount > PATCH_LINE_CAP) break
    kept.push(hunk)
    unified += hunk.unifiedLineCount
  }
  if (kept.length > 0) return kept
  const first = hunks[0]
  return first != null ? [reserveAtMost(first, PATCH_LINE_CAP)] : []
}

function reserveAtMost(hunk: Hunk, room: number): Hunk {
  if (hunk.unifiedLineCount <= room || room <= 0) return hunk
  const scale = room / hunk.unifiedLineCount
  return {
    ...hunk,
    unifiedLineCount: room,
    splitLineCount: Math.max(1, Math.round(hunk.splitLineCount * scale)),
  }
}

function distributeContext(shapes: readonly HunkShape[], deletions = -1): number[] {
  const caps = shapes.map((s) => Math.min(s.oldLines, s.newLines))
  const capTotal = sumBy(caps, (c) => c)
  if (capTotal === 0 || deletions < 0) return caps.map(() => 0)

  const oldTotal = sumBy(shapes, (s) => s.oldLines)
  const contextTotal = Math.min(Math.max(oldTotal - deletions, 0), capTotal)
  return caps.map((cap) => Math.round((contextTotal * cap) / capTotal))
}

function buildPlaceholderHunks(shapes: readonly HunkShape[], context: readonly number[]): Hunk[] {
  const cursor: HunkCursor = { unified: 0, split: 0, additions: 0, deletions: 0, oldEnd: 1 }
  return shapes.map((shape, i) => nextHunk(cursor, shape, context[i] ?? 0))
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

export function patchCacheKey(
  wsId: string,
  commit: string | undefined,
  path: string,
  patch: string,
): string {
  return `${wsId}:${commit ?? ''}:${path}:${patch.length}`
}

export function parseSingleFilePatch(
  patch: string,
  cacheKey: string,
): FileDiffMetadata | undefined {
  try {
    return parsePatchFiles(patch, cacheKey)
      .flatMap((parsed) => parsed.files)
      .at(0)
  } catch {
    return undefined
  }
}

function mixHash(hash: number, code: number): number {
  return Math.imul(hash ^ code, FNV_PRIME)
}

function hashText(seed: number, text: string): number {
  const codes = Array.from({ length: text.length }, (_, i) => text.charCodeAt(i))
  return mixHash(codes.reduce(mixHash, seed), PATH_SEPARATOR_MIX)
}

export function signatureOf(paths: readonly string[]): string {
  const hash = paths.reduce(hashText, FNV_OFFSET_BASIS)
  return `${paths.length}:${(hash >>> 0).toString(SIGNATURE_RADIX)}`
}
