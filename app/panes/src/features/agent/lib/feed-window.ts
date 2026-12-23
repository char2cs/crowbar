const OPEN_SCREENS = 4
const PREFETCH_SCREENS = 2

const GUESSED_ROW_PX = 40
const MIN_WINDOW_ROWS = 12
const MAX_WINDOW_ROWS = 1000

const BYTES_PER_KB = 1024
const PAGE_KB = 256
export const PAGE_BYTES = PAGE_KB * BYTES_PER_KB

export const openRows = (viewportPx: number) =>
  Math.min(
    MAX_WINDOW_ROWS,
    Math.max(MIN_WINDOW_ROWS, Math.ceil((OPEN_SCREENS * viewportPx) / GUESSED_ROW_PX)),
  )

export const nearsLoadedTop = (scrollTop: number, viewportPx: number) =>
  scrollTop <= viewportPx * PREFETCH_SCREENS
