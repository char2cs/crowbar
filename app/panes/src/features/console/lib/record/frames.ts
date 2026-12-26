import { FIELD_KIND, type FieldKind } from './field-kind'
import type { JsonLine } from './json-line'
import type { LogFrame } from './log-frame'
import { LOG_LEVEL, type LogLevel } from './log-level'
import type { LogRecord } from './log-record'

const DURATION = /^(\d+(\.\d+)?(ns|us|µs|ms|s|m|h))+$/
const PATH = /^(~|\/|[A-Za-z]:[\\/]|github\.com\/)/

const isString = (value: unknown): value is string => typeof value === 'string'
const isNumber = (value: unknown): value is number => typeof value === 'number'

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function stringOrEmpty(value: unknown): string {
  return isString(value) ? value : ''
}

function rawFrame(text: string): LogFrame {
  return { type: 'raw', text }
}

function fieldKind(key: string, value: unknown): FieldKind {
  if (typeof value === 'boolean') return FIELD_KIND.bool
  if (isNumber(value)) return FIELD_KIND.number
  if (key === 'err' || key === 'error') return FIELD_KIND.error
  if (!isString(value)) return FIELD_KIND.text
  if (DURATION.test(value)) return FIELD_KIND.duration
  if (PATH.test(value)) return FIELD_KIND.path
  return FIELD_KIND.text
}

function display(value: unknown): string {
  if (isString(value)) return value
  if (value === null || value === undefined) return 'null'
  if (typeof value === 'object') return JSON.stringify(value)
  return String(value)
}

function toLevel(raw: unknown): LogLevel {
  switch (isString(raw) ? raw.toLowerCase() : '') {
    case 'debug':
    case 'trace':
      return LOG_LEVEL.debug
    case 'warn':
    case 'warning':
      return LOG_LEVEL.warn
    case 'error':
    case 'fatal':
    case 'panic':
      return LOG_LEVEL.error
    default:
      return LOG_LEVEL.info
  }
}

function toField([key, value]: [string, unknown]): LogRecord['fields'][number] {
  return { key, value: display(value), kind: fieldKind(key, value) }
}

function parseLog(frame: Record<string, unknown>): LogFrame | null {
  if (!isNumber(frame.seq) || !isString(frame.msg)) return null
  const fields = isObject(frame.fields) ? frame.fields : {}
  const record: LogRecord = {
    seq: frame.seq,
    iso: stringOrEmpty(frame.time),
    level: toLevel(frame.level),
    component: stringOrEmpty(frame.component),
    msg: frame.msg,
    fields: Object.entries(fields).map(toField),
  }
  return { type: 'log', record }
}

function parseReady(frame: Record<string, unknown>): LogFrame | null {
  if (!isNumber(frame.seq)) return null
  return { type: 'ready', seq: frame.seq, reset: frame.reset === true }
}

function decode(data: unknown): unknown {
  if (!isString(data)) return data
  try {
    return JSON.parse(data)
  } catch {
    return null
  }
}

export function parseLogFrame(data: unknown): LogFrame {
  const value = decode(data)
  const text = isString(data) ? data : display(data)
  if (!isObject(value)) return rawFrame(text)
  switch (value.type) {
    case 'log':
      return parseLog(value) ?? rawFrame(text)
    case 'ready':
      return parseReady(value) ?? rawFrame(text)
    default:
      return rawFrame(text)
  }
}

const MILLISECOND_DIGITS = 3

function pad(n: number, width = 2): string {
  return String(n).padStart(width, '0')
}

export function formatLogTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}.${pad(d.getMilliseconds(), MILLISECOND_DIGITS)}`
}

function textLine(key: string, value: string): JsonLine {
  return { key, value: JSON.stringify(value), kind: FIELD_KIND.text }
}

function fieldLine(field: LogRecord['fields'][number]): JsonLine {
  const bare = field.kind === FIELD_KIND.number || field.kind === FIELD_KIND.bool
  return {
    key: field.key,
    value: bare ? field.value : JSON.stringify(field.value),
    kind: field.kind,
  }
}

export function jsonLines(record: LogRecord): JsonLine[] {
  const component = record.component ? [textLine('component', record.component)] : []
  return [
    textLine('time', record.iso),
    textLine('level', record.level),
    ...component,
    textLine('msg', record.msg),
    ...record.fields.map(fieldLine),
  ]
}
