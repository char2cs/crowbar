import { describe, expect, it } from 'vitest'
import { listWithLongFile } from '@/__tests__/__fixtures__/long-file'
import { annotationsOf } from '@/review/piece/piece-annotations'

describe('annotationsOf', () => {
  it('gives each part the comments on its own lines', () => {
    const list = listWithLongFile()
    const comments = [3, 150, 250].map((lineNumber) => ({
      side: 'additions' as const,
      lineNumber,
      metadata: { filePath: 'b.json', side: 'new' as const, lineNumber } as never,
    }))
    const byPath = new Map([['b.json', comments]])

    const held = list.pieces.map((piece) =>
      annotationsOf(piece, list, byPath).map((comment) => comment.lineNumber),
    )

    expect(held).toEqual([[], [3], [150], [250], []])
  })
})
