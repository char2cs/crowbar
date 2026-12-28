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
  freed(): void
}

interface HeldPiece {
  piece: ReviewPiece
  loading: boolean
  outdated: boolean
  diff?: FileDiffMetadata
  cacheKey?: string
}

type Loaded = Awaited<ReturnType<typeof loadPiece>> | null

const MOST_AT_ONCE = 4

function cacheKeyOf({ wsId, commit = '' }: DiffScope, id: string, text: string): string {
  return `${wsId}:${commit}:${id}:${textHash(text)}`
}

export class PieceLoader {
  private readonly held = new Map<string, HeldPiece>()
  private running = 0

  constructor(private readonly events: LoaderEvents) {}

  ids(): string[] {
    return [...this.held.keys()]
  }

  diffOf(id: string): FileDiffMetadata | undefined {
    return this.held.get(id)?.diff
  }

  isReady(id: string): boolean {
    const held = this.held.get(id)
    if (!held?.diff) return false
    return !held.loading && !held.outdated
  }

  drop(id: string): void {
    this.held.delete(id)
  }

  clear(): void {
    this.held.clear()
  }

  load(scope: DiffScope, missing: readonly ReviewPiece[]): void {
    const again = [...this.held.values()].filter((held) => held.outdated && !held.loading)
    const due = [...missing, ...again.map((held) => held.piece)]
    due.slice(0, MOST_AT_ONCE - this.running).forEach((piece) => void this.read(scope, piece))
  }

  expire(id: string): void {
    const held = this.held.get(id)
    if (held) held.outdated = true
  }

  expireWhole(): void {
    for (const held of this.held.values()) {
      held.outdated ||= !held.piece.part
    }
  }

  follow(list: PieceList): void {
    for (const held of [...this.held.values()]) {
      this.followPiece(held, list.get(held.piece.id))
    }
  }

  private followPiece(held: HeldPiece, piece: ReviewPiece | undefined): void {
    if (!piece || piece.viewed) return this.drop(held.piece.id)
    if (piece.file !== held.piece.file) this.renew(held, piece)
  }

  private renew(held: HeldPiece, piece: ReviewPiece): void {
    const isCut = Boolean(piece.part ?? held.piece.part)
    const isMoved = piece.file.oldPath !== held.piece.file.oldPath
    held.piece = piece
    if (isCut || isMoved) this.held.set(piece.id, { ...held, loading: false, outdated: true })
  }

  private async read(scope: DiffScope, piece: ReviewPiece): Promise<void> {
    const { diff, cacheKey } = this.held.get(piece.id) ?? {}
    const held: HeldPiece = { piece, diff, cacheKey, loading: true, outdated: false }
    this.held.set(piece.id, held)
    this.running++
    const loaded: Loaded = await loadPiece(scope, piece).catch(() => null)
    this.running--
    held.loading = false
    if (this.held.get(piece.id) === held) this.settle(scope, held, loaded)
    this.events.freed()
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
