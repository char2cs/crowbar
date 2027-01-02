import type { BlockCut } from '@/features/agent/transcript/lib/message/cuts/block-cut'
import { linesFrom } from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'

const ROW = /^ {0,3}\|/
const RULE_CELL = String.raw`[ \t]*:?-+:?[ \t]*`
const HEAD_RULE = new RegExp(String.raw`^ {0,3}\|${RULE_CELL}(?:\|${RULE_CELL})*\|?[ \t]*$`)
const OTHER_BEFORE = /^(?:\s|`{3}|~{3}|<)/
const ESCAPED = /\\./g
const OUTER_PIPES = /^\s*\||\|\s*$/g

const cellsOf = (row: string) => row.replace(ESCAPED, '').replace(OUTER_PIPES, '').split('|').length

function headEnd(lines: { text: string }[]): number {
  const rule = lines.findIndex(({ text }) => HEAD_RULE.test(text))
  const head = lines[rule - 1]?.text ?? ''
  const isHead = ROW.test(head) && cellsOf(head) === cellsOf(lines[rule]?.text ?? '')
  const isReached = !lines.slice(0, rule).some(({ text }) => OTHER_BEFORE.test(text))
  return isHead && isReached ? rule : -1
}

export function tableCuts(text: string): BlockCut[] {
  const lines = [...linesFrom(text, 0)]
  const rule = headEnd(lines)
  const first = lines[rule + 1]
  if (rule < 0 || !first) return []
  const opening = text.slice(lines[rule - 1]?.start, first.start)
  const below = lines.slice(rule + 1)
  const end = below.findIndex((line) => !ROW.test(line.text))
  const rows = end < 0 ? below : below.slice(0, end)
  return rows.slice(1).map(({ start }) => ({ at: start, opening }))
}
