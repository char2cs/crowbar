import { create } from 'zustand'
import { EDITOR_CONSTANTS } from '@/features/editor/lib/constants'
import type { Position } from '@/features/editor/types/position'
import type { Range } from '@/features/editor/types/range'
import { createSelectors } from '@/lib/store/zustand-selectors'

interface EditorViewState {
  cursor: Position
  selection?: Range
  scrollTop: number
  scrollLeft: number
}

type ViewStates = ReadonlyMap<string, EditorViewState>

function withViewState(cache: ViewStates, key: string, state: EditorViewState): ViewStates {
  const next = new Map(cache)
  if (!next.has(key) && next.size >= EDITOR_CONSTANTS.MAX_POSITION_CACHE_SIZE) {
    const oldest = next.keys().next().value
    if (oldest !== undefined) next.delete(oldest)
  }
  return next.set(key, state)
}

function findViewState(cache: ViewStates, key: string): EditorViewState | null {
  const exact = cache.get(key)
  if (exact) return exact
  const separator = key.lastIndexOf(':')
  if (separator >= 0) return cache.get(key.slice(separator + 1)) ?? null
  for (const [cachedKey, state] of cache) {
    if (cachedKey.endsWith(`:${key}`)) return state
  }
  return null
}

function positionsEqual(a: Position, b: Position): boolean {
  return a.line === b.line && a.column === b.column && a.offset === b.offset
}

function rangesEqual(a?: Range, b?: Range): boolean {
  if (a === b) return true
  if (!a || !b) return false
  return positionsEqual(a.start, b.start) && positionsEqual(a.end, b.end)
}

interface EditorState {
  cursorPosition: Position
  selection?: Range
  activeEditorViewKey: string | null
  viewStates: ViewStates
  actions: EditorStateActions
}

type SetState = (partial: Partial<EditorState>) => void

class EditorStateActions {
  constructor(
    private readonly set: SetState,
    private readonly get: () => EditorState,
  ) {}

  readonly setCursorAndSelection = (position: Position, selection?: Range): void => {
    const current = this.get()
    const key = current.activeEditorViewKey
    const moved =
      !positionsEqual(current.cursorPosition, position) ||
      !rangesEqual(current.selection, selection)
    const cached = key ? current.viewStates.get(key) : undefined
    const stale = !!key && !holdsCursor(cached, position, selection)
    if (!moved && !stale) return
    const next: Partial<EditorState> = moved ? { cursorPosition: position, selection } : {}
    if (stale) {
      next.viewStates = withViewState(
        current.viewStates,
        key,
        withCursor(cached, position, selection),
      )
    }
    this.set(next)
  }

  readonly setActiveEditorViewKey = (activeEditorViewKey: string | null): void => {
    if (this.get().activeEditorViewKey !== activeEditorViewKey) this.set({ activeEditorViewKey })
  }

  readonly getCachedPosition = (viewKey: string): Position | null => {
    const cached = findViewState(this.get().viewStates, viewKey)
    return cached ? { ...cached.cursor } : null
  }

  readonly getCachedViewState = (viewKey: string): EditorViewState | null =>
    findViewState(this.get().viewStates, viewKey)

  readonly cacheViewStateForBuffer = (viewKey: string, state: EditorViewState): void =>
    this.set({ viewStates: withViewState(this.get().viewStates, viewKey, state) })

  readonly clearPositionCache = (viewKey?: string): void => {
    const next = new Map(viewKey ? this.get().viewStates : [])
    if (viewKey) next.delete(viewKey)
    this.set({ viewStates: next })
  }
}

function holdsCursor(
  cached: EditorViewState | undefined,
  cursor: Position,
  selection?: Range,
): boolean {
  return (
    !!cached && positionsEqual(cached.cursor, cursor) && rangesEqual(cached.selection, selection)
  )
}

function withCursor(
  cached: EditorViewState | undefined,
  cursor: Position,
  selection?: Range,
): EditorViewState {
  return {
    cursor,
    selection,
    scrollTop: cached?.scrollTop ?? 0,
    scrollLeft: cached?.scrollLeft ?? 0,
  }
}

export const useEditorStateStore = createSelectors(
  create<EditorState>()((set, get) => ({
    cursorPosition: { line: 0, column: 0, offset: 0 },
    selection: undefined,
    activeEditorViewKey: null,
    viewStates: new Map(),
    actions: new EditorStateActions(set, get),
  })),
)
