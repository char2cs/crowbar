import isEqual from 'fast-deep-equal'
import { immer } from 'zustand/middleware/immer'
import { createWithEqualityFn } from 'zustand/traditional'
import { createSelectors } from '@/lib/store/zustand-selectors'
import type { DocumentRef } from '@/lib/api/document/documents'
import { sameDocument } from '@/features/editor/documents/registry/document-ref'

interface JumpListEntry {
  bufferId: string
  doc: DocumentRef
  line: number
  column: number
  offset: number
  scrollTop: number
  scrollLeft: number
  timestamp: number
}

type NewEntry = Omit<JumpListEntry, 'timestamp'>

interface JumpListActions {
  pushEntry: (entry: NewEntry) => void
  goBack: (currentPosition?: NewEntry) => JumpListEntry | null
  goForward: () => JumpListEntry | null
  canGoBack: () => boolean
  canGoForward: () => boolean
  clear: () => void
  consumeNavigationTarget: (bufferId: string) => boolean
  retargetNavigation: (bufferId: string) => void
  clearNavigationTarget: () => void
}

interface JumpListState {
  entries: JumpListEntry[]
  currentIndex: number
  maxEntries: number
  navigationTargetBufferId: string | null
  actions: JumpListActions
}

const DEFAULT_MAX_ENTRIES = 100
const DUPLICATE_LINE_THRESHOLD = 5
const NO_POSITION = -1

type Recipe = (state: JumpListState) => void
type Mutate = (recipe: Recipe) => void

function trimToMax(state: JumpListState): void {
  if (state.entries.length > state.maxEntries) state.entries.shift()
}

function replacesLast(last: JumpListEntry, next: JumpListEntry): boolean {
  const isSameFile = sameDocument(last.doc, next.doc)
  const isNearbyLine = Math.abs(last.line - next.line) <= DUPLICATE_LINE_THRESHOLD
  return isSameFile && isNearbyLine
}

function recordEntry(state: JumpListState, entry: NewEntry): void {
  const newEntry: JumpListEntry = { ...entry, timestamp: Date.now() }
  const behindHead = state.currentIndex >= 0 && state.currentIndex < state.entries.length - 1
  if (behindHead) state.entries = state.entries.slice(0, state.currentIndex + 1)
  state.currentIndex = NO_POSITION
  const lastEntry = state.entries[state.entries.length - 1]
  if (lastEntry && replacesLast(lastEntry, newEntry)) {
    state.entries[state.entries.length - 1] = newEntry
    return
  }
  state.entries.push(newEntry)
  trimToMax(state)
}

function appendCurrent(state: JumpListState, position: NewEntry): void {
  state.entries.push({ ...position, timestamp: Date.now() })
  trimToMax(state)
}

function focusEntry(state: JumpListState, index: number, bufferId: string): void {
  state.currentIndex = index
  state.navigationTargetBufferId = bufferId
}

function resetList(state: JumpListState): void {
  state.entries = []
  state.currentIndex = NO_POSITION
  state.navigationTargetBufferId = null
}

function setTarget(state: JumpListState, bufferId: string | null): void {
  state.navigationTargetBufferId = bufferId
}

class JumpListNavigator implements JumpListActions {
  constructor(
    private readonly set: Mutate,
    private readonly get: () => JumpListState,
  ) {}

  readonly pushEntry = (entry: NewEntry): void => this.set((state) => recordEntry(state, entry))

  readonly goBack = (currentPosition?: NewEntry): JumpListEntry | null => {
    if (this.get().entries.length === 0) return null
    const index = this.previousIndex(currentPosition)
    return index < 0 ? null : this.visit(index)
  }

  readonly goForward = (): JumpListEntry | null => {
    const { currentIndex, entries } = this.get()
    if (currentIndex === NO_POSITION || currentIndex >= entries.length - 1) return null
    return this.visit(currentIndex + 1)
  }

  readonly canGoBack = (): boolean => {
    const { currentIndex, entries } = this.get()
    if (entries.length === 0) return false
    return currentIndex === NO_POSITION || currentIndex > 0
  }

  readonly canGoForward = (): boolean => {
    const { currentIndex, entries } = this.get()
    return currentIndex !== NO_POSITION && currentIndex < entries.length - 1
  }

  readonly clear = (): void => this.set(resetList)

  readonly consumeNavigationTarget = (bufferId: string): boolean => {
    if (this.get().navigationTargetBufferId !== bufferId) return false
    this.set((state) => setTarget(state, null))
    return true
  }

  readonly retargetNavigation = (bufferId: string): void => {
    if (this.get().navigationTargetBufferId === null) return
    this.set((state) => setTarget(state, bufferId))
  }

  readonly clearNavigationTarget = (): void => {
    if (this.get().navigationTargetBufferId === null) return
    this.set((state) => setTarget(state, null))
  }

  private visit(index: number): JumpListEntry | null {
    const entry = this.get().entries[index]
    if (!entry) return null
    this.set((s) => focusEntry(s, index, entry.bufferId))
    return entry
  }

  private previousIndex(currentPosition?: NewEntry): number {
    const { currentIndex } = this.get()
    if (currentIndex !== NO_POSITION) return currentIndex > 0 ? currentIndex - 1 : NO_POSITION
    if (currentPosition) this.set((s) => appendCurrent(s, currentPosition))
    return this.get().entries.length - 2
  }
}

export const useJumpListStore = createSelectors(
  createWithEqualityFn<JumpListState>()(
    immer((set, get) => ({
      entries: [],
      currentIndex: NO_POSITION,
      maxEntries: DEFAULT_MAX_ENTRIES,
      navigationTargetBufferId: null,
      actions: new JumpListNavigator(set, get),
    })),
    isEqual,
  ),
)
