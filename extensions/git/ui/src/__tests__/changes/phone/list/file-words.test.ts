import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { placeOf, sentenceOf } from '@/changes/phone/list/file-words'

describe('placeOf', () => {
  it.each([
    ['src/a/b.ts', 'b.ts', 'src/a'],
    ['README.md', 'README.md', ''],
    ['vendor/lib/', 'lib/', 'vendor'],
  ])('splits %s into a name and the folder under it', (path, name, folder) => {
    expect(placeOf(path)).toEqual({ name, folder })
  })
})

describe('sentenceOf', () => {
  const NOTHING = { threads: 0, viewed: false }

  it.each([
    [
      'a changed file',
      listed('src/a.ts', { additions: 6, deletions: 2 }),
      NOTHING,
      'a.ts, in src, 6 lines added, 2 removed',
    ],
    [
      'one line of a file at the root',
      listed('a.ts', { additions: 1 }),
      NOTHING,
      'a.ts, 1 line added',
    ],
    [
      'only removals',
      listed('a.ts', { additions: 0, deletions: 3 }),
      NOTHING,
      'a.ts, 3 lines removed',
    ],
    [
      'a new file',
      listed('a.ts', { status: 'untracked', additions: 2 }),
      NOTHING,
      'a.ts, new, 2 lines added',
    ],
    [
      'a deleted file',
      listed('a.ts', { status: 'deleted', additions: 0, deletions: 1 }),
      NOTHING,
      'a.ts, deleted, 1 line removed',
    ],
    [
      'a renamed file with nothing else changed',
      listed('b.ts', { status: 'renamed', oldPath: 'old/a.ts', additions: 0 }),
      NOTHING,
      'b.ts, renamed from old/a.ts',
    ],
    [
      'a file seen and commented on',
      listed('a.ts', { additions: 0 }),
      { threads: 2, viewed: true },
      'a.ts, 2 comments, viewed',
    ],
    [
      'one comment',
      listed('a.ts', { additions: 0 }),
      { threads: 1, viewed: false },
      'a.ts, 1 comment',
    ],
  ])('says %s in one sentence', (_name, file, about, sentence) => {
    expect(sentenceOf(file, about)).toBe(sentence)
  })
})
