import type { SlotChoice } from '../slot-choice'

export type SlotOptionsSource =
  { kind: 'fixed'; value: SlotChoice[] } | { kind: 'fromAction'; value: string }
