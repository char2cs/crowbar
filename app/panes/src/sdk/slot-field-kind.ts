import type { SlotOptionsSource } from './slot-options-source'

export type SlotFieldKind =
  | { kind: 'text' }
  | { kind: 'toggle'; value: boolean }
  | { kind: 'select'; value: SlotOptionsSource }
  | { kind: 'multiselect'; value: SlotOptionsSource }
