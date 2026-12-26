import { describe, expect, it } from 'vitest'
import { roundToTenth } from '@/lib/styling/round-to-tenth'

describe('roundToTenth', () => {
  it.each([
    { name: 'keeps a tenth', value: 1.1, expected: 1.1 },
    { name: 'rounds down below the midpoint', value: 1.24, expected: 1.2 },
    { name: 'rounds up above the midpoint', value: 1.26, expected: 1.3 },
    { name: 'keeps integers', value: 3, expected: 3 },
  ])('$name', ({ value, expected }) => {
    expect(roundToTenth(value)).toBe(expected)
  })
})
