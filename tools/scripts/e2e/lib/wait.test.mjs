import { expect, test } from 'bun:test'
import { assertEqual } from './wait.mjs'

test.each([
  ['the same words', 'a', 'a'],
  ['keys in another order', { x: 1, y: [2] }, { y: [2], x: 1 }],
])('%s are equal', (_, actual, expected) => {
  expect(() => assertEqual(actual, expected, 'both')).not.toThrow()
})

test.each([
  ['another value', { x: 1, y: 2 }, { x: 1, y: 3 }],
  ['another order in a list', [1, 2], [2, 1]],
])('%s is told with both values', (_, actual, expected) => {
  const words = [expected, actual].map((value) => JSON.stringify(value))
  expect(() => assertEqual(actual, expected, 'both')).toThrow(
    `both\n  expected ${words[0]}\n  actual   ${words[1]}`,
  )
})
