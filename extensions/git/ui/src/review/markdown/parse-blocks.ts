import type { MarkdownBlock } from './markdown-block'

interface BlockRead {
  block: MarkdownBlock | null
  used: number
}

type BlockReader = (lines: readonly string[], at: number) => BlockRead | null

const FENCE = '```'

const HEADING = /^(#{1,6})\s+(.*)$/

const RULE = /^(-{3,}|\*{3,}|_{3,})\s*$/

const LIST_ITEM = /^\s*([-*+]|\d+\.)\s+(.*)$/

const ORDERED_MARKER = /^\d/

const TASK = /^\[( |x|X)\]\s+(.*)$/

const QUOTE_PREFIX = /^>\s?/

const BLANK = ''

function isBlank(line: string): boolean {
  return line.trim() === BLANK
}

function startsBlock(line: string): boolean {
  const opener = line.startsWith(FENCE) || HEADING.test(line) || RULE.test(line)
  return opener || LIST_ITEM.test(line) || QUOTE_PREFIX.test(line)
}

function runLength(lines: readonly string[], at: number, accepts: (line: string) => boolean) {
  const end = lines.findIndex((line, index) => index >= at && !accepts(line))
  return (end === -1 ? lines.length : end) - at
}

const readFence: BlockReader = (lines, at) => {
  if (!lines[at].startsWith(FENCE)) return null
  const close = lines.findIndex((line, index) => index > at && line.startsWith(FENCE))
  const end = close === -1 ? lines.length : close
  const text = lines.slice(at + 1, end).join('\n')
  return { block: { kind: 'code', text }, used: Math.min(end + 1, lines.length) - at }
}

const readHeading: BlockReader = (lines, at) => {
  const match = HEADING.exec(lines[at])
  if (!match) return null
  return { block: { kind: 'heading', level: match[1].length, text: match[2] }, used: 1 }
}

const readRule: BlockReader = (lines, at) =>
  RULE.test(lines[at]) ? { block: { kind: 'rule' }, used: 1 } : null

const readQuote: BlockReader = (lines, at) => {
  if (!QUOTE_PREFIX.test(lines[at])) return null
  const used = runLength(lines, at, (line) => QUOTE_PREFIX.test(line))
  const text = lines
    .slice(at, at + used)
    .map((line) => line.replace(QUOTE_PREFIX, ''))
    .join('\n')
  return { block: { kind: 'quote', text }, used }
}

function listItemOf(line: string) {
  const text = (LIST_ITEM.exec(line) as RegExpExecArray)[2]
  const task = TASK.exec(text)
  if (!task) return { text, checked: null }
  return { text: task[2], checked: task[1] !== ' ' }
}

const readList: BlockReader = (lines, at) => {
  if (!LIST_ITEM.test(lines[at])) return null
  const used = runLength(lines, at, (line) => LIST_ITEM.test(line))
  const marker = (LIST_ITEM.exec(lines[at]) as RegExpExecArray)[1]
  const items = lines.slice(at, at + used).map(listItemOf)
  return { block: { kind: 'list', ordered: ORDERED_MARKER.test(marker), items }, used }
}

const readParagraph: BlockReader = (lines, at) => {
  const used = Math.max(
    1,
    runLength(lines, at, (line) => !isBlank(line) && !startsBlock(line)),
  )
  return { block: { kind: 'paragraph', text: lines.slice(at, at + used).join('\n') }, used }
}

const READERS: readonly BlockReader[] = [
  readFence,
  readHeading,
  readRule,
  readQuote,
  readList,
  readParagraph,
]

function readBlock(lines: readonly string[], at: number): BlockRead {
  if (isBlank(lines[at])) return { block: null, used: 1 }
  const read = READERS.map((reader) => reader(lines, at)).find((candidate) => candidate !== null)
  return read ?? { block: null, used: 1 }
}

function collect(lines: readonly string[], at: number): MarkdownBlock[] {
  if (at >= lines.length) return []
  const { block, used } = readBlock(lines, at)
  const rest = collect(lines, at + used)
  return block ? [block, ...rest] : rest
}

export function parseBlocks(source: string): MarkdownBlock[] {
  return collect(source.replace(/\r\n?/g, '\n').split('\n'), 0)
}
