import type { SlotChoice } from '../slot-choice.js'

export type SlotOptionsSource =
  { kind: 'fixed'; value: SlotChoice[] } | { kind: 'fromAction'; value: string }
