import { describe, expect, it } from 'vitest'
import { createdInstant } from '@/lib/store/created-instant'

const ZERO = Date.parse('0001-01-01T00:00:00Z')

describe('createdInstant', () => {
  it.each([
    { name: 'parses an ISO instant', input: '2026-01-02T03:04:05Z', expected: 1767323045000 },
    { name: 'falls back to the zero time when missing', input: undefined, expected: ZERO },
    { name: 'falls back to the zero time when empty', input: '', expected: ZERO },
    { name: 'falls back to the zero time when unparsable', input: 'later', expected: ZERO },
  ])('$name', ({ input, expected }) => {
    expect(createdInstant(input)).toBe(expected)
  })
})
