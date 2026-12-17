import { describe, expect, it } from 'vitest'
import { InputTapeRing } from '@/features/terminal/lib/input-tape-ring'
import type { InputTapeEntry } from '@/features/terminal/lib/input-tape-entry'

const CAPACITY = 20_000

const entry = (t: number): InputTapeEntry => ({ t, kind: 'send', label: `k${t}` })

describe('InputTapeRing', () => {
  it('keeps entries in push order and reports nothing dropped below capacity', () => {
    const ring = new InputTapeRing()
    ring.push(entry(1))
    ring.push(entry(2))

    expect(ring.dump()).toEqual({ dropped: 0, entries: [entry(1), entry(2)] })
  })

  it('overwrites the oldest entries once full and counts them as dropped', () => {
    const ring = new InputTapeRing()
    for (let t = 0; t < CAPACITY + 3; t++) ring.push(entry(t))

    const { dropped, entries } = ring.dump()
    expect(dropped).toBe(3)
    expect(entries).toHaveLength(CAPACITY)
    expect(entries[0]).toEqual(entry(3))
    expect(entries[CAPACITY - 1]).toEqual(entry(CAPACITY + 2))
  })

  it('forgets everything on clear', () => {
    const ring = new InputTapeRing()
    for (let t = 0; t < CAPACITY + 1; t++) ring.push(entry(t))
    ring.clear()

    expect(ring.dump()).toEqual({ dropped: 0, entries: [] })
  })
})
