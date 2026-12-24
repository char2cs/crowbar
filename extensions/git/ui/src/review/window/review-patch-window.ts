import type { FileDiffMetadata } from '@pierre/diffs'
import type { CodeViewHandle } from '@pierre/diffs/react'
import { getReviewPatch } from '@/review/gitcall/review-window-api'
import { PATCH_LINE_CAP, planWindow } from '@/review/window/plan/patch-window'
import { parseSingleFilePatch, patchCacheKey } from './review-placeholder'
import type { ReviewThread } from '@/review/thread/review-thread'
import type { PatchState } from '@/review/window/plan/patch-state'
import type { PatchWindowInputs } from '@/review/window/plan/patch-window-inputs'
import { toAnnotationSide } from '@/review/annotation/thread-annotation'
import { visibleBand } from '@/review/window/plan/visible-band'

type Handle = CodeViewHandle<ReviewThread, undefined>

type ScrollTarget = Parameters<Handle['scrollTo']>[0]

const LOADING = 'loading'
const READY = 'ready'
const FAILED = 'failed'
const DIFF_ITEM = 'diff'

type FetchedPatch = Awaited<ReturnType<typeof getReviewPatch>>

interface HeldPatch {
  token: number
  state: typeof LOADING | typeof READY | typeof FAILED
}

export class ReviewPatchWindow {
  handle: Handle | null = null
  private readonly held = new Map<string, HeldPatch>()
  private readonly published = new Map<string, FileDiffMetadata>()
  private readonly states = new Map<string, PatchState>()
  private readonly uncapped = new Set<string>()
  private collapsed: ReadonlySet<string> = new Set()
  private token = 0
  private version = 0

  constructor(
    public inputs: PatchWindowInputs,
    private readonly onStates: (states: Record<string, PatchState>) => void,
  ) {}

  runWindow(): void {
    const viewer = this.handle?.getInstance()
    const { active, paths, lineCounts, viewedPaths } = this.inputs
    const idle = !active || viewer == null
    if (idle || paths.length === 0) return
    const plan = planWindow({
      visible: visibleBand(viewer, paths),
      total: paths.length,
      materialized: [...this.held.keys()],
      paths,
      lineCounts,
      viewed: viewedPaths,
    })
    plan.evict.forEach((path) => this.evict(path))
    plan.fetch.forEach((path) => void this.materialize(path))
  }

  expandTruncated(path: string): void {
    this.uncapped.add(path)
    this.setState(path, LOADING)
    void this.materialize(path)
  }

  retry(path: string): void {
    this.setState(path, LOADING)
    void this.materialize(path)
  }

  revealLine(path: string, lineNumber: number, side: ReviewThread['side']): Promise<void> {
    const target = { type: 'line', id: path, lineNumber, side: toAnnotationSide(side) } as const
    return this.reveal(path, { ...target, align: 'center' })
  }

  revealFile(path: string): Promise<void> {
    return this.reveal(path, { type: 'item', id: path, align: 'start' })
  }

  reset(): void {
    this.held.clear()
    this.published.clear()
    this.uncapped.clear()
    if (this.states.size === 0) return
    this.states.clear()
    this.onStates({})
  }

  dispose(): void {
    this.held.clear()
  }

  refreshReady(): void {
    for (const [path, held] of this.held) {
      if (held.state === READY) void this.materialize(path)
    }
  }

  syncPlaceholders(): void {
    for (const [path, placeholder] of this.inputs.placeholders) {
      if (this.held.get(path)?.state === READY) continue
      const current = this.handle?.getItem(path)
      if (current?.type !== DIFF_ITEM || sameShape(current.fileDiff, placeholder)) continue
      this.publish(path, placeholder)
    }
  }

  syncAnnotations(): void {
    for (const path of this.inputs.paths) {
      const current = this.handle?.getItem(path)
      if (current?.type !== DIFF_ITEM) continue
      const next = this.inputs.annotationsByPath.get(path)
      if (sameAnnotations(current.annotations, next)) continue
      this.handle?.updateItem({ ...current, annotations: next, version: ++this.version })
    }
  }

