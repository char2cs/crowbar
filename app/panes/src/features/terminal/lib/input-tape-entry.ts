import type { InputTapeKind } from '@/features/terminal/lib/input-tape-kind'
import type { TapeMeta } from '@/features/terminal/lib/tape-meta'

export interface InputTapeEntry {
  t: number
  kind: InputTapeKind
  label: string
  data?: string
  meta?: TapeMeta
}
