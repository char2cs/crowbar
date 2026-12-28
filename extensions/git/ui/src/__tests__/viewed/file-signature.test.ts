import { describe, expect, it } from 'vitest'
import type { ListedFile } from '@/listing/listed-file'
import { isViewed, markOf } from '@/viewed/file-signature'

const BASE: ListedFile = {
  path: 'a.ts',
  status: 'modified',
  additions: 3,
  deletions: 1,
  hunks: [],
  isPartial: false,
  isBinary: false,
}

describe('file signature', () => {
  it.each([
    { name: 'a change', over: {}, signature: 'M||3|1' },
    { name: 'a new file', over: { status: 'added' }, signature: 'A||3|1' },
    { name: 'a file git does not know', over: { status: 'untracked' }, signature: 'A||3|1' },
    { name: 'a deletion', over: { status: 'deleted' }, signature: 'D||3|1' },
    { name: 'a rename', over: { status: 'renamed', oldPath: 'b.ts' }, signature: 'R|b.ts|3|1' },
  ] as const)('of $name', ({ over, signature }) => {
    expect(markOf({ ...BASE, ...over })).toEqual({ path: 'a.ts', signature })
  })

  it.each([
    { name: 'the same file', over: {}, viewed: true },
    { name: 'more additions', over: { additions: 4 }, viewed: false },
    { name: 'fewer deletions', over: { deletions: 0 }, viewed: false },
    { name: 'a deletion', over: { status: 'deleted' }, viewed: false },
    { name: 'another path', over: { path: 'b.ts' }, viewed: false },
  ] as const)('$name is viewed: $viewed', ({ over, viewed }) => {
    const marks = new Map([['a.ts', markOf(BASE).signature]])

    expect(isViewed(marks, { ...BASE, ...over })).toBe(viewed)
  })
})
