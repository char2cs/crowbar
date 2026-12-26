export const FIELD_KIND = {
  text: 'text',
  number: 'number',
  duration: 'duration',
  bool: 'bool',
  path: 'path',
  error: 'error',
} as const

export type FieldKind = (typeof FIELD_KIND)[keyof typeof FIELD_KIND]
