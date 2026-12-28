import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { onePiece, partPiece } from '@/__tests__/__fixtures__/piece'
import { placeholderHunks } from '@/review/placeholder/placeholder-hunks'

const HUNK = { oldStart: 11, oldLines: 7, newStart: 11, newLines: 8 }

const PART = { offset: 0, lines: 9, oldStart: 41, newStart: 51, context: 4, added: 3, removed: 2 }

describe('placeholderHunks', () => {
  it.each([
    {
      name: 'a hunk, with the lines hidden above it',
      piece: onePiece(listed('a.ts', { additions: 2, deletions: 1, hunks: [HUNK] })),
      sizes: [[10, 9]],
    },
    {
      name: 'what a partial list leaves out, in one hunk at the end',
      piece: onePiece(
        listed('a.ts', { additions: 12, deletions: 1, hunks: [HUNK], isPartial: true }),
      ),
      sizes: [
        [10, 9],
        [0, 10],
      ],
    },
    { name: 'a first part', piece: partPiece(PART, 1), sizes: [[40, 9]] },
    {
      name: 'a later part, with nothing hidden above it',
      piece: partPiece(PART, 2),
      sizes: [[0, 9]],
    },
    { name: 'no hunks', piece: onePiece(listed('a.ts')), sizes: [] },
  ])('keeps the room of $name', ({ piece, sizes }) => {
    const hunks = placeholderHunks(piece)
    expect(hunks.map((hunk) => [hunk.collapsedBefore, hunk.unifiedLineCount])).toEqual(sizes)
  })
})
