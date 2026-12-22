import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import { decodeFrame, unknownPart } from '@/core/stream/frame/frames'
import { FrameError } from '@/core/stream/frame/frame-error'

const wirePath = resolve(process.cwd(), '../../api/internal/api/stream/testdata/wire.json')
const golden = (
  JSON.parse(readFileSync(wirePath, 'utf8')) as {
    frames: { name: string; wire: Record<string, unknown> }[]
  }
).frames

const rejected: [string, unknown][] = [
  ['an unknown t', { t: 'gossip', scope: 'projects' }],
  ['a non-object', 'not a frame'],
  [
    'a non-numeric version',
    { t: 'entity', scope: 'projects', kind: 'operation', id: 'op1', v: 'one' },
  ],
  ['a row frame without its row', { t: 'row', scope: 'chat:c1' }],
  ['a delta frame with a malformed delta', { t: 'delta', scope: 'chat:c1', delta: 'he' }],
  ['a signal without its kind', { t: 'signal', scope: 'git:w1', data: {} }],
]

describe('decodeFrame', () => {
  it.each(golden)('decodes the golden frame: $name', ({ wire }) => {
    const frame = decodeFrame(wire)
    expect(frame).toEqual(wire)
    expect(unknownPart(frame)).toBeUndefined()
  })

  it('decodes a telemetry frame that carries no version', () => {
    const telemetry = golden.find((f) => f.name === 'chat telemetry')?.wire
    expect(telemetry).not.toHaveProperty('v')
    expect(decodeFrame(telemetry)).toEqual(telemetry)
  })

  it('ignores a field it does not know', () => {
    const raw = { t: 'synced', scope: 'spaces', extra: 1 }
    expect(decodeFrame(raw)).toEqual(raw)
  })

  it.each([
    [{ t: 'entity', scope: 'spaces', kind: 'widget', id: 'x' }, 'entity kind widget'],
    [{ t: 'signal', scope: 'spaces', kind: 'sparkle' }, 'signal sparkle'],
  ])('names what it does not know in %j', (raw, named) => {
    expect(unknownPart(decodeFrame(raw))).toBe(named)
  })

  it.each(rejected)('rejects %s', (_name, raw) => {
    expect(() => decodeFrame(raw)).toThrow(FrameError)
  })

  it('names the scope of a frame it cannot decode', () => {
    try {
      decodeFrame({ t: 'synced', scope: 'projects', seq: 'x' })
      expect.unreachable()
    } catch (err) {
      expect((err as FrameError).scope).toBe('projects')
    }
  })
})
