import type { Descendant, Value } from 'platejs'

interface SourceBlock {
  start: number
  end: number
  keys: string[]
}

export interface MarkdownSource {
  text: string
  blocks: SourceBlock[]
}

type BlockPiece = { block: number }
type Piece = BlockPiece | { nodes: Descendant[] }

function canonical(value: unknown): string {
  if (Array.isArray(value)) return `[${value.map(canonical).join(',')}]`
  if (value === null || typeof value !== 'object') return JSON.stringify(value) ?? 'null'
  const entries = Object.keys(value)
    .filter((key) => key !== 'id')
    .sort()
    .map((key) => `${JSON.stringify(key)}:${canonical((value as Record<string, unknown>)[key])}`)
  return `{${entries.join(',')}}`
}

class NodeKeys {
  private readonly cache = new WeakMap<object, string>()

  readonly keyOf = (node: Descendant): string => {
    const cached = this.cache.get(node)
    if (cached !== undefined) return cached
    const key = canonical(node)
    this.cache.set(node, key)
    return key
  }
}

export function createNodeKeys(): NodeKeys {
  return new NodeKeys()
}

function isBlockPiece(piece: Piece): piece is BlockPiece {
  return 'block' in piece
}

function runMatches(keys: string[], at: number, run: string[]): boolean {
  if (at + run.length > keys.length) return false
  return run.every((key, i) => keys[at + i] === key)
}

class BlockAligner {
  private readonly at: number[]
  private head = 0
  private tail: number
  private first = 0
  private last: number

  constructor(
    private readonly keys: string[],
    private readonly blocks: SourceBlock[],
  ) {
    this.at = blocks.map(() => -1)
    this.tail = keys.length
    this.last = blocks.length - 1
  }

  align(): number[] {
    this.alignHead()
    this.alignTail()
    for (let b = this.first; b <= this.last; b++) this.placeInMiddle(b)
    return this.at
  }

  private alignHead(): void {
    while (this.first < this.blocks.length && this.matchesAtHead(this.first)) {
      this.at[this.first] = this.head
      this.head += this.blocks[this.first].keys.length
      this.first++
    }
  }

  private matchesAtHead(block: number): boolean {
    return runMatches(this.keys, this.head, this.blocks[block].keys)
  }

  private alignTail(): void {
    while (this.last >= this.first && this.tailHasRoomFor(this.last)) {
      const start = this.tail - this.blocks[this.last].keys.length
      if (!runMatches(this.keys, start, this.blocks[this.last].keys)) break
      this.at[this.last] = start
      this.tail = start
      this.last--
    }
  }

  private tailHasRoomFor(block: number): boolean {
    return this.tail - this.blocks[block].keys.length >= this.head
  }

  private placeInMiddle(block: number): void {
    const run = this.blocks[block].keys
    for (let i = this.head; i + run.length <= this.tail; i++) {
      if (!runMatches(this.keys, i, run)) continue
      this.at[block] = i
      this.head = i + run.length
      break
    }
  }
}

function alignBlocks(keys: string[], blocks: SourceBlock[]): number[] {
  return new BlockAligner(keys, blocks).align()
}

const isEmptyParagraph = (node: Descendant) =>
  (node as { type?: string }).type === 'p' &&
  !isListItem(node) &&
  (node as { children: Descendant[] }).children.every(
    (child) => (child as { text?: string }).text === '',
  )

const isListItem = (node: Descendant | undefined) =>
  !!node && typeof (node as { listStyleType?: unknown }).listStyleType === 'string'

interface ListSplitContext {
  value: Value
  blocks: SourceBlock[]
  at: number[]
  owner: number[]
}

function claimOwnership(owner: number[], pos: number, count: number, block: number): void {
  if (pos >= 0) owner.fill(block, pos, pos + count)
}

function splitsList(ctx: ListSplitContext, pos: number, count: number): boolean {
  const { value, owner } = ctx
  const before = pos - 1
  const after = pos + count
  const splitsBefore = before >= 0 && owner[before] === -1 && isListItem(value[before])
  const splitsAfter = after < value.length && owner[after] === -1 && isListItem(value[after])
  return (splitsBefore && isListItem(value[pos])) || (splitsAfter && isListItem(value[after - 1]))
}

