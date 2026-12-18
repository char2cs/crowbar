import type { SlotField } from '../field/slot-field'

export interface SlotFooter {
  extensionId: string
  fields: SlotField[]
  submit: string
}
