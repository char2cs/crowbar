import { create } from 'zustand'
import { EDITOR_CONSTANTS } from '@/features/editor/config/constants'
import type { Position } from '@/features/editor/types/position'
import type { Range } from '@/features/editor/types/range'
import { createSelectors } from '@/lib/store/zustand-selectors'

interface EditorViewState {
  cursor: Position
  selection?: Range
  scrollTop: number
  scrollLeft: number
}

const viewStateCache = new Map<string, EditorViewState>()

function cacheViewState(key: string, state: EditorViewState): void {
  if (!viewStateCache.has(key) && viewStateCache.size >= EDITOR_CONSTANTS.MAX_POSITION_CACHE_SIZE) {
    const oldest = viewStateCache.keys().next().value
    if (oldest !== undefined) viewStateCache.delete(oldest)
  }
  viewStateCache.set(key, state)
}

function cachedViewState(key: string): EditorViewState | null {
  const exact = viewStateCache.get(key)
  if (exact) return exact
  const separator = key.lastIndexOf(':')
  if (separator >= 0) return viewStateCache.get(key.slice(separator + 1)) ?? null
  for (const [cachedKey, state] of viewStateCache) {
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
    if (current.activeEditorViewKey) {
      cacheViewState(
        current.activeEditorViewKey,
        withCursor(current.activeEditorViewKey, position, selection),
      )
    }
    const cursorChanged = !positionsEqual(current.cursorPosition, position)
    const selectionChanged = !rangesEqual(current.selection, selection)
    if (cursorChanged || selectionChanged) this.set({ cursorPosition: position, selection })
  }

  readonly setActiveEditorViewKey = (activeEditorViewKey: string | null): void => {
    if (this.get().activeEditorViewKey !== activeEditorViewKey) this.set({ activeEditorViewKey })
  }

  readonly getCachedPosition = (viewKey: string): Position | null => {
    const cached = cachedViewState(viewKey)
    return cached ? { ...cached.cursor } : null
  }

  readonly getCachedViewState = (viewKey: string): EditorViewState | null =>
    cachedViewState(viewKey)

  readonly cacheViewStateForBuffer = (viewKey: string, state: EditorViewState): void =>
    cacheViewState(viewKey, state)

  readonly clearPositionCache = (viewKey?: string): void => {
    if (!viewKey) {
      viewStateCache.clear()
      return
    }
    viewStateCache.delete(viewKey)
  }
}

function withCursor(viewKey: string, cursor: Position, selection?: Range): EditorViewState {
  const cached = viewStateCache.get(viewKey)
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
    actions: new EditorStateActions(set, get),
  })),
)
