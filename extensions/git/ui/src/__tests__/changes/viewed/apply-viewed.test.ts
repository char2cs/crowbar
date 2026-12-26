import { describe, expect, it } from 'vitest'
import { withMarks, withoutMarks } from '@/changes/viewed/apply-viewed'

const MARKS = [
  { path: 'a.ts', signature: 'new' },
  { path: 'b.ts', signature: 'b' },
]

describe('viewed marks', () => {
  it('marking replaces the signature of a touched path and keeps the rest', () => {
    expect(withMarks({ 'a.ts': 'old', 'c.ts': 'c' }, MARKS)).toEqual({
      'a.ts': 'new',
      'b.ts': 'b',
      'c.ts': 'c',
    })
  })

  it('clearing drops only the touched paths', () => {
    expect(withoutMarks({ 'a.ts': 'old', 'c.ts': 'c' }, MARKS)).toEqual({ 'c.ts': 'c' })
  })
})
