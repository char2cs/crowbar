import { describe, expect, it } from 'vitest'
import { feedRange, rangeFrom } from '@/review/window/plan/feed-range'

function band(first: number) {
  return { first, last: first + 5 }
}

describe('feedRange', () => {
  it.each([
    { name: 'all of a short list', current: [0, 0], at: 0, total: 30, next: [0, 30] },
    { name: 'the files a short list gained', current: [0, 30], at: 0, total: 35, next: [0, 35] },
    { name: 'the start of a long list', current: [0, 0], at: 0, total: 100_000, next: [0, 4_000] },
    { name: 'more below', current: [0, 4_000], at: 3_600, total: 100_000, next: [1_600, 5_600] },
    { name: 'more above', current: [1_600, 5_600], at: 2_000, total: 100_000, next: [0, 4_000] },
    {
      name: 'a file far away',
      current: [0, 4_000],
      at: 90_000,
      total: 100_000,
      next: [88_000, 92_000],
    },
    { name: 'the end', current: [0, 4_000], at: 99_990, total: 100_000, next: [96_000, 100_000] },
    {
      name: 'a list that got shorter',
      current: [96_000, 100_000],
      at: 50,
      total: 60,
      next: [0, 60],
    },
  ])('takes $name', ({ current: [from, to], at, total, next }) => {
    expect(feedRange({ from, to }, band(at), total)).toEqual({ from: next[0], to: next[1] })
  })

  it.each([
    { name: 'in the middle', range: { from: 1_600, to: 5_600 }, at: 3_000, total: 100_000 },
    { name: 'at the start', range: { from: 0, to: 4_000 }, at: 10, total: 100_000 },
    { name: 'at the end', range: { from: 96_000, to: 100_000 }, at: 99_990, total: 100_000 },
    { name: 'in a short list', range: { from: 0, to: 30 }, at: 29, total: 30 },
  ])('stays the same $name', ({ range, at, total }) => {
    expect(feedRange(range, band(at), total)).toBe(range)
  })

  it('starts where it was left', () => {
    expect(rangeFrom(88_000, 100_000)).toEqual({ from: 88_000, to: 92_000 })
    expect(rangeFrom(88_000, 100)).toEqual({ from: 0, to: 100 })
  })
})
