import { describe, expect, it } from 'vitest'
import {
  applyViewedChange,
  fileSignature,
  isFileViewed,
  clearChange,
  markChange,
} from '@/review/viewed/viewed-signature'
import type { GitDiff } from '@/review/file/git-diff'

function file(path: string, over: Partial<GitDiff> = {}): GitDiff {
  return {
    file_path: path,
    is_new: false,
    is_deleted: false,
    is_renamed: false,
    lines: [],
    additions: 3,
    deletions: 1,
    ...over,
  }
}

describe('isFileViewed', () => {
  const base = file('a.ts')
  const viewed = { 'a.ts': fileSignature(base) }

  it.each([
    ['the same file', base, true],
    ['more additions', file('a.ts', { additions: 4 }), false],
    ['fewer deletions', file('a.ts', { deletions: 0 }), false],
    ['a deletion', file('a.ts', { is_deleted: true }), false],
    ['a rename', file('a.ts', { old_path: 'b.ts', is_renamed: true }), false],
    ['another path', file('other.ts'), false],
  ])('is %s viewed: %s', (_name, candidate, expected) => {
    expect(isFileViewed(viewed, candidate)).toBe(expected)
  })
})

describe('fileSignature', () => {
  it.each([
    [file('a.ts', { is_new: true }), 'A||3|1'],
    [file('a.ts', { is_deleted: true }), 'D||3|1'],
    [file('a.ts', { is_renamed: true, old_path: 'o.ts' }), 'R|o.ts|3|1'],
    [file('a.ts', { additions: undefined, deletions: undefined }), 'M||0|0'],
  ])('writes the change kind, source and counts', (candidate, signature) => {
    expect(fileSignature(candidate)).toBe(signature)
  })
})

describe('markChange and clearChange', () => {
  const files = [file('a.ts'), file('b.ts', { is_new: true })]
  const signed = [
    { path: 'a.ts', signature: 'M||3|1' },
    { path: 'b.ts', signature: 'A||3|1' },
  ]

  it.each([
    ['marks', markChange, true],
    ['clears', clearChange, false],
  ])('%s every file path with its signature', (_name, change, viewed) => {
    expect(change(files)).toEqual({ files: signed, viewed })
  })
})

describe('applyViewedChange', () => {
  const current = { 'a.ts': 'old', 'c.ts': 'keep' }

  it('marks files without touching the others or the input', () => {
    const next = applyViewedChange(current, {
      files: [
        { path: 'a.ts', signature: 'new' },
        { path: 'b.ts', signature: 'b' },
      ],
      viewed: true,
    })

    expect(next).toEqual({ 'a.ts': 'new', 'b.ts': 'b', 'c.ts': 'keep' })
    expect(current).toEqual({ 'a.ts': 'old', 'c.ts': 'keep' })
  })

  it('clears files', () => {
    const next = applyViewedChange(current, {
      files: [{ path: 'a.ts', signature: 'whatever' }],
      viewed: false,
    })

    expect(next).toEqual({ 'c.ts': 'keep' })
  })
})
