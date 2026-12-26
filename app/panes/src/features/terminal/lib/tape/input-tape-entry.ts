import type { InputTapeKind } from '@/features/terminal/lib/tape/input-tape-kind'
import type { TapeMeta } from '@/features/terminal/lib/tape/tape-meta'

export interface InputTapeEntry {
  t: number
  kind: InputTapeKind
  label: string
  data?: string
  meta?: TapeMeta
}
