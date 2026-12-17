import type { LogRecord } from './log-record'

export type NewEntry =
  { kind: 'log'; record: LogRecord } | { kind: 'raw'; text: string } | { kind: 'restarted' }
