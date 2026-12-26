import { describe, expect, it } from 'vitest'
import { formatLogTime, jsonLines, parseLogFrame } from '@/features/console/lib/record/frames'

const LOG = {
  type: 'log',
  seq: 412,
  time: '2026-10-04T14:02:14.390123Z',
  level: 'warn',
  component: 'release',
  msg: 'channel lookup slow',
  fields: {
    ns: 'github.com/char2cs/crowbar',
    took: '1.8s',
    retry: 1,
    ok: false,
    err: 'boom',
    n: null,
  },
}

describe('parseLogFrame', () => {
  it('decodes a log record and classifies its fields', () => {
    const frame = parseLogFrame(JSON.stringify(LOG))
    if (frame.type !== 'log') throw new Error('expected a log frame')
    expect(frame.record).toMatchObject({ seq: 412, level: 'warn', component: 'release' })
    const kinds = Object.fromEntries(frame.record.fields.map((f) => [f.key, f.kind]))
    expect(kinds).toEqual({
      ns: 'path',
      took: 'duration',
      retry: 'number',
      ok: 'bool',
      err: 'error',
      n: 'text',
    })
  })

  it.each([
    ['without reset', '{"type":"ready","seq":3}', false],
    ['with reset', '{"type":"ready","seq":3,"reset":true}', true],
  ])('decodes ready %s', (_case, text, reset) => {
    expect(parseLogFrame(text)).toEqual({ type: 'ready', seq: 3, reset })
  })

  it.each([
    ['weird', 'info'],
    ['FATAL', 'error'],
    ['trace', 'debug'],
  ])('maps the level %s to %s', (raw, expected) => {
    const frame = parseLogFrame({ ...LOG, level: raw })
    expect(frame.type === 'log' ? frame.record.level : null).toBe(expected)
  })

  it.each([
    ['not json', { type: 'raw', text: 'not json' }],
    ['[1]', { type: 'raw', text: '[1]' }],
    ['{"type":"log","msg":"no seq"}', { type: 'raw', text: '{"type":"log","msg":"no seq"}' }],
    ['{"type":"ready"}', { type: 'raw', text: '{"type":"ready"}' }],
    ['{"type":"gap"}', { type: 'raw', text: '{"type":"gap"}' }],
  ])('turns %s into raw text instead of throwing', (text, expected) => {
    expect(parseLogFrame(text)).toEqual(expected)
  })
})

describe('formatLogTime and jsonLines', () => {
  it('formats an ISO time as HH:mm:ss.SSS and passes non-dates through', () => {
    expect(formatLogTime('2026-10-04T14:02:14.390123Z')).toMatch(/^\d{2}:\d{2}:\d{2}\.390$/)
    expect(formatLogTime('yesterday')).toBe('yesterday')
  })

  it('quotes strings but not numbers or bools in the record JSON', () => {
    const frame = parseLogFrame(LOG)
    if (frame.type !== 'log') throw new Error('expected a log frame')
    const byKey = Object.fromEntries(jsonLines(frame.record).map((l) => [l.key, l.value]))
    expect(byKey.msg).toBe('"channel lookup slow"')
    expect(byKey.retry).toBe('1')
    expect(byKey.ok).toBe('false')
    expect(byKey.component).toBe('"release"')
  })
})
