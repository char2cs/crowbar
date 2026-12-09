import { getReviewPatch } from '../api/review-window-api'
import type { ReviewThread } from '../types/review-thread'
import { InflightRequests } from './inflight-requests'

const CONTEXT_LINES = 3
const MAX_SNIPPET_LINES = 12

const HUNK_HEADER = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/

const ROW_MARKS: readonly string[] = [' ', '+', '-']

const NO_NEWLINE_MARK = '\\'

type RowMark = ' ' | '+' | '-'

type ThreadAnchor = Pick<ReviewThread, 'filePath' | 'side' | 'lineNumber' | 'startLine'>

interface Row {
  mark: RowMark
  text: string
  oldNo: number | null
  newNo: number | null
  oldCursor: number
  trailer?: string
}

interface RowState {
  rows: Row[]
  oldNo: number
  newNo: number
}

const patches = new InflightRequests<string>()

function isRowMark(mark: string | undefined): mark is RowMark {
  return mark !== undefined && ROW_MARKS.includes(mark)
}

function addLine(state: RowState, line: string): RowState {
  const mark = line[0]
  if (mark === NO_NEWLINE_MARK) {
    const last = state.rows.at(-1)
    if (last) last.trailer = line
    return state
  }
  if (!isRowMark(mark)) return state
  state.rows.push({
    mark,
    text: line.slice(1),
    oldNo: mark === '+' ? null : state.oldNo,
    newNo: mark === '-' ? null : state.newNo,
    oldCursor: state.oldNo,
  })
  if (mark !== '+') state.oldNo++
  if (mark !== '-') state.newNo++
  return state
}

function rowsOf(hunkBody: readonly string[], oldStart: number, newStart: number): Row[] {
  const start: RowState = { rows: [], oldNo: oldStart, newNo: newStart }
  return hunkBody.reduce(addLine, start).rows
}

function rowsOfHunk(hunk: readonly string[]): Row[] {
  const match = HUNK_HEADER.exec(hunk[0])
  return match ? rowsOf(hunk.slice(1), Number(match[1]), Number(match[2])) : []
}

function hunksOf(lines: readonly string[]): string[][] {
  const starts = lines.flatMap((line, i) => (HUNK_HEADER.test(line) ? [i] : []))
  return starts.map((start, n) => lines.slice(start, starts[n + 1] ?? lines.length))
}

function indexOfLine(rows: readonly Row[], side: ReviewThread['side'], line: number): number {
  return rows.findIndex((r) => (side === 'old' ? r.oldNo : r.newNo) === line)
}

export function sliceThreadPatch(patch: string, thread: ThreadAnchor): string | null {
  const lines = patch.split('\n')
  const firstHunk = lines.findIndex((l) => HUNK_HEADER.test(l))
  if (firstHunk < 0) return null
  const header = lines.slice(0, firstHunk)

  for (const hunk of hunksOf(lines.slice(firstHunk))) {
    const rows = rowsOfHunk(hunk)
    const anchor = indexOfLine(rows, thread.side, thread.lineNumber)
    if (anchor >= 0) return buildPatch(header, thread, rows, anchor)
  }
  return null
}

function buildPatch(
  header: readonly string[],
  thread: ThreadAnchor,
  rows: readonly Row[],
  anchor: number,
): string {
  const startIdx = indexOfLine(rows, thread.side, thread.startLine)
  const top = startIdx >= 0 ? Math.min(startIdx, anchor) : anchor
  const from = Math.max(0, Math.max(top - CONTEXT_LINES, anchor + 1 - MAX_SNIPPET_LINES))
  const slice = rows.slice(from, anchor + 1)

  const oldRows = slice.filter((r) => r.mark !== '+')
  const newRows = slice.filter((r) => r.mark !== '-')
  const oldStart = oldRows[0]?.oldNo ?? slice[0].oldCursor - 1
  const newStart = newRows[0]?.newNo ?? 0
  const head =
    header.length > 0
      ? [...header]
      : [
          `diff --git a/${thread.filePath} b/${thread.filePath}`,
          `--- a/${thread.filePath}`,
          `+++ b/${thread.filePath}`,
        ]
  const body = slice.flatMap((r) => (r.trailer ? [r.mark + r.text, r.trailer] : [r.mark + r.text]))
  return [
    ...head,
    `@@ -${oldStart},${oldRows.length} +${newStart},${newRows.length} @@`,
    ...body,
    '',
  ].join('\n')
}

export function fetchFilePatch(wsId: string, path: string): Promise<string> {
  return patches.share(
    `${wsId}\u0000${path}`,
    async () => (await getReviewPatch({ wsId }, path)).patch,
  )
}
