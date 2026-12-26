import type { InputTapeEntry } from '@/features/terminal/lib/tape/input-tape-entry'

export interface InputTapeDump {
  dropped: number
  entries: InputTapeEntry[]
}
