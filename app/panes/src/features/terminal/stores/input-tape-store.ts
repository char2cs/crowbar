import { create } from 'zustand'
import type { InputTapeDump, InputTapeEntry } from '@/features/terminal/lib/input-tape'

const MAX_ENTRIES = 20_000

interface InputTapeState extends InputTapeDump {
  record: (entry: InputTapeEntry) => void
  dump: () => InputTapeDump
  clear: () => void
}

export const useInputTapeStore = create<InputTapeState>((set, get) => ({
  dropped: 0,
  entries: [],
  record: (entry) => {
    const { entries } = get()
    if (entries.length >= MAX_ENTRIES) {
      entries.shift()
      set((state) => ({ dropped: state.dropped + 1 }))
    }
    entries.push(entry)
  },
  dump: () => ({ dropped: get().dropped, entries: get().entries.slice() }),
  clear: () => set({ dropped: 0, entries: [] }),
}))
