import type { FieldKind } from './field-kind'
import type { LogLevel } from './log-level'

interface LogField {
  key: string
  value: string
  kind: FieldKind
}

export interface LogRecord {
  seq: number
  iso: string
  level: LogLevel
  component: string
  msg: string
  fields: LogField[]
}
