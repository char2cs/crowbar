import type { SlotChoice } from '@/sdk/slot/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'

interface FieldView extends Omit<SlotField, 'kind' | 'showIf'> {
  kind: string
  showIf?: { field: string; value: string }
  toggle?: boolean
  options?: SlotChoice[]
  optionsAction?: string
}

export interface AnswerView {
  extension: string
  status: string
  footer?: { fields: FieldView[]; submit: string }
}
