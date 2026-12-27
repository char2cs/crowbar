import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { LONG } from '@/__tests__/__fixtures__/long-file'
import { pathOfPiece, piecesOf } from '@/review/piece/pieces-of'

describe('piecesOf', () => {
  it.each([
    { name: 'a short file', file: listed('a.ts'), viewed: false, numbers: [1], parts: 0 },
    { name: 'a long file', file: LONG, viewed: false, numbers: [1, 2, 3], parts: 3 },
    { name: 'a viewed long file', file: LONG, viewed: true, numbers: [1], parts: 0 },
  ])('cuts $name into $numbers', ({ file, viewed, numbers, parts }) => {
    const pieces = piecesOf({ file, viewed })

    expect(pieces.map((piece) => piece.number)).toEqual(numbers)
    expect(pieces.every((piece) => piece.count === numbers.length)).toBe(true)
    expect(pieces.filter((piece) => piece.part)).toHaveLength(parts)
  })

  it('gives each piece an own id that leads back to the file', () => {
    const ids = piecesOf({ file: LONG, viewed: false }).map((piece) => piece.id)
    expect(new Set(ids).size).toBe(3)
    expect(ids.map(pathOfPiece)).toEqual(['b.json', 'b.json', 'b.json'])
    expect(ids[0]).toBe('b.json')
  })
})