  syncCollapsed(): void {
    const previous = this.collapsed
    const viewed = this.inputs.viewedPaths
    this.collapsed = viewed
    for (const path of [...previous, ...viewed]) {
      const collapsed = viewed.has(path)
      const current = this.handle?.getItem(path)
      if (previous.has(path) === collapsed || current?.type !== DIFF_ITEM) continue
      this.handle?.updateItem({ ...current, collapsed, version: ++this.version })
    }
  }

  private publish(path: string, fileDiff: FileDiffMetadata): void {
    if (this.handle?.getSelectedLines()?.id === path) this.handle.clearSelectedLines()
    this.published.set(path, fileDiff)
    this.handle?.updateItem({
      id: path,
      type: DIFF_ITEM,
      fileDiff,
      annotations: this.inputs.annotationsByPath.get(path),
      collapsed: this.inputs.viewedPaths.has(path),
      version: ++this.version,
    })
  }

  private setState(path: string, state: PatchState | undefined): void {
    if (this.states.get(path) === state) return
    this.record(path, state)
    this.onStates(Object.fromEntries(this.states))
    const current = this.published.get(path) ?? this.inputs.placeholders.get(path)
    if (current != null) this.publish(path, current)
  }

  private record(path: string, state: PatchState | undefined): void {
    if (state === undefined) {
      this.states.delete(path)
      return
    }
    this.states.set(path, state)
  }

  private evict(path: string): void {
    this.held.delete(path)
    const placeholder = this.inputs.placeholders.get(path)
    if (placeholder != null) this.publish(path, placeholder)
    this.setState(path, undefined)
  }

  private async materialize(path: string): Promise<void> {
    if (this.inputs.viewedPaths.has(path)) return
    try {
      await this.load(path)
    } finally {
      this.runWindow()
    }
  }

  private async load(path: string): Promise<void> {
    const maxLines = this.uncapped.has(path) ? 0 : PATCH_LINE_CAP
    const token = ++this.token
    this.held.set(path, { token, state: LOADING })
    try {
      const { scope } = this.inputs
      const fetched = await getReviewPatch(scope, path, maxLines, this.previousName(path))
      if (this.held.get(path)?.token !== token) return
      this.settle(path, token, fetched)
    } catch {
      if (this.held.get(path)?.token !== token) return
      this.held.set(path, { token, state: FAILED })
      this.setState(path, FAILED)
    }
  }

  private settle(path: string, token: number, { patch, truncated, whole }: FetchedPatch): void {
    if (this.inputs.viewedPaths.has(path)) return this.evict(path)
    const { wsId, commit } = this.inputs.scope
    const fileDiff = parseSingleFilePatch(patch, patchCacheKey(wsId, commit, path, patch))
    const truncatedState = truncated ? 'truncated' : undefined
    if (fileDiff == null) {
      this.held.set(path, { token, state: FAILED })
      return this.setState(path, truncatedState ?? FAILED)
    }
    this.held.set(path, { token, state: READY })
    this.publish(path, {
      ...fileDiff,
      name: path,
      prevName: this.previousName(path),
      isPartial: !whole,
    })
    this.setState(path, truncatedState)
  }

  private previousName(path: string): string | undefined {
    return this.inputs.placeholders.get(path)?.prevName
  }

  private async reveal(path: string, target: ScrollTarget): Promise<void> {
    if (this.inputs.viewedPaths.has(path)) {
      this.handle?.scrollTo({ type: 'item', id: path, align: 'start' })
      return
    }
    if (this.held.get(path)?.state !== READY) {
      this.setState(path, LOADING)
      await this.load(path)
    }
    this.handle?.getInstance()?.render(true)
    this.handle?.scrollTo(target)
  }
}

function sameShape(current: FileDiffMetadata, next: FileDiffMetadata): boolean {
  return (
    current.unifiedLineCount === next.unifiedLineCount &&
    current.splitLineCount === next.splitLineCount
  )
}

function sameAnnotations(
  a: readonly { side: string; lineNumber: number; metadata: unknown }[] | undefined,
  b: readonly { side: string; lineNumber: number; metadata: unknown }[] | undefined,
): boolean {
  if (a === b) return true
  if (a == null || b == null) return (a?.length ?? 0) === (b?.length ?? 0)
  if (a.length !== b.length) return false
  return a.every((annotation, index) => {
    const other = b[index]
    const same = annotation.side === other.side && annotation.lineNumber === other.lineNumber
    return same && annotation.metadata === other.metadata
  })
}
