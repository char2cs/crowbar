import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { onePiece, partPiece } from '@/__tests__/__fixtures__/piece'
import { parsePiece } from '@/review/window/load/parse-piece'

const TEXT = [
  'diff --git "a/caf\\303\\251" "b/caf\\303\\251"',
  '--- "a/caf\\303\\251"',
  '+++ "b/caf\\303\\251"',
  '@@ -101,2 +101,2 @@',
  ' one',
  '-two',
  '+TWO',
  '@@ -201 +201 @@',
  '-a',
  '+b',
  '',
].join('\n')

const PART = { offset: 9, lines: 7, oldStart: 101, newStart: 101, context: 1, added: 2, removed: 2 }

function patch(text = TEXT, whole = false) {
  return { text, whole, cacheKey: 'k' }
}

describe('parsePiece', () => {
  it('names a diff after the file, not after the quoted name git writes', () => {
    const diff = parsePiece(onePiece(listed('café', { oldPath: 'thé' })), patch())

    expect(diff).toMatchObject({ name: 'café', prevName: 'thé', type: 'change' })
  })

  it.each([
    { name: 'a patch holding the whole file leaves nothing to reveal', whole: true },
    { name: 'a patch holding some of the file can reveal more', whole: false },
  ])('$name', ({ whole }) => {
    expect(parsePiece(onePiece(listed('a.ts')), patch(TEXT, whole))?.isPartial).toBe(!whole)
  })

  it('counts the unchanged lines before the first part, and none before a later one', () => {
    const [first, later] = [1, 2].map((number) => parsePiece(partPiece(PART, number), patch()))

    expect(first?.hunks.map((hunk) => hunk.collapsedBefore)).toEqual([100, 98])
    expect(later?.hunks.map((hunk) => hunk.collapsedBefore)).toEqual([0, 98])
    expect(later?.hunks.map((hunk) => hunk.unifiedLineStart)).toEqual([0, 101])
    expect(first?.hunks.map((hunk) => hunk.unifiedLineStart)).toEqual([100, 201])
    expect(Number(first?.unifiedLineCount) - Number(later?.unifiedLineCount)).toBe(100)
    expect(later?.type).toBe('rename-pure')
  })

  it.each(['', 'garbage'])('gives nothing for %j', (text) => {
    expect(parsePiece(onePiece(listed('a.ts')), patch(text))).toBeUndefined()
  })
})
