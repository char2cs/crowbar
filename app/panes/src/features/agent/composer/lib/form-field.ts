export const FIELD_KIND = {
  text: 'text',
  number: 'number',
  integer: 'integer',
  boolean: 'boolean',
  choice: 'choice',
} as const

export interface FormField {
  key: string
  label: string
  description?: string
  required: boolean
  kind: (typeof FIELD_KIND)[keyof typeof FIELD_KIND]
  options?: { value: string; label: string }[]
  initial?: string | boolean
  min?: number
  max?: number
  minLength?: number
  maxLength?: number
}
