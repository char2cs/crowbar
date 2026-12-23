import { create } from 'zustand'
import type { Terminal } from '@/features/terminal/stores/terminal'

const DEFAULT_SIDEBAR_WIDTH = 180
const MIN_SIDEBAR_WIDTH = 80
const MAX_SIDEBAR_WIDTH = 400

type TerminalWidthMode = 'full' | 'editor'
type TerminalTabLayout = 'horizontal' | 'vertical'
type TerminalTabSidebarPosition = 'left' | 'right'

interface TerminalStore {
  sessions: Map<string, Partial<Terminal>>
  widthMode: TerminalWidthMode
  tabLayout: TerminalTabLayout
  tabSidebarWidth: number
  tabSidebarPosition: TerminalTabSidebarPosition
  updateSession: (sessionId: string, updates: Partial<Terminal>) => void
  getSession: (sessionId: string) => Partial<Terminal> | undefined
  removeSession: (sessionId: string) => void
  setWidthMode: (mode: TerminalWidthMode) => void
  setTabLayout: (layout: TerminalTabLayout) => void
  setTabSidebarWidth: (width: number) => void
  setTabSidebarPosition: (position: TerminalTabSidebarPosition) => void
}

type Sessions = Map<string, Partial<Terminal>>

function withSession(sessions: Sessions, sessionId: string, updates: Partial<Terminal>) {
  const current = sessions.get(sessionId)
  if (current && !changesSession(current, updates)) return null
  const next = new Map(sessions)
  next.set(sessionId, { ...(current || {}), ...updates })
  return next
}

function withoutSession(sessions: Sessions, sessionId: string): Sessions {
  const next = new Map(sessions)
  next.delete(sessionId)
  return next
}

function changesSession(current: Partial<Terminal>, updates: Partial<Terminal>): boolean {
  const keys = Object.keys(updates) as (keyof Terminal)[]
  return keys.some((key) => !Object.is(current[key], updates[key]))
}

export const useTerminalStore = create<TerminalStore>()((set, get) => ({
  sessions: new Map(),
  widthMode: 'editor',
  tabLayout: 'horizontal',
  tabSidebarWidth: DEFAULT_SIDEBAR_WIDTH,
  tabSidebarPosition: 'left',

  updateSession: (sessionId, updates) =>
    set((state) => {
      const sessions = withSession(state.sessions, sessionId, updates)
      return sessions ? { sessions } : state
    }),

  getSession: (sessionId) => get().sessions.get(sessionId),

  removeSession: (sessionId) =>
    set((state) => ({ sessions: withoutSession(state.sessions, sessionId) })),

  setWidthMode: (widthMode) => set({ widthMode }),
  setTabLayout: (tabLayout) => set({ tabLayout }),
  setTabSidebarWidth: (width) =>
    set({ tabSidebarWidth: Math.max(MIN_SIDEBAR_WIDTH, Math.min(MAX_SIDEBAR_WIDTH, width)) }),
  setTabSidebarPosition: (tabSidebarPosition) => set({ tabSidebarPosition }),
}))
