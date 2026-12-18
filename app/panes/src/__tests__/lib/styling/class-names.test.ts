import { describe, expect, it } from 'vitest'
import { cn } from '@/lib/styling/class-names'

describe('cn', () => {
  it.each([
    { name: 'joins class names', inputs: ['a', 'b'], expected: 'a b' },
    { name: 'drops falsy values', inputs: ['a', false, null, undefined, 'b'], expected: 'a b' },
    { name: 'lets the last conflicting utility win', inputs: ['p-2', 'p-4'], expected: 'p-4' },
    { name: 'resolves conditional objects', inputs: [{ a: true, b: false }], expected: 'a' },
  ])('$name', ({ inputs, expected }) => {
    expect(cn(...inputs)).toBe(expected)
  })
})
