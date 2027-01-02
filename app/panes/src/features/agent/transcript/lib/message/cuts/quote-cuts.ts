import type { BlockCut } from '@/features/agent/transcript/lib/message/cuts/block-cut'
import {
  cutPlaces,
  linesFrom,
} from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'

const QUOTED = /^ {0,3}> ?/
const OTHER_BEFORE = /^(?:\s|`{3}|~{3}|<)/
const CALLOUT = '[!'

export function quoteCuts(text: string): BlockCut[] {
  const lines = [...linesFrom(text, 0)]
  const first = lines.findIndex((line) => QUOTED.test(line.text))
  const isReached = !lines.slice(0, first).some((line) => OTHER_BEFORE.test(line.text))
  if (first < 0 || !isReached) return []
  const below = lines.slice(first)
  const end = below.findIndex((line) => !QUOTED.test(line.text))
  const quoted = end < 0 ? below : below.slice(0, end)
  const inner = quoted.map((line) => `${line.text.replace(QUOTED, '')}\n`).join('')
  if (inner.startsWith(CALLOUT)) return []
  const innerLines = [...linesFrom(inner, 0)]
  const outer = new Map(innerLines.map(({ start }, at) => [start, quoted[at]?.start ?? 0]))
  const places = cutPlaces(inner) ?? []
  return places.flatMap(({ at, fence }) => (fence ? [] : [{ at: outer.get(at) ?? 0 }]))
}
