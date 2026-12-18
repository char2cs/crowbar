import { describe, expect, it } from 'vitest'
import { getFileStatus } from '@/review/file/summary/file-change-status'
import type { GitDiff } from '@/review/file/git-diff'

function diff(over: Partial<GitDiff>): GitDiff {
  return { file_path: 'a', is_new: false, is_deleted: false, is_renamed: false, lines: [], ...over }
}

describe('getFileStatus', () => {
  it.each([
    [{ is_new: true }, 'added'],
    [{ is_deleted: true }, 'deleted'],
    [{ is_renamed: true }, 'renamed'],
    [{}, 'modified'],
  ])('reads %j as %s', (over, status) => {
    expect(getFileStatus(diff(over))).toBe(status)
  })
})
