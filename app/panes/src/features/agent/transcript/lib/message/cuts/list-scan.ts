import type { ListEntry } from '@/features/agent/transcript/lib/message/cuts/list-entry'
import {
  fenceAfter,
  type linesFrom,
  openedFence,
} from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'

type Line = ReturnType<typeof linesFrom> extends Iterable<infer One> ? One : never
type Fence = ReturnType<typeof openedFence>

const MARKER = /^( {0,3})(\d{0,9})([-+*]|[.)])([ \t]+|$)/
const THEMATIC_BREAK = /^ {0,3}([-*_])(?:[ \t]*\1){2,}[ \t]*$/
const HTML = /^ {0,3}</
const BREAKS_LIST = /^ {0,3}(?:#{1,6}(?:\s|$)|`{3}|~{3}|[>|])/
const NUMBER_SIGNS = ['.', ')']
const TAB = '    '
const WIDEST_GAP = 4

interface Marker {
  sign: string
  digits: string
  offset: number
  filled: boolean
}

function markerOf(text: string): Marker | null {
  const match = THEMATIC_BREAK.test(text) ? null : MARKER.exec(text)
  if (!match) return null
  const [, indent = '', digits = '', sign = '', gap = ''] = match
  const isNumbered = NUMBER_SIGNS.includes(sign)
  if (isNumbered !== digits.length > 0) return null
  const width = gap.length > WIDEST_GAP ? 1 : gap.length || 1
  const offset = indent.length + digits.length + sign.length + width
  return { sign, digits, offset, filled: gap.length > 0 }
}

const indentOf = (text: string) => text.replaceAll('\t', TAB).search(/\S/)

const interruptsText = ({ digits, filled }: Marker) => filled && (!digits || Number(digits) === 1)

export class ListScan {
  private entry: ListEntry | undefined
  private fence: Fence = null
  private inHtml = false
  private afterBlank = true
  private afterText = false

  read(line: Line): ListEntry | undefined {
    if (this.fence) {
      this.fence = fenceAfter(this.fence, line.text)
      return undefined
    }
    const isBlank = line.text.trim() === ''
    const wasBlank = this.afterBlank
    this.afterBlank = isBlank
    if (isBlank) return this.pause()
    const isInside = this.entry && indentOf(line.text) >= this.entry.offset
    if (this.inHtml || isInside) return undefined
    const marker = markerOf(line.text)
    const opens = marker && (!this.afterText || interruptsText(marker))
    return opens ? this.open(marker, line) : this.leave(line, wasBlank)
  }

  private pause(): undefined {
    this.inHtml = false
    this.afterText = false
  }

  private open({ sign, digits, offset }: Marker, { start }: Line): ListEntry {
    const before = this.entry?.sign === sign ? this.entry : undefined
    const number = before ? before.number + 1 : Number(digits)
    this.afterText = false
    this.entry = { at: start, sign, digits, offset, number, goesOn: !!before }
    return this.entry
  }

  private leave({ text }: Line, wasBlank: boolean): undefined {
    this.inHtml = HTML.test(text)
    this.fence = openedFence(text)
    const isBlock = this.inHtml || BREAKS_LIST.test(text) || THEMATIC_BREAK.test(text)
    if (isBlock || wasBlank) this.entry = undefined
    this.afterText = !isBlock && !this.entry
  }
}
