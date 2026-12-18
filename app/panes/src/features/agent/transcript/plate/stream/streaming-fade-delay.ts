import type { TText } from 'platejs'
import {
  CHAT_FRESH_BORN_MARK,
  CHAT_FRESH_DELAY_MARK,
  CHAT_FRESH_MARK,
} from '@/features/agent/transcript/plate/stream/streaming-value-patch'

const FADE_DURATION_MS = 260

const FRAME_MS = 16

const isNumber = (value: unknown): value is number => typeof value === 'number'

function freshLeafDelay(leaf: TText): number | null {
  const record = leaf as unknown as Record<string, unknown>
  if (!isNumber(record[CHAT_FRESH_MARK])) return null
  const delay = record[CHAT_FRESH_DELAY_MARK]
  return isNumber(delay) ? delay : 0
}

const firstPaintedAt = new Map<number, number>()
const MAX_TRACKED_PAINTS = 512
const EVICTED_PAINTS = MAX_TRACKED_PAINTS / 2

function evictOldestPaints() {
  for (const key of [...firstPaintedAt.keys()].slice(0, EVICTED_PAINTS)) firstPaintedAt.delete(key)
}

function paintOriginFor(bornAt: number, now: number): number {
  const seen = firstPaintedAt.get(bornAt)
  if (seen !== undefined) return seen
  if (firstPaintedAt.size >= MAX_TRACKED_PAINTS) evictOldestPaints()
  firstPaintedAt.set(bornAt, now)
  return now
}

export function resumedFadeDelay(leaf: TText): number | null {
  const base = freshLeafDelay(leaf)
  if (base === null) return null
  const bornAt = (leaf as unknown as Record<string, unknown>)[CHAT_FRESH_BORN_MARK]
  if (!isNumber(bornAt)) return base
  const now = typeof performance === 'object' ? performance.now() : Date.now()
  const elapsed = Math.max(0, Math.floor((now - paintOriginFor(bornAt, now)) / FRAME_MS) * FRAME_MS)
  return Math.max(base - elapsed, -FADE_DURATION_MS)
}
