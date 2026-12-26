import type { SlotField } from '../field/slot-field.js'

export interface SlotFooter {
  extensionId: string
  fields: SlotField[]
  submit: string
}
