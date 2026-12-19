import { describe, expect, it } from 'vitest'
import { digitIndex, toggledPicks } from '@/features/agent/composer/choice/ask/question-picks'

describe('toggledPicks', () => {
  it.each([
    ['adds an id not yet picked', ['a'], 'b', ['a', 'b']],
    ['removes an id already picked', ['a', 'b'], 'a', ['b']],
  ])('%s', (_, picks, id, expected) => {
    expect(toggledPicks(picks, id)).toEqual(expected)
  })
})

describe('digitIndex', () => {
  it.each([
    ['1', 0],
    ['9', 8],
    ['0', undefined],
    ['a', undefined],
    ['12', undefined],
  ])('maps key %s to %s', (key, index) => {
    expect(digitIndex(key)).toBe(index)
  })
})
