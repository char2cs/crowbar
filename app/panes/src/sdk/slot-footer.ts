import type { SlotField } from './slot-field'

export interface SlotFooter {
  extensionId: string
  fields: SlotField[]
  submit: string
}
