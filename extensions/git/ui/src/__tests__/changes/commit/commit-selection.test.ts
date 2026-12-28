import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { commitSelection, countChosen } from '@/changes/commit/commit-selection'

const RENAMED = listed('new.ts', { status: 'renamed', oldPath: 'old.ts' })

const A = listed('a.ts')

describe('commitSelection', () => {
  it.each([
    { name: 'every file', files: [A, listed('b.ts')], skip: [], paths: ['a.ts', 'b.ts'], out: [] },
    {
      name: 'all but one',
      files: [A, listed('b.ts')],
      skip: ['a.ts'],
      paths: ['b.ts'],
      out: ['a.ts'],
    },
    { name: 'no file that is gone', files: [A], skip: ['gone.ts'], paths: ['a.ts'], out: [] },
    {
      name: 'both names of a rename',
      files: [RENAMED],
      skip: [],
      paths: ['new.ts', 'old.ts'],
      out: [],
    },
    {
      name: 'a rename left out',
      files: [A, RENAMED],
      skip: ['new.ts'],
      paths: ['a.ts'],
      out: ['new.ts', 'old.ts'],
    },
    {
      name: 'a rename whose old name is a file again',
      files: [RENAMED, listed('old.ts', { status: 'untracked' })],
      skip: ['old.ts'],
      paths: ['new.ts'],
      out: ['old.ts'],
    },
  ])('takes $name', ({ files, skip, paths, out }) => {
    const skipped = new Set(skip)
    expect(commitSelection(files, skipped)).toEqual({ paths, skipped: out })
    expect(countChosen(files, skipped)).toBe(files.filter(({ path }) => !skipped.has(path)).length)
  })
})
