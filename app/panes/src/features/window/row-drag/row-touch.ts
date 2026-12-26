const IDLE = 'idle'
const ARMED = 'armed'
const DRAG = 'drag'
const MENU = 'menu'

export type RowTouch = typeof IDLE | typeof ARMED | typeof DRAG | typeof MENU

type RowTouchEvent =
  { type: 'hold' } | { type: 'move'; dx: number; dy: number } | { type: 'dwell' | 'release' }

const CLAIM_PX = 4

export const MENU_DWELL_MS = 250

export function rowTouch(state: RowTouch, event: RowTouchEvent): RowTouch {
  switch (event.type) {
    case 'hold':
      return state === IDLE ? ARMED : state
    case 'move':
      return state === ARMED && Math.hypot(event.dx, event.dy) > CLAIM_PX ? DRAG : state
    case 'dwell':
      return state === ARMED ? MENU : state
    case 'release':
      return IDLE
  }
}
