import { createStore, type StoreApi } from 'zustand'
import { immer } from 'zustand/middleware/immer'
import type { WindowPaneState } from './window-pane-state'
import { createPaneSlice } from './slices/pane-slice'
import { createBufferSlice } from './slices/buffer-slice'
import { saveWorkspaceLayout } from '@/lib/persistence/layout/workspace-layout'
import { toPersistedBuffers } from '@/features/panes/lib/layout/persisted-layout'
import { viewIntegrityViolations } from '@/features/panes/lib/view/view-integrity'

const PERSIST_DEBOUNCE_MS = 300
const LAYOUT_KEYS = [
  'panes',
  'views',
  'viewOrder',
  'stage',
  'bottomLayout',
  'activeViewId',
  'activePaneId',
  'activeViewByProject',
] as const
const PERSISTED_KEYS = [...LAYOUT_KEYS, 'mostRecentActivePaneIds', 'buffers'] as const

export type WindowPaneStore = StoreApi<WindowPaneState>

function changedIn(
  state: WindowPaneState,
  prev: WindowPaneState,
  keys: readonly (keyof WindowPaneState)[],
): boolean {
  return keys.some((key) => state[key] !== prev[key])
}

function guardViewIntegrity(store: WindowPaneStore): void {
  store.subscribe((state, prev) => {
    if (!changedIn(state, prev, LAYOUT_KEYS)) return
    const violations = viewIntegrityViolations(state)
    if (violations.length === 0) return
    if (import.meta.env.MODE === 'test') throw new Error(`view integrity: ${violations.join('; ')}`)
    console.error('view integrity violated:', violations)
  })
}

function saveLayout(current: WindowPaneState): void {
  saveWorkspaceLayout({
    workspaceId: '',
    panes: current.panes,
    views: current.views,
    viewOrder: current.viewOrder,
    activeViewId: current.activeViewId,
    activeViewByProject: current.activeViewByProject,
    stage: current.stage,
    bottomLayout: current.bottomLayout,
    activePaneId: current.activePaneId,
    mostRecentActivePaneIds: current.mostRecentActivePaneIds,
    buffers: toPersistedBuffers(current.buffers),
    updatedAt: Date.now(),
  }).catch((err: unknown) => console.error('Saving the window layout failed:', err))
}

class LayoutPersister {
  private readonly store: WindowPaneStore
  private timer: ReturnType<typeof setTimeout> | undefined

  constructor(store: WindowPaneStore) {
    this.store = store
  }

  schedule(): void {
    if (this.timer !== undefined) clearTimeout(this.timer)
    this.timer = setTimeout(() => this.flush(), PERSIST_DEBOUNCE_MS)
  }

  private flush(): void {
    this.timer = undefined
    saveLayout(this.store.getState())
  }
}

function persistLayout(store: WindowPaneStore): void {
  const persister = new LayoutPersister(store)
  store.subscribe((state, prev) => {
    if (changedIn(state, prev, PERSISTED_KEYS)) persister.schedule()
  })
}

function createWindowPaneStore(): WindowPaneStore {
  const store = createStore<WindowPaneState>()(
    immer((set, get, api): WindowPaneState => ({
      ...createPaneSlice(set, get, api),
      ...createBufferSlice(set, get, api),
    })),
  )
  if (import.meta.env.DEV) guardViewIntegrity(store)
  persistLayout(store)
  return store
}

export const windowPaneStore = createWindowPaneStore()
