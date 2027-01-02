import { FrameError } from '@/core/frame-error'
import type { Frame } from '@/core/frame'

const KINDS: readonly string[] = [
  'space',
  'thread',
  'chat',
  'folder',
  'operation',
  'telemetry',
  'presence',
]
const SIGNALS: readonly string[] = [
  'file_change',
  'diagnostics',
  'decorations.changed',
  'slot.changed',
  'extension.changed',
  'extension.event',
]
const REASONS: readonly string[] = ['resync', 'deleted', 'refused']

type Check = (value: unknown) => boolean
const str: Check = (v) => typeof v === 'string'
const num: Check = (v) => typeof v === 'number' && Number.isFinite(v)
const anything: Check = () => true
const yes: Check = (v) => v === true
const isRecord = (v: unknown): v is Record<string, unknown> =>
  typeof v === 'object' && v !== null && !Array.isArray(v)
const problem: Check = (v) => isRecord(v) && str(v.code) && str(v.message)

const earlier: Check = (v) => isRecord(v) && num(v.steps) && str(v.since)

type Spec = { check: Check; optional?: true }

const SHAPES: Record<Frame['t'], Record<string, Spec>> = {
  ready: { epoch: { check: str } },
  entity: {
    scope: { check: str },
    kind: { check: str },
    id: { check: str },
    v: { check: num, optional: true },
    data: { check: anything, optional: true },
    gone: { check: yes, optional: true },
  },
  synced: {
    scope: { check: str },
    seq: { check: num, optional: true },
  },
  row: {
    scope: { check: str },
    row: { check: isRecord },
    from: { check: num, optional: true },
    earlier: { check: earlier, optional: true },
  },
  delta: { scope: { check: str }, delta: { check: isRecord } },
  signal: {
    scope: { check: str },
    kind: { check: str },
    id: { check: str, optional: true },
    data: { check: anything, optional: true },
  },
  closed: {
    scope: { check: str },
    reason: { check: (v) => str(v) && REASONS.includes(v as string) },
    seq: { check: num, optional: true },
    problem: { check: problem, optional: true },
  },
  error: { problem: { check: problem } },
}

const isKnownFrame = (raw: unknown): raw is Record<string, unknown> =>
  isRecord(raw) && str(raw.t) && Object.hasOwn(SHAPES, raw.t as string)

function faultIn(raw: Record<string, unknown>, field: string, spec: Spec): string | undefined {
  if (!(field in raw)) return spec.optional ? undefined : 'no'
  return spec.check(raw[field]) ? undefined : 'bad'
}

export function decodeFrame(raw: unknown): Frame {
  if (!isKnownFrame(raw)) throw new FrameError(`stream: unknown frame ${JSON.stringify(raw)}`)
  const scope = str(raw.scope) ? (raw.scope as string) : undefined
  const shape = SHAPES[raw.t as Frame['t']]
  for (const [field, spec] of Object.entries(shape)) {
    const fault = faultIn(raw, field, spec)
    if (fault) throw new FrameError(`stream: ${raw.t} frame: ${fault} ${field}`, scope)
  }
  return raw as Frame
}

export function unknownPart(f: Frame): string | undefined {
  if (f.t === 'entity' && !KINDS.includes(f.kind)) return `entity kind ${f.kind}`
  if (f.t === 'signal' && !SIGNALS.includes(f.kind)) return `signal ${f.kind}`
  return undefined
}
