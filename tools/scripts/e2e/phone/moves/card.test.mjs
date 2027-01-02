import { describe, expect, test } from 'bun:test'
import { isAboveTheCard, rowsOnTheCard } from './card.mjs'

const area = { x: 0, y: 0, width: 402, height: 874 }
const at = (y, height) => ({ x: 10, y, width: 382, height })
const part = (label, y, more) => ({ id: '', label, role: 'button', area: at(y, 52), ...more })
const CARD = part('Working', 600, { id: 'running', role: 'other', area: at(600, 264) })
const ROW = part('Sweep the yard', 500, { id: 'row home a', value: 'Working' })
const BEHIND = part('Open the gate', 640, { id: 'row home b', value: 'Working' })

describe('what stands on the card', () => {
  test.each([
    ['there is no card', [ROW, part('Close', 20)], []],
    ['nothing runs', [CARD, ROW, BEHIND, part('Show every working thread', 800)], []],
    [
      'its rows are read from the top, and not those of the list behind it',
      [
        ROW,
        BEHIND,
        CARD,
        part('2 more running', 718),
        part('Sweep the yard', 666, { value: 'Working' }),
        part('Open the gate', 614, { value: 'Waiting for you' }),
        part('New thread', 800, { id: 'new-thread' }),
      ],
      ['Open the gate: Waiting for you', 'Sweep the yard: Working', '2 more running'],
    ],
  ])('%s', (_, parts, rows) => {
    expect(rowsOnTheCard({ area, parts })).toEqual(rows)
  })
})

describe('what a finger reaches', () => {
  test.each([
    ['a row above the card', [CARD], ROW, true],
    ['a row behind the card', [CARD], BEHIND, false],
    ['the same row without a card', [], BEHIND, true],
    ['a row below the screen', [], part('Lock the shed', 850), false],
  ])('%s', (_, parts, row, isFree) => {
    expect(isAboveTheCard({ area, parts }, row)).toBe(isFree)
  })
})
