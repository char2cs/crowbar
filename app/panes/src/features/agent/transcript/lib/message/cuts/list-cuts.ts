import type { BlockCut } from '@/features/agent/transcript/lib/message/cuts/block-cut'
import type { ListEntry } from '@/features/agent/transcript/lib/message/cuts/list-entry'
import { ListScan } from '@/features/agent/transcript/lib/message/cuts/list-scan'
import { linesFrom } from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'

const INDENTED_LINE = /\n(?=[ \t]+\S)/g
const FLUSH_LINE = /\n(?=\S)/

function endOf(text: string, { at }: ListEntry, next: ListEntry | undefined): number {
  const source = text.slice(at, next?.at)
  const flush = source.search(FLUSH_LINE)
  return at + (flush < 0 ? source.length : flush + 1)
}

function renumbered(text: string, entry: ListEntry, end: number): BlockCut {
  const { at, digits, number } = entry
  const shown = String(number).padStart(digits.length, '0')
  const wider = ' '.repeat(shown.length - digits.length)
  const source = text.slice(at, end).replace(INDENTED_LINE, `\n${wider}`)
  return { at, opening: source.replace(digits, shown), resume: end }
}

export function listCuts(text: string): BlockCut[] {
  const scan = new ListScan()
  const entries = [...linesFrom(text, 0)].flatMap((line) => scan.read(line) ?? [])
  return entries.flatMap((entry, order) => {
    if (!entry.goesOn) return []
    if (!entry.digits || Number(entry.digits) === entry.number) return [{ at: entry.at }]
    return [renumbered(text, entry, endOf(text, entry, entries[order + 1]))]
  })
}
