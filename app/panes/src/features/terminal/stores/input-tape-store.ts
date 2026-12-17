import { create } from 'zustand'
import type { InputTapeDump } from '@/features/terminal/lib/input-tape-dump'
import type { InputTapeEntry } from '@/features/terminal/lib/input-tape-entry'
import { InputTapeRing } from '@/features/terminal/lib/input-tape-ring'

interface InputTapeState {
  record: (entry: InputTapeEntry) => void
  dump: () => InputTapeDump
  clear: () => void
}

const tape = new InputTapeRing()

export const useInputTapeStore = create<InputTapeState>(() => ({
  record: (entry) => tape.push(entry),
  dump: () => tape.dump(),
  clear: () => tape.clear(),
}))
