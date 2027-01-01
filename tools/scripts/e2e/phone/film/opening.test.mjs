import { describe, expect, test } from 'bun:test'
import { openingIn, usualOf } from './opening.mjs'

const SIZE = 4
const film = (...greys) => Buffer.concat(greys.map((grey) => Buffer.alloc(SIZE, grey)))
const times = [0, 0.1, 0.5, 0.75, 2]

test('the usual time is the one in the middle, whatever the order', () => {
  expect(usualOf([0.9, 3, 0.7, 10, 0.8])).toBe(0.9)
})

describe('how long the app takes to its first picture', () => {
  test.each([
    ['from the first change to the picture that stays', film(9, 9, 90, 200, 200), 0.25],
    ['a flicker of the film is no change', film(9, 10, 200, 201, 200), 0],
    ['with the picture only at the end', film(9, 60, 90, 120, 200), 1.9],
  ])('%s', (_, pictures, seconds) => {
    expect(openingIn(pictures, { size: SIZE, times })).toBeCloseTo(seconds)
  })

  test('a film in which nothing happens is an error', () => {
    expect(() => openingIn(film(9, 9, 9), { size: SIZE, times })).toThrow('nothing changed')
  })
})
