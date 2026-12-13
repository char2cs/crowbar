import type { SlotFieldKind } from './slot-field-kind'

export interface SlotField {
  id: string
  label: string
  kind: SlotFieldKind
  required?: boolean
  default?: string
  placeholder?: string
  pattern?: string
  showIf?: [string, string]
}
