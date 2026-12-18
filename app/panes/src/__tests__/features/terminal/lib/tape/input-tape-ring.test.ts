import { describe, expect, it } from 'vitest'
import { InputTapeRing } from '@/features/terminal/lib/tape/input-tape-ring'
import type { InputTapeEntry } from '@/features/terminal/lib/tape/input-tape-entry'

const CAPACITY = 20_000

const entry = (t: number): InputTapeEntry => ({ t, kind: 'send', label: `k${t}` })

describe('InputTapeRing', () => {
  it.each([
    {
      name: 'keeps entries in push order and reports nothing dropped below capacity',
      pushed: 2,
      dropped: 0,
      length: 2,
      first: 0,
    },
    {
      name: 'overwrites the oldest entries once full and counts them as dropped',
      pushed: CAPACITY + 3,
      dropped: 3,
      length: CAPACITY,
      first: 3,
    },
  ])('$name', ({ pushed, dropped, length, first }) => {
    const ring = new InputTapeRing()
    for (let t = 0; t < pushed; t++) ring.push(entry(t))

    const dump = ring.dump()
    expect(dump.dropped).toBe(dropped)
    expect(dump.entries).toHaveLength(length)
    expect(dump.entries[0]).toEqual(entry(first))
    expect(dump.entries[length - 1]).toEqual(entry(first + length - 1))
  })

  it('forgets everything on clear', () => {
    const ring = new InputTapeRing()
    for (let t = 0; t < CAPACITY + 1; t++) ring.push(entry(t))
    ring.clear()

    expect(ring.dump()).toEqual({ dropped: 0, entries: [] })
  })
})
