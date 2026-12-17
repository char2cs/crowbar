import { describe, expect, it } from 'vitest'
import {
  collectLoadedFilesInDirectory,
  collectLocalFilesInDirectory,
  getPathBaseName,
} from '@/features/file-explorer/lib/open-all'
import type { FileEntry } from '@/features/file-system/types/file-entry'

const tree: FileEntry[] = [
  {
    name: 'src',
    path: 'src',
    isDir: true,
    children: [
      { name: 'a.ts', path: 'src/a.ts' },
      {
        name: 'lib',
        path: 'src/lib',
        isDir: true,
        children: [{ name: 'b.ts', path: 'src/lib/b.ts' }],
      },
    ],
  },
  { name: 'README.md', path: 'README.md' },
]

describe('collectLoadedFilesInDirectory', () => {
  it.each([
    {
      name: 'the whole tree for the absolute root path',
      directory: '/repos/r1',
      root: '/repos/r1',
      expected: ['src/a.ts', 'src/lib/b.ts', 'README.md'],
    },
    {
      name: 'the whole tree for an empty path',
      directory: '',
      root: '/repos/r1',
      expected: ['src/a.ts', 'src/lib/b.ts', 'README.md'],
    },
    { name: 'one directory', directory: 'src/lib', root: '/r', expected: ['src/lib/b.ts'] },
    { name: 'nothing for a file', directory: 'README.md', root: '/r', expected: [] },
    { name: 'nothing for an unknown path', directory: 'nope', root: '/r', expected: [] },
  ])('walks $name', ({ directory, root, expected }) => {
    expect(collectLoadedFilesInDirectory(tree, directory, root)).toEqual(expected)
  })
})

describe('collectLocalFilesInDirectory', () => {
  const disk: Record<string, Array<{ path: string; is_dir: boolean }>> = {
    src: [
      { path: 'src/a.ts', is_dir: false },
      { path: 'src/.DS_Store', is_dir: false },
      { path: 'src/.cache', is_dir: true },
      { path: 'src/lib', is_dir: true },
    ],
    'src/lib': [{ path: 'src/lib/b.ts', is_dir: false }],
    'src/.cache': [{ path: 'src/.cache/x', is_dir: false }],
  }
  const read = async (path: string) => disk[path] ?? []

  it('recurses into directories, skipping .DS_Store and what isVisible rejects', async () => {
    const files = await collectLocalFilesInDirectory(
      'src',
      read,
      (_p, name) => !name.startsWith('.'),
    )
    expect(files.sort()).toEqual(['src/a.ts', 'src/lib/b.ts'])
  })

  it('propagates read failures so the caller can fall back to the loaded tree', async () => {
    await expect(
      collectLocalFilesInDirectory(
        'src',
        () => Promise.reject(new Error('down')),
        () => true,
      ),
    ).rejects.toThrow('down')
  })
})

describe('getPathBaseName', () => {
  it('takes the last segment, ignoring trailing separators', () => {
    expect(getPathBaseName('a/b/c.ts')).toBe('c.ts')
    expect(getPathBaseName('a\\b\\')).toBe('b')
    expect(getPathBaseName('/')).toBe('/')
  })
})
