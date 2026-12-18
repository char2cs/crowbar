import { create } from 'zustand'
import type { ConsoleEntry } from '@/features/console/lib/dock/console-entry'
import type { NewEntry } from '@/features/console/lib/stream/new-entry'
import type { LogFrame } from '@/features/console/lib/record/log-frame'
import type { LogRecord } from '@/features/console/lib/record/log-record'
import type { LogStreamState } from '@/features/console/lib/stream/log-stream-state'
import { loadDockPrefs, nextDock, saveDockPrefs } from '@/features/console/lib/dock/dock-prefs'
import type { ConsoleDock } from '@/features/console/lib/dock/console-dock'
import { CONSOLE_MODE, type ConsoleMode } from '@/features/console/lib/dock/console-mode'
import { appendCapped } from '@/features/console/lib/stream/ring'

const BUFFER_CAP = 5000

interface ConsoleState {
  open: boolean
  dock: ConsoleDock
  mode: ConsoleMode
  size: number
  stream: LogStreamState
  entries: ConsoleEntry[]
  nextId: number
  cursor: number | null
  expandedId: number | null

  toggle: () => void
  setOpen: (open: boolean) => void
  cycleDock: () => void
  toggleMode: () => void
  setSize: (size: number) => void
  setStream: (state: LogStreamState) => void
  ingest: (frames: readonly LogFrame[]) => void
  toggleExpanded: (id: number) => void
}

function flipMode(mode: ConsoleMode): ConsoleMode {
  return mode === CONSOLE_MODE.overlay ? CONSOLE_MODE.push : CONSOLE_MODE.overlay
}

function numbered(entries: readonly NewEntry[], from: number): ConsoleEntry[] {
  return entries.map((entry, i) => ({ ...entry, id: from + i }))
}

function persist({ dock, mode, size }: ConsoleState): void {
  saveDockPrefs({ dock, mode, size })
}

function freshRecord(frame: LogFrame, cursor: number | null): LogRecord | null {
  if (frame.type !== 'log') return null
  return cursor === null || frame.record.seq > cursor ? frame.record : null
}

function collect(frames: readonly LogFrame[], from: number | null) {
  let cursor = from
  const added: NewEntry[] = []
  for (const frame of frames) {
    if (frame.type === 'raw') added.push({ kind: 'raw', text: frame.text })
    const record = freshRecord(frame, cursor)
    if (!record) continue
    added.push({ kind: 'log', record })
    cursor = record.seq
  }
  return { added, cursor }
}

function ingested(state: ConsoleState, frames: readonly LogFrame[]): Partial<ConsoleState> {
  const reset = frames.some((f) => f.type === 'ready' && f.reset)
  const { added, cursor } = collect(frames, reset ? null : state.cursor)
  const restarted: NewEntry[] = reset ? [{ kind: 'restarted' }] : []
  const entries = [...restarted, ...added]
  return {
    cursor,
    expandedId: reset ? null : state.expandedId,
    nextId: state.nextId + entries.length,
    entries: appendCapped(reset ? [] : state.entries, numbered(entries, state.nextId), BUFFER_CAP),
  }
}

export const useConsoleStore = create<ConsoleState>((set, get) => ({
  open: false,
  ...loadDockPrefs(),
  stream: 'idle',
  entries: [],
  nextId: 1,
  cursor: null,
  expandedId: null,

  toggle: () => set((s) => ({ open: !s.open })),
  setOpen: (open) => set({ open }),
  cycleDock: () => {
    set((s) => ({ dock: nextDock(s.dock) }))
    persist(get())
  },
  toggleMode: () => {
    set((s) => ({ mode: flipMode(s.mode) }))
    persist(get())
  },
  setSize: (size) => {
    set({ size })
    persist(get())
  },
  setStream: (stream) => set({ stream }),
  ingest: (frames) => set((s) => ingested(s, frames)),
  toggleExpanded: (id) => set((s) => ({ expandedId: s.expandedId === id ? null : id })),
}))
