import { describe, expect, it } from 'vitest'
import type { FileOutline } from '@/review/file/file-outline'
import {
  buildPlaceholderFileDiff,
  parseSingleFilePatch,
  partitionReviewFiles,
  patchCacheKey,
  signatureOf,
} from '@/review/window/review-placeholder'
import { PATCH_LINE_CAP } from '@/review/window/plan/patch-window'
import type { GitDiff } from '@/review/file/git-diff'

function file(path: string, over: Partial<GitDiff> = {}): GitDiff {
  return {
    file_path: path,
    is_new: false,
    is_deleted: false,
    is_renamed: false,
    lines: [],
    ...over,
  }
}

function outline(path: string, over: Partial<FileOutline> = {}): FileOutline {
  return { path, hunks: [], isPartial: false, isBinary: false, ...over }
}

describe('partitionReviewFiles', () => {
  it.each([
    ['a text file', file('a.ts'), undefined, 'diff'],
    [
      'a binary image by outline',
      file('logo.png'),
      outline('logo.png', { isBinary: true }),
      'image',
    ],
    [
      'a binary non-image by outline',
      file('data.bin'),
      outline('data.bin', { isBinary: true }),
      'binary',
    ],
    ['a binary flag without outline', file('data.bin', { is_binary: true }), undefined, 'binary'],
    [
      'an image flagged by the file',
      file('x.dat', { is_binary: true, is_image: true }),
      undefined,
      'image',
    ],
  ])('classifies %s', (_name, changed, shape, kind) => {
    const [entry] = partitionReviewFiles([changed], shape ? [shape] : [])

    expect(entry.kind).toBe(kind)
    expect(entry.path).toBe(changed.file_path)
  })

  it('keeps the first outline for a path and the file order', () => {
    const first = outline('a.ts', { isPartial: true })
    const entries = partitionReviewFiles([file('b.ts'), file('a.ts')], [first, outline('a.ts')])

    expect(entries.map((e) => e.path)).toEqual(['b.ts', 'a.ts'])
    expect(entries[1].outline).toBe(first)
  })
})

describe('buildPlaceholderFileDiff', () => {
  const shapes = [
    { oldStart: 1, oldLines: 3, newStart: 1, newLines: 5 },
    { oldStart: 20, oldLines: 2, newStart: 22, newLines: 2 },
  ]

  it('keeps both modes of a file whose mode changed', () => {
    const diff = buildPlaceholderFileDiff(
      file('run.sh'),
      outline('run.sh', { oldMode: '100644', newMode: '100755' }),
    )

    expect([diff.prevMode, diff.mode]).toEqual(['100644', '100755'])
  })

  it('lays one hunk per outline shape with the collapsed gap before it', () => {
    const diff = buildPlaceholderFileDiff(
      file('a.ts', { additions: 4, deletions: 2 }),
      outline('a.ts', { hunks: shapes }),
    )

    expect(diff.name).toBe('a.ts')
    expect(diff.isPartial).toBe(true)
    expect(diff.hunks.map((h) => h.collapsedBefore)).toEqual([0, 16])
    expect(diff.hunks.map((h) => h.hunkSpecs)).toEqual(['@@ -1,3 +1,5 @@', '@@ -20,2 +22,2 @@'])
    expect(diff.unifiedLineCount).toBe(diff.hunks.reduce((sum, h) => sum + h.unifiedLineCount, 0))
  })

  it.each([
    [file('n.ts', { is_new: true }), 'new'],
    [file('d.ts', { is_deleted: true }), 'deleted'],
    [file('r.ts', { is_renamed: true }), 'rename-changed'],
    [file('m.ts'), 'change'],
  ])('types %s as %s', (changed, type) => {
    expect(buildPlaceholderFileDiff(changed, undefined).type).toBe(type)
  })

  it('names the previous path only when it differs', () => {
    const renamed = buildPlaceholderFileDiff(file('new.ts', { old_path: 'old.ts' }), undefined)
    const same = buildPlaceholderFileDiff(file('same.ts', { old_path: 'same.ts' }), undefined)

    expect(renamed.prevName).toBe('old.ts')
    expect(same.prevName).toBeUndefined()
  })

  it('reserves a tail hunk for the lines a partial outline leaves out', () => {
    const diff = buildPlaceholderFileDiff(
      file('big.js', { additions: 100, deletions: 0 }),
      outline('big.js', {
        isPartial: true,
        hunks: [{ oldStart: 1, oldLines: 0, newStart: 1, newLines: 10 }],
      }),
    )

    expect(diff.hunks).toHaveLength(2)
    expect(diff.hunks[1].additionLines).toBe(90)
  })

  it('never reserves more than the patch line cap', () => {
    const diff = buildPlaceholderFileDiff(
      file('huge.js', { additions: PATCH_LINE_CAP * 3, deletions: 0 }),
      outline('huge.js', {
        hunks: [{ oldStart: 1, oldLines: 0, newStart: 1, newLines: PATCH_LINE_CAP * 3 }],
      }),
    )

    expect(diff.unifiedLineCount).toBe(PATCH_LINE_CAP)
  })
})

describe('parseSingleFilePatch', () => {
  const patch = [
    'diff --git a/a.ts b/a.ts',
    '--- a/a.ts',
    '+++ b/a.ts',
    '@@ -1 +1 @@',
    '-a',
    '+b',
    '',
  ].join('\n')

  it('parses the first file of a patch', () => {
    expect(parseSingleFilePatch(patch, 'k1')?.name).toBe('a.ts')
  })

  it('gives nothing for text that is not a patch', () => {
    expect(parseSingleFilePatch('', 'k2')).toBeUndefined()
  })
})

describe('keys', () => {
  it('patchCacheKey ties workspace, commit, path and patch length together', () => {
    expect(patchCacheKey('ws', 'abc', 'a.ts', 'xyz')).toBe('ws:abc:a.ts:3')
    expect(patchCacheKey('ws', undefined, 'a.ts', '')).toBe('ws::a.ts:0')
  })

  it('signatureOf is stable for the same paths and differs when they change', () => {
    expect(signatureOf(['a', 'b'])).toBe(signatureOf(['a', 'b']))
    expect(signatureOf(['a', 'b'])).not.toBe(signatureOf(['b', 'a']))
    expect(signatureOf(['a', 'b']).startsWith('2:')).toBe(true)
  })
})
