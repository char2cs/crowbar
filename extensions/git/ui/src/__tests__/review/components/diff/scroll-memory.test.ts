import { describe, expect, it } from 'vitest'
import { ScrollMemory } from '@/review/components/diff/scroll-memory'

describe('ScrollMemory', () => {
  it('recalls the last offset of a key and zero for an unknown one', () => {
    const memory = new ScrollMemory()

    memory.remember('a', 40)
    memory.remember('a', 90)

    expect(memory.recall('a')).toBe(90)
    expect(memory.recall('b')).toBe(0)
  })

  it('forgets the oldest key once too many are kept', () => {
    const memory = new ScrollMemory()

    Array.from({ length: 51 }, (_, index) => memory.remember(`k${index}`, index + 1))

    expect(memory.recall('k0')).toBe(0)
    expect(memory.recall('k1')).toBe(2)
    expect(memory.recall('k50')).toBe(51)
  })
})
