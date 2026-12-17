import { create } from 'zustand'
import type { InputTapeDump } from '@/features/terminal/lib/input-tape-dump'
import type { InputTapeEntry } from '@/features/terminal/lib/input-tape-entry'
import { InputTapeRing } from '@/features/terminal/lib/input-tape-ring'

interface InputTapeState {
  tape: InputTapeRing
  dropped: number
  record: (entry: InputTapeEntry) => void
  dump: () => InputTapeDump
  clear: () => void
}

export const useInputTapeStore = create<InputTapeState>((set, get) => ({
  tape: new InputTapeRing(),
  dropped: 0,
  record: (entry) =>
    set((state) => {
      state.tape.push(entry)
      return { dropped: state.tape.dropped }
    }),
  dump: () => get().tape.dump(),
  clear: () => {
    get().tape.clear()
    set({ dropped: 0 })
  },
}))
