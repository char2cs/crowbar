import { describe, expect, it } from 'vitest'
import { changesOf, withChange } from '@/viewed/viewed-change'

const MARKS = [
  { path: 'a.ts', signature: 'new' },
  { path: 'b.ts', signature: 'b' },
]

describe('withChange', () => {
  it.each([
    {
      name: 'marking replaces the signature of a touched path and keeps the rest',
      viewed: true,
      expected: { 'a.ts': 'new', 'b.ts': 'b', 'c.ts': 'c' },
    },
    { name: 'clearing drops only the touched paths', viewed: false, expected: { 'c.ts': 'c' } },
  ])('$name', ({ viewed, expected }) => {
    const before = new Map([
      ['a.ts', 'old'],
      ['c.ts', 'c'],
    ])

    const after = withChange(before, { marks: MARKS, viewed })

    expect(Object.fromEntries(after)).toEqual(expected)
    expect(before.get('a.ts')).toBe('old')
  })
})

describe('changesOf', () => {
  it('reads what git announced', () => {
    const changed = { workspace: 'o', marked: { 'a.ts': 's' }, cleared: ['b.ts'] }

    const after = changesOf(changed).reduce(withChange, new Map([['b.ts', 'b']]))

    expect(Object.fromEntries(after)).toEqual({ 'a.ts': 's' })
  })
})
