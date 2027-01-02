import { LONGEST_PARAGRAPH } from '@/features/agent/transcript/plate/remark-long-paragraph'

const PIECE_LENGTH = LONGEST_PARAGRAPH * 1.5
const SEARCH_LENGTH = 4 * 1024

const START = String.raw`(?=(?!\d{1,9}[.)](?:\s|$))[\p{L}\p{N}])`
const AFTER = [String.raw`\n`, String.raw`\s`, ''].map((end) => new RegExp(end + START, 'u'))

const BLANK_LINE = /\n[ \t]*\r?\n/
const BLOCK_SIGNS = [
  String.raw`#{1,6}(?:\s|$)`,
  String.raw`[-+*](?:\s|$)`,
  String.raw`\d{1,9}[.)]\s`,
  String.raw`=+\s*$`,
  String.raw`[-*_|: ]{3,}$`,
  '`{3}',
  '~{3}',
  '>',
  '<',
]
const OTHER_BLOCK = new RegExp(`^ {0,3}(?:${BLOCK_SIGNS.join('|')})`, 'im')
const INDENTED = /^(?: {4}|\t)/

function isOneParagraph(text: string): boolean {
  return !INDENTED.test(text) && !BLANK_LINE.test(text.trim()) && !OTHER_BLOCK.test(text)
}

function cutIn(text: string, from: number): number | undefined {
  const near = text.slice(from, from + SEARCH_LENGTH)
  for (const after of AFTER) {
    const match = after.exec(near)
    if (match) return from + match.index + match[0].length
  }
  return undefined
}

function* cutsIn(text: string): Generator<number> {
  const last = text.length - PIECE_LENGTH - SEARCH_LENGTH
  let from = PIECE_LENGTH
  while (from < last) {
    const cut = cutIn(text, from)
    if (cut !== undefined) yield cut
    from = cut === undefined ? from + SEARCH_LENGTH : cut + PIECE_LENGTH
  }
}

export function paragraphCuts(text: string): number[] {
  if (text.length <= 2 * PIECE_LENGTH || !isOneParagraph(text)) return []
  return [...cutsIn(text)]
}
