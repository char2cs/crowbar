import { describe, expect, it } from 'vitest'
import { conflictNote } from '@/changes/merge/note/conflict-note'

describe('conflictNote', () => {
  it.each([
    ['main', 'Conflicts with main — resolve them first.'],
    [null, 'Conflicts with the parent — resolve them first.'],
  ])('names %s', (parent, text) => {
    expect(conflictNote(parent)).toBe(text)
  })
})
