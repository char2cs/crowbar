import { expect, test } from 'bun:test'
import { isWhole, pagesBeside } from './pages.mjs'

test.each([
  ['thread', 402, ['thread']],
  ['thread', 679, ['thread']],
  ['thread', 680, ['threads', 'thread']],
  ['code', 834, ['thread', 'code']],
  ['files', 1210, ['thread', 'code', 'files']],
  ['files', 1376, ['threads', 'thread', 'code', 'files']],
])('beside the %s, %p wide, stand %p', (opened, width, names) => {
  expect(pagesBeside(opened, width)).toEqual(names)
})

test.each([
  [10, 100, true],
  [320, 100, false],
  [-20, 100, false],
  [40, 0, false],
])('a part at %p, %p wide, is whole: %p', (x, width, isSeen) => {
  const screen = { area: { x: 0, y: 0, width: 402, height: 874 } }
  expect(isWhole({ area: { x, y: 0, width, height: 44 } }, screen)).toBe(isSeen)
})
