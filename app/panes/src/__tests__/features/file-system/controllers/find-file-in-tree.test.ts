import { describe, expect, it } from 'vitest'
import { findFileInTree } from '@/features/file-system/controllers/find-file-in-tree'
import type { AppFile } from '@/features/file-system/types/app-file'

const tree: AppFile[] = [
  {
    name: 'src',
    path: 'src',
    isDir: true,
    children: [
      { name: 'a.ts', path: 'src/a.ts', isDir: false },
      {
        name: 'utils',
        path: 'src/utils',
        isDir: true,
        children: [{ name: 'noop.ts', path: 'src/utils/noop.ts', isDir: false }],
      },
    ],
  },
  { name: 'README.md', path: 'README.md', isDir: false },
]

describe('findFileInTree', () => {
  it.each([
    { name: 'a top-level node', list: tree, path: 'README.md', found: 'README.md' },
    { name: 'a nested directory', list: tree, path: 'src/utils', found: 'utils' },
    { name: 'a deeply nested file', list: tree, path: 'src/utils/noop.ts', found: 'noop.ts' },
    { name: 'a path that is not in the tree', list: tree, path: 'src/missing.ts', found: null },
    { name: 'an empty tree', list: [], path: 'src', found: null },
  ])('finds $name', ({ list, path, found }) => {
    expect(findFileInTree(list, path)?.name ?? null).toBe(found)
  })
})
