import type { SlotSegment } from './slot-segment'

export interface SlotChip {
  extensionId: string
  icon?: string
  segments: SlotSegment[]
  tooltip?: string
  action?: string
}
