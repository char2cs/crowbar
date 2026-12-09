import { describe, expect, it } from 'vitest'
import { classNames } from '@/review/components/controls/class-names'

type Name = string | false | null | undefined

interface Case {
  names: Name[]
  joined: string
}

const CASES: Case[] = [
  { names: ['a', 'b'], joined: 'a b' },
  { names: ['a', false, null, undefined, 'b'], joined: 'a b' },
  { names: [false, undefined], joined: '' },
]

describe('classNames', () => {
  it.each(CASES)('joins the truthy names of $names', ({ names, joined }) => {
    expect(classNames(...names)).toBe(joined)
  })
})
