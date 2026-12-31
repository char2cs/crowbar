import { describe, expect, test } from 'bun:test'
import { chosenFrom, pidIn } from './simulator.mjs'

const RUNTIME = 'com.apple.CoreSimulator.SimRuntime'
const device = (udid, name, state = 'Shutdown') => ({ udid, name, state })
const LISTED = {
  devices: {
    [`${RUNTIME}.iOS-26-5`]: [device('a', 'iPhone 17'), device('b', 'iPad Pro 11-inch (M5)')],
    [`${RUNTIME}.iOS-26-10`]: [device('c', 'iPhone 18')],
    [`${RUNTIME}.watchOS-26-0`]: [device('d', 'iPhone in disguise', 'Booted')],
  },
}

describe('the simulator that is taken', () => {
  test.each([
    ['the newest iPhone', { family: 'iPhone' }, 'c'],
    ['an iPad', { family: 'iPad' }, 'b'],
    ['the one that is named', { udid: 'a', family: 'iPad' }, 'a'],
    ['none', { udid: 'z' }, undefined],
  ])('%s', (_, wish, udid) => {
    expect(chosenFrom(LISTED, wish)?.udid).toBe(udid)
  })

  test('one that runs already goes first', () => {
    const phones = {
      [`${RUNTIME}.iOS-26-5`]: [device('a', 'iPhone 17'), device('b', 'iPhone 17e', 'Booted')],
    }
    expect(chosenFrom({ devices: phones }, { family: 'iPhone' }).udid).toBe('b')
  })
})

test.each([
  ['4711\t0\tUIKitApplication:software.rabbyte.crowbar[81c2][rb-legacy]', 4711],
  ['-\t0\tUIKitApplication:software.rabbyte.crowbar[81c2][rb-legacy]', null],
  ['12\t0\tUIKitApplication:software.rabbyte.crowbar.flows.xctrunner[1][rb-legacy]', null],
])('the app’s process in %p', (line, pid) => {
  expect(pidIn(`PID\tStatus\tLabel\n${line}\n`)).toBe(pid)
})