function releaseIfSplitting(ctx: ListSplitContext, block: number): boolean {
  const pos = ctx.at[block]
  const count = ctx.blocks[block].keys.length
  if (pos < 0 || count === 0) return false
  if (!splitsList(ctx, pos, count)) return false
  ctx.owner.fill(-1, pos, pos + count)
  ctx.at[block] = -1
  return true
}

function releaseSplitLists(value: Value, blocks: SourceBlock[], at: number[]): void {
  const owner = new Array<number>(value.length).fill(-1)
  at.forEach((pos, b) => claimOwnership(owner, pos, blocks[b].keys.length, b))
  const ctx = { value, blocks, at, owner }
  let released = true
  while (released) {
    released = at.reduce((any, _, b) => releaseIfSplitting(ctx, b) || any, false)
  }
}

class PieceCollector {
  private readonly pieces: Piece[] = []
  private fresh: Descendant[] = []

  constructor(private readonly blocks: SourceBlock[]) {}

  takeBlocks(candidates: number[]): number | undefined {
    for (const b of candidates) {
      this.flushFresh()
      this.pieces.push({ block: b })
      if (this.blocks[b].keys.length > 0) return b
    }
    return undefined
  }

  addFresh(node: Descendant): void {
    this.fresh.push(node)
  }

  finish(): Piece[] {
    this.flushFresh()
    return this.pieces
  }

  private flushFresh(): void {
    if (this.fresh.length > 0) this.pieces.push({ nodes: this.fresh })
    this.fresh = []
  }
}

function startsAtOf(at: number[]): Map<number, number[]> {
  const startsAt = new Map<number, number[]>()
  at.forEach((pos, b) => {
    if (pos >= 0) startsAt.set(pos, [...(startsAt.get(pos) ?? []), b])
  })
  return startsAt
}

function piecesOf(value: Value, blocks: SourceBlock[], at: number[]): Piece[] {
  const startsAt = startsAtOf(at)
  const collector = new PieceCollector(blocks)
  const advance = (i: number): number => {
    const kept = collector.takeBlocks(startsAt.get(i) ?? [])
    if (kept !== undefined) return i + blocks[kept].keys.length
    if (i < value.length && !isEmptyParagraph(value[i])) collector.addFresh(value[i])
    return i + 1
  }
  let i = 0
  while (i <= value.length) i = advance(i)
  return collector.finish()
}

interface SerializeContext {
  text: string
  blocks: SourceBlock[]
  eol: string
  serialize: (nodes: Descendant[]) => string
}

function blockLead(piece: BlockPiece, prev: Piece | undefined, ctx: SerializeContext): string {
  const { text, blocks, eol } = ctx
  const block = blocks[piece.block]
  const adjacent = prev !== undefined && isBlockPiece(prev) && prev.block === piece.block - 1
  if (adjacent) return text.slice(blocks[piece.block - 1].end, block.start)
  if (!prev && piece.block === 0) return text.slice(0, block.start)
  return prev ? eol + eol : ''
}

function pieceText(piece: Piece, prev: Piece | undefined, ctx: SerializeContext): string {
  if (isBlockPiece(piece)) {
    const block = ctx.blocks[piece.block]
    return blockLead(piece, prev, ctx) + ctx.text.slice(block.start, block.end)
  }
  const serialized = ctx
    .serialize(piece.nodes)
    .replace(/\r?\n$/, '')
    .replace(/\r?\n/g, ctx.eol)
  return (prev ? ctx.eol + ctx.eol : '') + serialized
}

export function serializeOverSource(
  value: Value,
  source: MarkdownSource,
  serialize: (nodes: Descendant[]) => string,
  keys: ReturnType<typeof createNodeKeys>,
): string {
  const { text, blocks } = source
  const at = alignBlocks(value.map(keys.keyOf), blocks)
  releaseSplitLists(value, blocks, at)
  const pieces = piecesOf(value, blocks, at)
  const eol = text.includes('\r\n') ? '\r\n' : '\n'
  const ctx = { text, blocks, eol, serialize }
  const body = pieces.map((piece, index) => pieceText(piece, pieces[index - 1], ctx)).join('')
  const last = pieces.at(-1)
  const lastBlock = last && isBlockPiece(last) ? last : undefined
  if (lastBlock?.block === blocks.length - 1) return body + text.slice(blocks[lastBlock.block].end)
  return body === '' ? body : body + eol
}
