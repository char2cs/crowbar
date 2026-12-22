import type { SlotSegment } from './field/slot-segment.js'

export interface SlotChip {
  extensionId: string
  icon?: string
  segments: SlotSegment[]
  tooltip?: string
  action?: string
}
