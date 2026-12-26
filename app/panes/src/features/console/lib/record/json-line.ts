import type { FieldKind } from './field-kind'

export interface JsonLine {
  key: string
  value: string
  kind: FieldKind
}
