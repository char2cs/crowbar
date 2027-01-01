import type { CodeViewHandle } from '@pierre/diffs/react'
import type { ListedFile } from '@/listing/listed-file'
import { toAnnotationSide } from '@/review/annotation/thread-annotation'
import { annotationsOf } from '@/review/piece/piece-annotations'
import { PieceList } from '@/review/piece/piece-list'
import type { PiecePlace } from '@/review/piece/piece-place'
import type { ReviewPiece } from '@/review/piece/review-piece'
import { placeholderDiff } from '@/review/placeholder/placeholder-diff'
import type { ScrollPlace } from '@/review/scroll/scroll-place'
import type { ReviewThread } from '@/review/thread/review-thread'
import { PieceLoader } from './load/piece-loader'
import { pieceItem, showsDiff, type PieceItem } from './piece-item'
import { feedRange, MOST_FED, rangeFrom, type FeedRange } from './plan/feed-range'
import type { PatchState } from './plan/patch-state'
import { planWindow } from './plan/patch-window'
import type { PatchWindowInputs } from './plan/patch-window-inputs'
import { visibleBand } from './plan/visible-band'

type Handle = CodeViewHandle<ReviewThread, undefined>

type Viewer = NonNullable<ReturnType<Handle['getInstance']>>

type JumpTarget = Exclude<Parameters<Handle['scrollTo']>[0], { type: 'position' }>

interface PatchWindowEvents {
  onStates(states: Record<string, PatchState>): void
  onMeasured(file: ListedFile): void
  onPlace(place: ScrollPlace): void
}

const LOADING: PatchState = 'loading'

const NOTHING: PatchWindowInputs = {
  scope: { wsId: '' },
  active: false,
  list: new PieceList([]),
  complete: false,
  annotationsByPath: new Map(),
}

function topOf(id: string) {
  return { type: 'item', id, align: 'start' } as const
}

export class ReviewPatchWindow {
  handle: Handle | null = null
  private inputs = NOTHING
  private range: FeedRange = { from: 0, to: 0 }
  private ids: string[] = []
  private wanted: PiecePlace | null = null
  private jumpedTo: string | null = null
  private approached: string | null = null
  private version = 0
  private readonly states = new Map<string, PatchState>()
  private readonly loader = new PieceLoader({
    loaded: (id) => this.loaded(id),
    failed: (id) => this.failed(id),
    measured: (file) => this.events.onMeasured(file),
    freed: () => this.load(),
  })

  constructor(
    private readonly events: PatchWindowEvents,
    private left: ScrollPlace | undefined,
  ) {}

  update(inputs: PatchWindowInputs): void {
    const { list } = inputs
    const from = this.range.from + this.shiftIn(list)
    this.inputs = inputs
    this.loader.follow(list)
    this.feed(rangeFrom(from, list.pieces.length))
    this.comeBack()
    this.pursue()
    this.load()
  }

  scrolled(): void {
    const viewer = this.handle?.getInstance()
    if (!viewer || !this.isShown()) return
    this.jumpedTo = null
    const { from } = this.range
    const { first, last } = visibleBand(viewer, this.ids)
    const id = this.ids[first]
    this.events.onPlace({ id, offset: (viewer.getTopForItem(id) ?? 0) - viewer.getScrollTop() })
    const visible = { first: from + first, last: from + last }
    const next = feedRange(this.range, visible, this.inputs.list.pieces.length)
    if (next !== this.range) this.feed(next)
    this.load()
  }

  refresh(): void {
    this.loader.expireWhole()
    this.load()
  }

  retry(id: string): void {
    this.setState(id, LOADING)
    this.loader.expire(id)
    this.load()
  }

  reveal(place: PiecePlace): void {
    this.wanted = place
    this.approached = null
    this.pursue()
    this.load()
  }

  dispose(): void {
    this.wanted = null
    this.inputs = NOTHING
    this.loader.clear()
  }

  private isShown(): boolean {
    return this.inputs.active && this.ids.length > 0
  }

  private load(): void {
    const viewer = this.handle?.getInstance()
    if (!viewer || !this.isShown()) return
    const { list, scope } = this.inputs
    const plan = planWindow({
      visible: this.visibleIn(viewer),
      total: this.ids.length,
      materialized: this.loader.ids(),
      paths: this.ids,
      linesOf: (id) => this.linesOf(id),
      isViewed: (id) => list.get(id)?.viewed === true,
    })
    plan.evict.forEach((id) => this.evict(id))
    this.announce(plan.fetch)
    const missing = plan.fetch.map((id) => list.get(id)).filter((piece) => piece !== undefined)
    this.loader.load(scope, missing)
  }

