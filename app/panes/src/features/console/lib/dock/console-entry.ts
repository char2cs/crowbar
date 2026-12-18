import type { LogRecord } from '../record/log-record'

export type ConsoleEntry =
  | { id: number; kind: 'log'; record: LogRecord }
  | { id: number; kind: 'raw'; text: string }
  | { id: number; kind: 'restarted' }
