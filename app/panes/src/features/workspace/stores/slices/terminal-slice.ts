import { enableMapSet } from 'immer'
import type { StateCreator } from 'zustand'
import type { WorkspaceState } from '../workspace-state'

enableMapSet()

const DEFAULT_TAB_SIDEBAR_WIDTH = 200

type WidthMode = 'full' | 'editor'
type TabLayout = 'horizontal' | 'vertical'
type SidebarPosition = 'left' | 'right'

interface TerminalLayout {
  widthMode: WidthMode
  tabLayout: TabLayout
  tabSidebarWidth: number
  tabSidebarPosition: SidebarPosition
}

type SetTerminalState = (updater: (state: WorkspaceState) => void) => void

interface TerminalActions {
  registerSession(sessionId: string): void
  unregisterSession(sessionId: string): void
  hasSession(sessionId: string): boolean
  setWidthMode(mode: WidthMode): void
  setTabLayout(layout: TabLayout): void
  setTabSidebarWidth(width: number): void
  setTabSidebarPosition(pos: SidebarPosition): void
}

function patchLayout(set: SetTerminalState, patch: Partial<TerminalLayout>) {
  set((state) => void Object.assign(state.terminalLayout, patch))
}

export interface TerminalSlice {
  terminalSessionIds: Set<string>
  terminalLayout: TerminalLayout
  terminalActions: TerminalActions
}

export const createTerminalSlice: StateCreator<
  WorkspaceState,
  [['zustand/immer', never]],
  [],
  TerminalSlice
> = (set, get) => ({
  terminalSessionIds: new Set<string>(),
  terminalLayout: {
    widthMode: 'full',
    tabLayout: 'horizontal',
    tabSidebarWidth: DEFAULT_TAB_SIDEBAR_WIDTH,
    tabSidebarPosition: 'left',
  },

  terminalActions: {
    registerSession: (sessionId) => set((state) => void state.terminalSessionIds.add(sessionId)),
    unregisterSession: (sessionId) =>
      set((state) => void state.terminalSessionIds.delete(sessionId)),
    hasSession: (sessionId) => get().terminalSessionIds.has(sessionId),
    setWidthMode: (widthMode) => patchLayout(set, { widthMode }),
    setTabLayout: (tabLayout) => patchLayout(set, { tabLayout }),
    setTabSidebarWidth: (tabSidebarWidth) => patchLayout(set, { tabSidebarWidth }),
    setTabSidebarPosition: (tabSidebarPosition) => patchLayout(set, { tabSidebarPosition }),
  },
})
