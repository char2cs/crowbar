import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { onePiece, partPiece } from '@/__tests__/__fixtures__/piece'
import { isSamePlaceholder, placeholderDiff } from '@/review/placeholder/placeholder-diff'

const PART = {
  offset: 20,
  lines: 30,
  oldStart: 50,
  newStart: 61,
  context: 4,
  added: 10,
  removed: 6,
}

describe('placeholderDiff', () => {
  it('lays one hunk per listed hunk with the unchanged lines before it', () => {
    const hunks = [
      { oldStart: 1, oldLines: 3, newStart: 1, newLines: 5 },
      { oldStart: 20, oldLines: 2, newStart: 22, newLines: 2 },
    ]
    const diff = placeholderDiff(
      onePiece(listed('a.ts', { additions: 4, deletions: 2, hunks, oldPath: 'was.ts' })),
    )

    expect([diff.name, diff.prevName, diff.isPartial]).toEqual(['a.ts', 'was.ts', true])
    expect(diff.hunks.map((h) => h.collapsedBefore)).toEqual([0, 16])
    expect(diff.hunks.map((h) => h.hunkSpecs)).toEqual(['@@ -1,3 +1,5 @@', '@@ -20,2 +22,2 @@'])
    expect(diff.unifiedLineCount).toBe(diff.hunks.reduce((sum, h) => sum + h.unifiedLineCount, 0))
  })

  it('reserves room for the hunks the list leaves out', () => {
    const hunks = [{ oldStart: 1, oldLines: 0, newStart: 1, newLines: 10 }]
    const diff = placeholderDiff(
      onePiece(listed('big.js', { additions: 100, isPartial: true, hunks })),
    )

    expect(diff.hunks.map((hunk) => hunk.additionLines)).toEqual([10, 90])
  })

  it('takes exactly the room of its part of a long file', () => {
    const [first, second] = [1, 2].map((number) => placeholderDiff(partPiece(PART, number)))

    expect(second.hunks).toHaveLength(1)
    expect(second.hunks[0]).toMatchObject({ deletionStart: 50, additionStart: 61 })
    expect([second.unifiedLineCount, second.splitLineCount]).toEqual([20, 14])
    expect(first.hunks[0].collapsedBefore).toBe(49)
    expect(second.hunks[0].collapsedBefore).toBe(0)
  })

  it.each([
    { status: 'added', type: 'new', partType: 'new' },
    { status: 'untracked', type: 'new', partType: 'new' },
    { status: 'deleted', type: 'deleted', partType: 'deleted' },
    { status: 'renamed', type: 'rename-changed', partType: 'rename-pure' },
    { status: 'modified', type: 'change', partType: 'rename-pure' },
  ] as const)('types a $status file so that only a whole one can expand', (tc) => {
    const { status } = tc
    expect(placeholderDiff(onePiece(listed('a.ts', { status }))).type).toBe(tc.type)
    expect(placeholderDiff(partPiece(PART, 2, { status })).type).toBe(tc.partType)
  })
})

describe('isSamePlaceholder', () => {
  const shown = placeholderDiff(partPiece(PART, 2))

  it.each([
    { name: 'the same shape', next: placeholderDiff(partPiece(PART, 2)), same: true },
    {
      name: 'more lines',
      next: placeholderDiff(partPiece({ ...PART, added: 11 }, 2)),
      same: false,
    },
    {
      name: 'another kind of change',
      next: placeholderDiff(partPiece(PART, 2, { status: 'added' })),
      same: false,
    },
  ])('for $name is $same', ({ next, same }) => {
    expect(isSamePlaceholder(shown, next)).toBe(same)
  })

  it('never takes a loaded diff for its placeholder', () => {
    const loaded = { ...shown, additionLines: ['a'] }
    expect(isSamePlaceholder(loaded, shown)).toBe(false)
    expect(isSamePlaceholder(shown, loaded)).toBe(false)
  })
})
