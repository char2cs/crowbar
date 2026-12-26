import type { SlotTone } from './slot-tone.js'

export interface SlotNotice {
  extensionId: string
  text: string
  tone: SlotTone
  action?: string
  turnId?: string
  params?: Record<string, string>
}
