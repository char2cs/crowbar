import type { Range } from '@tanstack/react-virtual'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'

export const ROW_GAP = 12

const CHAR_WIDTH = 7.5
const FENCE_HEIGHT = 12
const CODE_LINE_HEIGHT = 19
const BLANK_LINE_HEIGHT = 14
const PROSE_LINE_HEIGHT = 24
const MAX_BOX = 764
const GUTTER = 44
const GROUP_ROW_HEIGHT = 30
const USER_COLUMN_RATIO = 0.8
const USER_CHROME = 28
const TEXT_CHROME = 20
const UNKNOWN_ROW_HEIGHT = 96
const REACH_PX = 800
const FARTHEST_PX = 4800
const FENCE = '```'

function textHeight(text: string, column: number): number {
  const perLine = Math.floor(column / CHAR_WIDTH)
  let fenced = false
  return text
    .split('\n')
    .map((line) => {
      const fence = line.startsWith(FENCE)
      fenced = fenced !== fence
      if (fence) return FENCE_HEIGHT
      if (fenced) return CODE_LINE_HEIGHT
      return line ? Math.ceil(line.length / perLine) * PROSE_LINE_HEIGHT : BLANK_LINE_HEIGHT
    })
    .reduce((sum, height) => sum + height, 0)
}

function estimateRowHeight(id: string, item: TranscriptItem | undefined, box = MAX_BOX): number {
  if (id.startsWith('g:') || item?.kind === 'tool') return GROUP_ROW_HEIGHT
  const column = Math.min(box, MAX_BOX) - GUTTER
  if (item?.kind === 'user') return USER_CHROME + textHeight(item.text, column * USER_COLUMN_RATIO)
  if (item?.kind === 'text') return TEXT_CHROME + textHeight(item.text, column)
  return UNKNOWN_ROW_HEIGHT
}

export function rowHeightsMemo() {
  const known = new WeakMap<TranscriptItem, { box?: number; height: number }>()
  return (id: string, item: TranscriptItem | undefined, box?: number): number => {
    const kept = item && known.get(item)
    if (kept && kept.box === box) return kept.height
    const height = estimateRowHeight(id, item, box)
    if (item) known.set(item, { box, height })
    return height
  }
}

interface Reach {
  sizeOf: (index: number) => number
  last: number
  overscan: number
}

function reachedFrom({ sizeOf, last, overscan }: Reach, from: number, step: 1 | -1): number {
  let i = from
  let reach = 0
  const isWanted = () => reach < REACH_PX || (Math.abs(i - from) < overscan && reach < FARTHEST_PX)
  const canStep = () => i + step >= 0 && i + step <= last && isWanted()
  while (canStep()) {
    i += step
    reach += sizeOf(i)
  }
  return i
}

export const reachRange =
  (sizeOf: (index: number) => number, overscan: number) =>
  ({ count, startIndex, endIndex }: Range): number[] => {
    const reach = { sizeOf, last: count - 1, overscan }
    const first = reachedFrom(reach, startIndex, -1)
    const end = reachedFrom(reach, endIndex, 1)
    return Array.from({ length: end - first + 1 }, (_, k) => first + k)
  }
