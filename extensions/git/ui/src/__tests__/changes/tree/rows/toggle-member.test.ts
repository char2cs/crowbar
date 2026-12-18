import { describe, expect, it } from 'vitest'
import { toggleMember } from '@/changes/tree/rows/toggle-member'

describe('toggleMember', () => {
  it.each([
    [[], 'a', ['a']],
    [['a'], 'a', []],
    [['a', 'b'], 'c', ['a', 'b', 'c']],
  ])('%j toggling %s gives %j', (members, value, expected) => {
    const original = new Set(members)
    expect([...toggleMember(original, value)]).toEqual(expected)
    expect([...original]).toEqual(members)
  })
})
