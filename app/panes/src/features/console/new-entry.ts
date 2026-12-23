import type { LogRecord } from './lib/record/log-record'

export type NewEntry =
  { kind: 'log'; record: LogRecord } | { kind: 'raw'; text: string } | { kind: 'restarted' }
