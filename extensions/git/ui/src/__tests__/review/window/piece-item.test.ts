import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { onePiece } from '@/__tests__/__fixtures__/piece'
import type { ReviewAnnotation } from '@/review/annotation/review-annotation'
import { placeholderDiff } from '@/review/placeholder/placeholder-diff'
import { pieceItem, showsDiff } from '@/review/window/piece-item'

const HUNK = { oldStart: 1, oldLines: 2, newStart: 1, newLines: 3 }

function diffWith(count: number) {
  return placeholderDiff(onePiece(listed('a.ts', { hunks: Array(count).fill(HUNK) })))
}

const COMMENT: ReviewAnnotation = { side: 'additions', lineNumber: 1, metadata: {} as never }

const CONTENT = { id: 'a.ts', fileDiff: diffWith(1), annotations: [COMMENT], collapsed: false }

const SHOWN = pieceItem(undefined, CONTENT, 1)

describe('pieceItem', () => {
  it.each([
    { name: 'the same content', over: {}, kept: true },
    { name: 'an equal placeholder', over: { fileDiff: diffWith(1) }, kept: true },
    { name: 'an equal comment', over: { annotations: [{ ...COMMENT }] }, kept: true },
    { name: 'another diff', over: { fileDiff: diffWith(2) }, kept: false },
    { name: 'a comment less', over: { annotations: [] }, kept: false },
    { name: 'a comment more', over: { annotations: [COMMENT, COMMENT] }, kept: false },
    {
      name: 'a comment on another line',
      over: { annotations: [{ ...COMMENT, lineNumber: 2 }] },
      kept: false,
    },
    { name: 'a collapsed file', over: { collapsed: true }, kept: false },
  ])('keeps what is shown for $name: $kept', ({ over, kept }) => {
    const next = pieceItem(SHOWN, { ...CONTENT, ...over }, 2)
    expect(next === SHOWN).toBe(kept)
    expect(next.version).toBe(kept ? 1 : 2)
  })

  it('shows no diff before there is an item', () => {
    expect(showsDiff(undefined, CONTENT.fileDiff)).toBe(false)
  })
})
