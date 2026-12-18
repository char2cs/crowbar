import { describe, expect, it } from 'vitest'
import { decodeFrame } from '@/core/stream/frame/frames'
import { FrameError } from '@/core/stream/frame/frame-error'

const golden = [
  { t: 'ready', epoch: 'e1' },
  { t: 'entity', scope: 'projects', kind: 'operation', id: 'op1', v: 7, data: { id: 'op1' } },
  { t: 'entity', scope: 'projects', kind: 'operation', id: 'op1', v: 8, gone: true },
  { t: 'synced', scope: 'projects' },
  {
    t: 'closed',
    scope: 'nope:x',
    reason: 'refused',
    problem: { code: 'invalid_argument', message: 'stream: unknown scope kind "nope"' },
  },
  { t: 'closed', scope: 'projects', reason: 'resync' },
  { t: 'error', problem: { code: 'invalid_argument', message: 'stream: unknown op "gossip"' } },
  { t: 'signal', scope: 'git:w1', kind: 'git_status', data: { branch: 'main' } },
  { t: 'entity', scope: 'ws:w1', kind: 'review_thread', id: 'th1', v: 9, data: { id: 'th1' } },
  {
    t: 'row',
    scope: 'chat:c1',
    row: {
      chatId: 'c1',
      seq: 3,
      kind: 'user_message',
      turnId: 't1',
      at: '2026-10-31T12:00:00Z',
      body: { text: 'hi' },
    },
  },
  { t: 'synced', scope: 'chat:c1', seq: 3 },
  {
    t: 'delta',
    scope: 'chat:c1',
    delta: { id: 'm1', turnId: 't1', stream: 'answer', n: 1, text: 'he' },
  },
  { t: 'closed', scope: 'chat:c1', reason: 'resync', seq: 2 },
  { t: 'closed', scope: 'chat:c1', reason: 'deleted' },
  { t: 'entity', scope: 'projects', kind: 'presence', id: 'c1', v: 10, data: { viewers: 2 } },
  { t: 'entity', scope: 'projects', kind: 'presence', id: 'c1', v: 11, gone: true },
]

const rejected: [string, unknown][] = [
  ['an unknown t', { t: 'gossip', scope: 'projects' }],
  ['a non-object', 'not a frame'],
  ['an unknown field', { t: 'synced', scope: 'projects', extra: 1 }],
  [
    'a non-numeric version',
    { t: 'entity', scope: 'projects', kind: 'operation', id: 'op1', v: 'one' },
  ],
  ['an unknown entity kind', { t: 'entity', scope: 'projects', kind: 'stranger', id: 'x', v: 1 }],
  ['a row frame without its row', { t: 'row', scope: 'chat:c1' }],
  ['a delta frame with a malformed delta', { t: 'delta', scope: 'chat:c1', delta: 'he' }],
  ['a signal without its kind', { t: 'signal', scope: 'git:w1', data: {} }],
]

describe('decodeFrame', () => {
  it.each(golden)('decodes the frame %j', (raw) => {
    expect(decodeFrame(raw)).toEqual(raw)
  })

  it.each(rejected)('rejects %s', (_name, raw) => {
    expect(() => decodeFrame(raw)).toThrow(FrameError)
  })

  it('names the scope of a frame it cannot decode', () => {
    try {
      decodeFrame({ t: 'synced', scope: 'projects', extra: 1 })
      expect.unreachable()
    } catch (err) {
      expect((err as FrameError).scope).toBe('projects')
    }
  })
})
