import { describe, expect, it } from 'vitest'
import { listWithLongFile } from '@/__tests__/__fixtures__/long-file'

describe('PieceList', () => {
  it('finds each piece by its id', () => {
    const list = listWithLongFile()
    list.pieces.forEach((piece, at) => {
      expect(list.indexOf(piece.id)).toBe(at)
      expect(list.get(piece.id)).toBe(piece)
    })
    expect(list.pieces).toHaveLength(5)
  })

  it.each(['gone.ts', 'a.ts\u00002'])('knows no piece %j', (id) => {
    expect(listWithLongFile().get(id)).toBeUndefined()
  })

  it.each([
    { name: 'the file itself', line: undefined, number: 1 },
    { name: 'a line of the first part', line: { number: 99, side: 'new' }, number: 1 },
    { name: 'the first line of a part', line: { number: 100, side: 'new' }, number: 2 },
    { name: 'a line of the last part', line: { number: 5_000, side: 'new' }, number: 3 },
    { name: 'an old line', line: { number: 60, side: 'old' }, number: 2 },
    { name: 'a line above everything', line: { number: 0, side: 'new' }, number: 1 },
  ] as const)('finds the piece with $name', ({ line, number }) => {
    expect(listWithLongFile().at({ path: 'b.json', line })?.number).toBe(number)
  })

  it('finds nothing in a file that is not listed', () => {
    expect(listWithLongFile().at({ path: 'gone.ts' })).toBeUndefined()
  })
})
