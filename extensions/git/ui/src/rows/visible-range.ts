export interface VisibleRange {
  first: number
  last: number
}

interface Span {
  top: number
  bottom: number
}

const ROWS_BEYOND = 20

function clamp(value: number, count: number): number {
  return Math.min(Math.max(value, 0), count)
}

export function visibleRange(
  listTop: number,
  frame: Span,
  rowHeight: number,
  count: number,
): VisibleRange {
  const first = clamp(Math.floor((frame.top - listTop) / rowHeight) - ROWS_BEYOND, count)
  const last = clamp(Math.ceil((frame.bottom - listTop) / rowHeight) + ROWS_BEYOND, count)
  return { first, last: Math.max(first, last) }
}
