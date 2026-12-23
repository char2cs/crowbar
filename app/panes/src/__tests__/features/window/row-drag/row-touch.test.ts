import { describe, expect, it } from 'vitest'
import { rowTouch, type RowTouch } from '@/features/window/row-drag/row-touch'

type Event = Parameters<typeof rowTouch>[1]

const move = (dx: number, dy: number): Event => ({ type: 'move', dx, dy })
const hold: Event = { type: 'hold' }
const dwell: Event = { type: 'dwell' }
const release: Event = { type: 'release' }

describe('rowTouch', () => {
  it.each<[string, RowTouch, Event, RowTouch]>([
    ['arms on the hold', 'idle', hold, 'armed'],
    ['stays armed while the finger rests within 4px', 'armed', move(2, 3), 'armed'],
    ['hands the touch to the drag past 4px', 'armed', move(0, 5), 'drag'],
    ['keeps the drag when the finger returns', 'drag', move(0, 0), 'drag'],
    ['keeps the drag through another hold', 'drag', hold, 'drag'],
    ['opens the menu when the armed finger stays put', 'armed', dwell, 'menu'],
    ['keeps the menu through a later move', 'menu', move(0, 30), 'menu'],
    ['opens no menu from a drag', 'drag', dwell, 'drag'],
    ['opens no menu before the hold', 'idle', dwell, 'idle'],
    ['ignores movement before the hold', 'idle', move(40, 40), 'idle'],
    ['returns to idle on release', 'idle', release, 'idle'],
    ['returns to idle on release while armed', 'armed', release, 'idle'],
    ['returns to idle when a lift ends', 'drag', release, 'idle'],
    ['returns to idle when the menu was shown', 'menu', release, 'idle'],
  ])('%s', (_, from, event, to) => {
    expect(rowTouch(from, event)).toBe(to)
  })
})
