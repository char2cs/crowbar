import { parseDiffFromFile } from '@pierre/diffs'
import type { CodeLine } from '@/features/agent/composer/code/code-line'

const DIFF_BUDGET = 200_000

type Diff = ReturnType<typeof parseDiffFromFile>
type Hunk = Diff['hunks'][number]
type Part = Hunk['hunkContent'][number]
type ChangePart = Extract<Part, { type: 'change' }>

interface Cursor {
  del: number
  add: number
}

const bare = (line: string) => line.replace(/\r?\n$/, '')

function commonPrefix(line: string, other: string): number {
  const limit = Math.min(line.length, other.length)
  const mismatch = Array.from({ length: limit }, (_, i) => i).find((i) => line[i] !== other[i])
  return mismatch ?? limit
}

function commonSuffix(line: string, other: string, skip: number): number {
  const limit = Math.min(line.length, other.length) - skip
  const mismatch = Array.from({ length: Math.max(limit, 0) }, (_, i) => i).find(
    (i) => line[line.length - 1 - i] !== other[other.length - 1 - i],
  )
  return mismatch ?? Math.max(limit, 0)
}

function changed(line: string, other: string): [number, number] | undefined {
  const head = commonPrefix(line, other)
  const end = line.length - commonSuffix(line, other, head)
  return end > head ? [head, end] : undefined
}

function contextRows(diff: Diff, cursor: Cursor, lines: number): CodeLine[] {
  return Array.from({ length: lines }, (_, i) => ({
    text: bare(diff.additionLines[cursor.add + i]),
    tone: 'ctx',
    n: cursor.add + i + 1,
  }))
}

function changeRows(diff: Diff, cursor: Cursor, part: ChangePart): CodeLine[] {
  const { del, add } = cursor
  const removed = diff.deletionLines.slice(del, del + part.deletions).map(bare)
  const added = diff.additionLines.slice(add, add + part.additions).map(bare)
  const paired = removed.length === added.length
  const mark = (text: string, other: string) => (paired ? changed(text, other) : undefined)
  return [
    ...removed.map((text, i) => ({
      text,
      tone: 'del' as const,
      n: del + i + 1,
      mark: mark(text, added[i]),
    })),
    ...added.map((text, i) => ({
      text,
      tone: 'add' as const,
      n: add + i + 1,
      mark: mark(text, removed[i]),
    })),
  ]
}

function partRows(diff: Diff, cursor: Cursor, part: Part): CodeLine[] {
  if (part.type === 'context') {
    const rows = contextRows(diff, cursor, part.lines)
    cursor.del += part.lines
    cursor.add += part.lines
    return rows
  }
  const rows = changeRows(diff, cursor, part)
  cursor.del += part.deletions
  cursor.add += part.additions
  return rows
}

function hunkRows(diff: Diff, hunk: Hunk): CodeLine[] {
  const cursor = { del: hunk.deletionLineIndex, add: hunk.additionLineIndex }
  return hunk.hunkContent.flatMap((part) => partRows(diff, cursor, part))
}

export function diffLines(before: string, after: string): CodeLine[] {
  if (before.length + after.length > DIFF_BUDGET) return []
  const file = (contents: string) => ({ name: 'edit', contents: contents ? `${contents}\n` : '' })
  const diff = parseDiffFromFile(file(before), file(after))
  return diff.hunks.flatMap((hunk) => hunkRows(diff, hunk))
}
