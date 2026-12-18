import { describe, expect, it } from 'vitest'
import { diffLines } from '@/features/agent/composer/code/line-diff'

const summary = (before: string, after: string) =>
  diffLines(before, after).map((line) => [line.tone, line.text, line.n])

describe('diffLines', () => {
  it('shows an unchanged text as nothing', () => {
    expect(diffLines('a\nb', 'a\nb')).toEqual([])
  })

  it.each([
    [
      'a replaced line',
      'old',
      'new',
      [
        ['del', 'old', 1],
        ['add', 'new', 1],
      ],
    ],
    ['an added line', '', 'new', [['add', 'new', 1]]],
    ['a removed line', 'old', '', [['del', 'old', 1]]],
    [
      'two lines for one',
      'x\ny',
      'z',
      [
        ['del', 'x', 1],
        ['del', 'y', 2],
        ['add', 'z', 1],
      ],
    ],
  ])('numbers %s', (_, before, after, expected) => {
    expect(summary(before, after)).toEqual(expected)
  })

  it('keeps unchanged lines around a change as context with their new numbers', () => {
    expect(summary('a\nb\nc', 'a\nB\nc')).toEqual([
      ['ctx', 'a', 1],
      ['del', 'b', 2],
      ['add', 'B', 2],
      ['ctx', 'c', 3],
    ])
  })

  it.each([
    ['inside a word', 'hello world', 'hello there', [6, 11], [6, 11]],
    ['at the front', 'abc', 'xbc', [0, 1], [0, 1]],
    ['with a shared tail', 'a1z', 'a22z', [1, 2], [1, 3]],
  ])('marks the changed span %s', (_, before, after, removed, added) => {
    const [del, add] = diffLines(before, after)

    expect([del.mark, add.mark]).toEqual([removed, added])
  })

  it('marks no span when the counts of removed and added lines differ', () => {
    const lines = diffLines('x\ny', 'z')

    expect(lines.every((line) => line.mark === undefined)).toBe(true)
  })

  it('treats a line break style as no difference in the text shown', () => {
    expect(diffLines('a\r\nb', 'a\r\nB').map((line) => line.text)).toEqual(['a', 'b', 'B'])
  })

  it('draws nothing for edits past the diff budget', () => {
    expect(diffLines('x'.repeat(150_000), 'y'.repeat(60_000))).toEqual([])
  })
})
