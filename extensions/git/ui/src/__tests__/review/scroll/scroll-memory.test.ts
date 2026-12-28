import { describe, expect, it } from 'vitest'
import { ScrollMemory } from '@/review/scroll/scroll-memory'

function place(offset: number) {
  return { id: 'a.ts', offset }
}

describe('ScrollMemory', () => {
  it('recalls the last place of a key and nothing for an unknown one', () => {
    const memory = new ScrollMemory()

    memory.remember('a', place(-40))
    memory.remember('a', place(-90))

    expect(memory.recall('a')).toEqual(place(-90))
    expect(memory.recall('b')).toBeUndefined()
  })

  it('forgets the oldest key once too many are kept', () => {
    const memory = new ScrollMemory()

    Array.from({ length: 51 }, (_, index) => memory.remember(`k${index}`, place(index)))

    expect(memory.recall('k0')).toBeUndefined()
    expect(memory.recall('k1')).toEqual(place(1))
    expect(memory.recall('k50')).toEqual(place(50))
  })
})
