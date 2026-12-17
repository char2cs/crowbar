import type { InputTapeEntry } from '@/features/terminal/lib/input-tape-entry'

export interface InputTapeDump {
  dropped: number
  entries: InputTapeEntry[]
}