  private announce(waiting: readonly string[]): void {
    const awaited = new Set([...waiting, ...this.loader.ids()])
    const loading = [...this.states.keys()].filter((id) => this.states.get(id) === LOADING)
    loading.filter((id) => !awaited.has(id)).forEach((id) => this.setState(id, undefined))
    waiting.forEach((id) => this.setState(id, LOADING))
  }

  private visibleIn(viewer: Viewer): ReturnType<typeof visibleBand> {
    const at = this.jumpedTo === null ? -1 : this.ids.indexOf(this.jumpedTo)
    return at < 0 ? visibleBand(viewer, this.ids) : { first: at, last: at }
  }

  private shiftIn(next: PieceList): number {
    const viewer = this.handle?.getInstance()
    if (!viewer || this.ids.length === 0) return 0
    const { first } = this.visibleIn(viewer)
    const at = next.indexOf(this.ids[first])
    return at === undefined ? 0 : at - (this.range.from + first)
  }

  private feed(range: FeedRange): void {
    const viewer = this.handle?.getInstance()
    this.range = range
    const pieces = this.inputs.list.pieces.slice(range.from, range.to)
    this.ids = pieces.map((piece) => piece.id)
    viewer?.setItems(pieces.map((piece) => this.itemOf(piece)))
    viewer?.render(true)
  }

  private itemOf(piece: ReviewPiece): PieceItem {
    const { list, annotationsByPath } = this.inputs
    const { id, viewed: collapsed } = piece
    const shown = this.handle?.getItem(id)
    const fileDiff = this.loader.diffOf(id) ?? placeholderDiff(piece)
    const annotations = annotationsOf(piece, list, annotationsByPath)
    const replaced = shown !== undefined && !showsDiff(shown, fileDiff)
    if (replaced) this.dropSelectionIn(id)
    return pieceItem(shown, { id, fileDiff, annotations, collapsed }, ++this.version)
  }

  private dropSelectionIn(id: string): void {
    if (this.handle?.getSelectedLines()?.id === id) this.handle.clearSelectedLines()
  }

  private show(id: string): void {
    const piece = this.inputs.list.get(id)
    const shown = this.handle?.getItem(id)
    if (!piece || !shown) return
    const next = this.itemOf(piece)
    if (next !== shown) this.handle?.updateItem(next)
  }

  private linesOf(id: string): number {
    const item = this.handle?.getItem(id)
    return item?.type === 'diff' ? item.fileDiff.unifiedLineCount : 0
  }

  private loaded(id: string): void {
    this.setState(id, undefined)
    this.show(id)
    this.pursue()
  }

  private failed(id: string): void {
    this.setState(id, 'failed')
    if (this.wanted && this.inputs.list.at(this.wanted)?.id === id) this.wanted = null
  }

  private evict(id: string): void {
    this.loader.drop(id)
    if (this.approached === id) this.approached = null
    this.setState(id, undefined)
    this.show(id)
  }

  private comeBack(): void {
    const { left } = this
    if (!left || this.ids.length === 0) return
    this.left = undefined
    if (!this.inputs.list.get(left.id)) return
    this.bringIn(left.id)
    this.scrollTo({ ...topOf(left.id), offset: left.offset })
  }

  private pursue(): void {
    const { wanted } = this
    const { list, complete } = this.inputs
    if (!wanted) return
    const piece = list.at(wanted)
    if (piece) return this.goTo(piece, wanted)
    if (complete) this.wanted = null
  }

  private goTo(piece: ReviewPiece, { line }: PiecePlace): void {
    const { id } = piece
    this.bringIn(id)
    if (!line || piece.viewed) return this.arrive(topOf(id))
    if (!this.loader.isReady(id)) return this.approach(piece)
    const side = toAnnotationSide(line.side)
    this.arrive({ type: 'line', id, lineNumber: line.number, side, align: 'center' })
  }

  private bringIn(id: string): void {
    const { list } = this.inputs
    const index = list.indexOf(id) ?? 0
    const isFed = index >= this.range.from && index < this.range.to
    if (!isFed) this.feed(rangeFrom(index - MOST_FED / 2, list.pieces.length))
  }

  private approach(piece: ReviewPiece): void {
    if (this.approached === piece.id) return
    this.approached = piece.id
    if (this.states.get(piece.id) === 'failed') this.loader.expire(piece.id)
    this.setState(piece.id, LOADING)
    this.scrollTo(topOf(piece.id))
  }

  private arrive(target: JumpTarget): void {
    this.wanted = null
    this.scrollTo(target)
  }

  private scrollTo(target: JumpTarget): void {
    this.jumpedTo = target.id
    this.handle?.scrollTo(target)
    this.handle?.getInstance()?.render(true)
  }

  private setState(id: string, state: PatchState | undefined): void {
    if (this.states.get(id) === state) return
    this.states.delete(id)
    if (state) this.states.set(id, state)
    this.events.onStates(Object.fromEntries(this.states))
  }
}
