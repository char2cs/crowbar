import type { LogRecord } from './log-record'

export type LogFrame =
  | { type: 'log'; record: LogRecord }
  | { type: 'ready'; seq: number; reset: boolean }
  | { type: 'raw'; text: string }
