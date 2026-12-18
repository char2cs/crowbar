import { FrameError } from '@/core/stream/frame/frame-error'
import type { Frame } from '@/core/stream/frame/frame'

const KINDS = new Set<string>([
  'project',
  'repo',
  'workspace',
  'chat',
  'folder',
  'tree',
  'operation',
  'review_thread',
  'telemetry',
  'presence',
])
const REASONS = new Set<string>(['resync', 'deleted', 'refused'])

type Check = (value: unknown) => boolean
const str: Check = (v) => typeof v === 'string'
const num: Check = (v) => typeof v === 'number' && Number.isFinite(v)
const anything: Check = () => true
const yes: Check = (v) => v === true
const isRecord = (v: unknown): v is Record<string, unknown> =>
  typeof v === 'object' && v !== null && !Array.isArray(v)
const problem: Check = (v) => isRecord(v) && str(v.code) && str(v.message)

const SHAPES: Record<Frame['t'], Record<string, { check: Check; optional?: true }>> = {
  ready: { epoch: { check: str } },
  entity: {
    scope: { check: str },
    kind: { check: (v) => str(v) && KINDS.has(v as string) },
    id: { check: str },
    v: { check: num },
    data: { check: anything, optional: true },
    gone: { check: yes, optional: true },
  },
  synced: {
    scope: { check: str },
    seq: { check: num, optional: true },
    unread: { check: (v) => Array.isArray(v) && v.every(str), optional: true },
  },
  row: { scope: { check: str }, row: { check: isRecord }, from: { check: num, optional: true } },
  delta: { scope: { check: str }, delta: { check: isRecord } },
  signal: {
    scope: { check: str },
    kind: { check: str },
    data: { check: anything, optional: true },
  },
  closed: {
    scope: { check: str },
    reason: { check: (v) => str(v) && REASONS.has(v as string) },
    seq: { check: num, optional: true },
    problem: { check: problem, optional: true },
  },
  error: { problem: { check: problem } },
}

const isKnownFrame = (raw: unknown): raw is Record<string, unknown> =>
  isRecord(raw) && str(raw.t) && Object.hasOwn(SHAPES, raw.t as string)

export function decodeFrame(raw: unknown): Frame {
  if (!isKnownFrame(raw)) throw new FrameError(`stream: unknown frame ${JSON.stringify(raw)}`)
  const scope = str(raw.scope) ? (raw.scope as string) : undefined
  const shape = SHAPES[raw.t as Frame['t']]
  for (const [field, value] of Object.entries(raw)) {
    if (field === 't') continue
    const spec = shape[field]
    if (!spec?.check(value)) throw new FrameError(`stream: ${raw.t} frame: bad ${field}`, scope)
  }
  for (const [field, spec] of Object.entries(shape)) {
    if (!spec.optional && !(field in raw))
      throw new FrameError(`stream: ${raw.t} frame: no ${field}`, scope)
  }
  return raw as Frame
}
