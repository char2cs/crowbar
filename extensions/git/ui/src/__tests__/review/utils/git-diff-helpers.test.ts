import { describe, expect, it } from 'vitest'
import type { GitDiff } from '@/review/types/git-types'
import { getFileStatus, getImgSrc } from '@/review/utils/git-diff-helpers'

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

describe('getImgSrc', () => {
  it('builds a data url from base64 and none without it', () => {
    expect(getImgSrc('AAAA')).toBe('data:image/*;base64,AAAA')
    expect(getImgSrc(undefined)).toBeUndefined()
    expect(getImgSrc('')).toBeUndefined()
  })
})
