import type { Value } from 'platejs'
import {
  DIAGRAM_FENCES,
  type DiagramFence,
} from '@/features/agent/transcript/plate/message/diagram-fence'
import type { StreamCursor } from '@/features/agent/transcript/plate/stream/stream-cursor'

export const FRESH_CURSOR: StreamCursor = { offset: 0, blocks: 0, prefix: '', disabled: false }

const FENCE = /^ {0,3}(`{3,}|~{3,})(.*)$/
const LIST_MARKER = /^\s*(?:[-+*]|\d{1,9}[.)])(?:\s|$)/
const REFERENCE_DEFINITION = String.raw`\[[^\]]*\]:`
const HTML_BLOCK = String.raw`<(?:script|pre|style|textarea|!--|\?|![A-Za-z]|!\[CDATA\[)`
const BACKWARD = new RegExp(`^ {0,3}(?:${REFERENCE_DEFINITION}|${HTML_BLOCK})`, 'i')

const CHUNK = { plain: 'plain', list: 'list', other: 'other' } as const

const LINE = { inside: 'inside', backward: 'backward', chunk: 'chunk' } as const

type LineOutcome = (typeof LINE)[keyof typeof LINE]

type ChunkKind = (typeof CHUNK)[keyof typeof CHUNK]

interface CutPlace {
  at: number
  fence?: Fence
}

interface Fence {
  flush: boolean
  char: string
  length: number
  info: string
}

interface Line {
  text: string
  start: number
  complete: boolean
}

interface ScanState {
  fence: Fence | null
  afterBlank: boolean
  kind: ChunkKind
  started: boolean
}

interface Scan {
  candidates: number[]
  backward: boolean
}

export function* linesFrom(md: string, from: number): Generator<Line> {
  let pos = from
  while (pos < md.length) {
    const nl = md.indexOf('\n', pos)
    const complete = nl !== -1
    const end = complete ? nl : md.length
    yield { text: md.slice(pos, end).replace(/\r$/, ''), start: pos, complete }
    if (!complete) return
    pos = nl + 1
  }
}

export function openedFence(line: string): Fence | null {
  const match = FENCE.exec(line)
  if (!match) return null
  const [, marker = '', info = ''] = match
  const flush = !line.startsWith(' ')
  return { flush, char: marker.charAt(0), length: marker.length, info }
}

function closesFence(fence: Fence, line: string): boolean {
  const closing = openedFence(line)
  if (!closing) return false
  const sameChar = closing.char === fence.char
  return sameChar && closing.length >= fence.length && closing.info.trim() === ''
}

export function fenceAfter(fence: Fence | null, line: string): Fence | null {
  if (!fence) return openedFence(line)
  return closesFence(fence, line) ? null : fence
}

function lastFence(md: string, from: number) {
  let fence: Fence | null = null
  let partial = false
  for (const line of linesFrom(md, from)) {
    const opened = !fence
    fence = fenceAfter(fence, line.text)
    partial = opened && fence !== null && !line.complete
  }
  return { fence, partial }
}

function fenceLang(fence: Fence): string {
  const [word = ''] = fence.info.trim().split(/\s/)
  const [lang = ''] = word.split(':')
  return lang
}

export function openDiagramFence(md: string, from: number): DiagramFence | null {
  const { fence, partial } = lastFence(md, from)
  if (!fence) return null
  const lang = fenceLang(fence)
  const typing = partial && lang
  if (typing) return DIAGRAM_FENCES.find((d) => d.startsWith(lang)) ?? null
  if (partial) return null
  return DIAGRAM_FENCES.find((d) => d === lang) ?? null
}

function chunkKindOf(text: string): ChunkKind {
  if (/^\s/.test(text)) return CHUNK.other
  return LIST_MARKER.test(text) ? CHUNK.list : CHUNK.plain
}

function absorbContentLine(state: ScanState, line: Line): boolean {
  const marker = LIST_MARKER.test(line.text)
  const flush = !/^\s/.test(line.text)
  const breaksList = !marker || state.kind === CHUNK.plain
  const afterBlankLine = state.started && state.afterBlank
  const startsChunk = afterBlankLine && flush && line.complete && breaksList
  const startsBlock = !state.started || state.afterBlank
  if (startsBlock) state.kind = chunkKindOf(line.text)
  if (!startsBlock && marker) state.kind = CHUNK.list
  state.afterBlank = false
  state.started = true
  state.fence = openedFence(line.text)
  return startsChunk
}

function readLine(state: ScanState, line: Line): LineOutcome {
  if (state.fence) {
    state.fence = fenceAfter(state.fence, line.text)
    return LINE.inside
  }
  if (line.text.trim() === '') {
    state.afterBlank = true
    return LINE.inside
  }
  if (BACKWARD.test(line.text)) return LINE.backward
  return absorbContentLine(state, line) ? LINE.chunk : LINE.inside
}

function freshScan(): ScanState {
  return { fence: null, afterBlank: false, kind: CHUNK.plain, started: false }
}

function scanFrom(md: string, from: number): Scan {
  const candidates: number[] = []
  const state = freshScan()
  for (const line of linesFrom(md, from)) {
    const outcome = readLine(state, line)
    if (outcome === LINE.backward) return { candidates, backward: true }
    if (outcome === LINE.chunk) candidates.push(line.start)
  }
  return { candidates, backward: false }
}

function placeIn(state: ScanState, outcome: LineOutcome, { start }: Line): CutPlace | undefined {
  if (outcome === LINE.chunk) return { at: start }
  const { fence } = state
  return fence?.flush ? { at: start, fence } : undefined
}

function* placesOf(md: string): Generator<CutPlace | null> {
  const state = freshScan()
  let codeBegun = false
  for (const line of linesFrom(md, 0)) {
    const isInCode = codeBegun && !!state.fence
    codeBegun = !!state.fence
    const outcome = readLine(state, line)
    if (outcome === LINE.backward) yield null
    const place = placeIn(state, outcome, line)
    const isBeforeCode = !!place?.fence && !isInCode
    if (place && !isBeforeCode) yield place
  }
}

export function cutPlaces(md: string): CutPlace[] | null {
  const places = [...placesOf(md)]
  return places.includes(null) ? null : places.filter((place) => place !== null)
}

function settledCursor(
  md: string,
  at: StreamCursor,
  boundary: number,
  parse: (md: string) => Value,
) {
  const settledBlocks = at.blocks + parse(md.slice(at.offset, boundary)).length
  return {
    offset: boundary,
    blocks: settledBlocks,
    prefix: md.slice(0, boundary),
    disabled: false,
  }
}

export function parseStreamingMarkdown(
  md: string,
  cursor: StreamCursor,
  current: Value,
  parse: (md: string) => Value,
): { value: Value; cursor: StreamCursor } {
  const intact = md.startsWith(cursor.prefix) && current.length >= cursor.blocks
  const at = intact ? cursor : FRESH_CURSOR
  if (at.disabled) return { value: parse(md), cursor: { ...at, prefix: md } }

  const scan = scanFrom(md, at.offset)
  if (scan.backward) {
    return { value: parse(md), cursor: { ...FRESH_CURSOR, disabled: true, prefix: md } }
  }

  const tail = parse(at.offset === 0 ? md : md.slice(at.offset))
  const value = at.blocks === 0 ? tail : [...current.slice(0, at.blocks), ...tail]

  const boundary = scan.candidates[scan.candidates.length - 2]
  if (boundary === undefined) return { value, cursor: at }
  return { value, cursor: settledCursor(md, at, boundary, parse) }
}
