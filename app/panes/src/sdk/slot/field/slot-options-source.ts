import type { SlotChoice } from '../composer/slot-choice'

export type SlotOptionsSource =
  { kind: 'fixed'; value: SlotChoice[] } | { kind: 'fromAction'; value: string }
