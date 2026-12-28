import { describe, expect, it } from 'vitest'
import { inPieces } from '@/listing/in-pieces'

describe('inPieces', () => {
  it.each([
    { name: 'nothing as one empty piece', count: 0, sizes: [0] },
    { name: 'a few in one piece', count: 3, sizes: [3] },
    { name: 'exactly one piece', count: 5_000, sizes: [5_000] },
    { name: 'many in several pieces', count: 12_001, sizes: [5_000, 5_000, 2_001] },
  ])('sends $name', ({ count, sizes }) => {
    const items = Array.from({ length: count }, (_, at) => at)

    const pieces = inPieces(items)

    expect(pieces.map((piece) => piece.length)).toEqual(sizes)
    expect(pieces.flat()).toEqual(items)
  })
})
