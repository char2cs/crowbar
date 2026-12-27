import type { FileDiffMetadata } from '@pierre/diffs'
import type { DiffScope } from '@/listing/diff-scope'
import type { ListedFile } from '@/listing/listed-file'
import type { PieceList } from '@/review/piece/piece-list'
import type { ReviewPiece } from '@/review/piece/review-piece'
import { loadPiece } from './load-piece'
import { parsePiece } from './parse-piece'
import { textHash } from './text-hash'

interface LoaderEvents {
  loaded(id: string): void
  failed(id: string): void
  measured(file: ListedFile): void
}

interface HeldPiece {
  piece: ReviewPiece
  loading: boolean
  outdated: boolean
  diff?: FileDiffMetadata
  cacheKey?: string
}

type Loaded = Awaited<ReturnType<typeof loadPiece>> | null

function cacheKeyOf({ wsId, commit = '' }: DiffScope, id: string, text: string): string {
  return `${wsId}:${commit}:${id}:${textHash(text)}`
}

export class PieceLoader {
  private readonly held = new Map<string, HeldPiece>()

  constructor(private readonly events: LoaderEvents) {}

  ids(): string[] {
    return [...this.held.keys()]
  }

  diffOf(id: string): FileDiffMetadata | undefined {
    return this.held.get(id)?.diff
  }

  isReady(id: string): boolean {
    const held = this.held.get(id)
    return held?.diff !== undefined && !held.loading
  }

  drop(id: string): void {
    this.held.delete(id)
  }

  clear(): void {
    this.held.clear()
  }

  ensure(scope: DiffScope, piece: ReviewPiece): void {
    if (!this.held.has(piece.id)) void this.load(scope, piece)
  }

  async load(scope: DiffScope, piece: ReviewPiece): Promise<void> {
    const { diff, cacheKey } = this.held.get(piece.id) ?? {}
    const held: HeldPiece = { piece, diff, cacheKey, loading: true, outdated: false }
    this.held.set(piece.id, held)
    const loaded: Loaded = await loadPiece(scope, piece).catch(() => null)
    if (this.held.get(piece.id) !== held) return
    held.loading = false
    this.settle(scope, held, loaded)
    if (held.outdated) await this.load(scope, held.piece)
  }

  refreshWhole(scope: DiffScope): void {
    for (const held of [...this.held.values()]) {
      if (!held.piece.part) this.refresh(scope, held)
    }
  }

  follow(scope: DiffScope, list: PieceList): void {
    for (const held of [...this.held.values()]) {
      this.followPiece(scope, held, list.get(held.piece.id))
    }
  }

  private followPiece(scope: DiffScope, held: HeldPiece, piece: ReviewPiece | undefined): void {
    if (!piece || piece.viewed) return this.drop(held.piece.id)
    if (piece.file !== held.piece.file) this.renew(scope, held, piece)
  }

  private refresh(scope: DiffScope, held: HeldPiece): void {
    held.outdated = held.loading
    if (!held.loading) void this.load(scope, held.piece)
  }

  private renew(scope: DiffScope, held: HeldPiece, piece: ReviewPiece): void {
    const isCut = Boolean(piece.part ?? held.piece.part)
    const isMoved = piece.file.oldPath !== held.piece.file.oldPath
    held.piece = piece
    if (isCut || isMoved) void this.load(scope, piece)
  }

  private settle(scope: DiffScope, held: HeldPiece, loaded: Loaded): void {
    const { id } = held.piece
    if (loaded && 'measured' in loaded) return this.events.measured(loaded.measured)
    const readable = loaded !== null && this.keep(held, cacheKeyOf(scope, id, loaded.text), loaded)
    if (!readable) return this.events.failed(id)
    this.events.loaded(id)
  }

  private keep(
    held: HeldPiece,
    cacheKey: string,
    patch: { text: string; whole: boolean },
  ): boolean {
    if (held.cacheKey === cacheKey) return true
    const diff = parsePiece(held.piece, { ...patch, cacheKey })
    if (!diff) return false
    held.diff = diff
    held.cacheKey = cacheKey
    return true
  }
}
