import { expect, test } from 'bun:test'
import { placeInAlert } from './alert.mjs'

const at = (x, y, width, height) => ({ x, y, width, height })
const part = (role, label, area) => ({ id: '', role, label, states: [], area })
const screen = (...parts) => ({ area: at(0, 0, 400, 800), parts })
const ENTRY = part('button', 'Rename', at(60, 500, 200, 40))
const AWAY = part('button', 'Rename', at(500, 500, 200, 40))
const ALERT = part('alert', 'Rename', at(60, 200, 280, 160))
const TITLE = part('text', 'Rename', at(80, 210, 240, 20))
const ANSWER = part('button', 'Rename', at(200, 310, 130, 40))

test.each([
  ['its only button', [ALERT, TITLE, ANSWER], 0],
  ['the one of the alert, when a menu still has the same word', [ENTRY, ALERT, TITLE, ANSWER], 1],
  ['the one of the alert, and counts none outside of the screen', [AWAY, ALERT, ANSWER], 0],
  ['none without an alert', [ENTRY], -1],
  ['none when only its title has the word', [ALERT, TITLE], -1],
])('an alert is answered with %s', (_, parts, place) => {
  expect(placeInAlert(screen(...parts), 'Rename')).toBe(place)
})
