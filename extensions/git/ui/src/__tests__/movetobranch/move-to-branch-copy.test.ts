import { describe, expect, it } from 'vitest'
import { changedFilesLine } from '@/movetobranch/move-to-branch-copy'

describe('changedFilesLine', () => {
  it.each([
    [1, '1 uncommitted file stays where it is.'],
    [3, '3 uncommitted files stay where they are.'],
  ])('says what becomes of %i files', (files, line) => {
    expect(changedFilesLine(files)).toBe(line)
  })
})
