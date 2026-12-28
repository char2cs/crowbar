export interface FeedRange {
  from: number
  to: number
}

interface VisibleBand {
  first: number
  last: number
}

export const MOST_FED = 4_000

const MARGIN = 500

export function rangeFrom(from: number, total: number): FeedRange {
  const start = Math.max(0, Math.min(from, total - MOST_FED))
  return { from: start, to: Math.min(start + MOST_FED, total) }
}

export function feedRange(current: FeedRange, visible: VisibleBand, total: number): FeedRange {
  const above = visible.first - current.from
  const below = current.to - visible.last
  const full = current.to - current.from === Math.min(total, MOST_FED)
  if (full && Math.min(above, below) >= MARGIN) return current
  const next = rangeFrom(visible.first - MOST_FED / 2, total)
  return next.from === current.from && next.to === current.to ? current : next
}
