import type { SlotFieldKind } from './slot-field-kind.js'

export interface SlotField {
  id: string
  label: string
  kind: SlotFieldKind
  required: boolean
  default?: string
  placeholder?: string
  pattern?: string
  showIf?: [string, string]
}
