import type { LogRecord } from '../record/log-record'

export type NewEntry =
  { kind: 'log'; record: LogRecord } | { kind: 'raw'; text: string } | { kind: 'restarted' }
