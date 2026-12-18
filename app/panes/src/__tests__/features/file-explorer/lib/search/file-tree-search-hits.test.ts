import { describe, it, expect } from 'vitest'
import {
  computeFileTreeSearchHits,
  filterFileTreeForFffHits,
} from '@/features/file-explorer/lib/search/file-tree-search-hits'
import { buildVisibleFileTreeRows } from '@/features/file-explorer/lib/row/visible-file-tree-rows'
import type { FileEntry } from '@/features/file-system/types/file-entry'

const tree: FileEntry[] = [
  { name: 'README.md', path: 'README.md', isDir: false },
  { name: 'Makefile', path: 'Makefile', isDir: false },
  {
    name: 'src',
    path: 'src',
    isDir: true,
    children: [
      { name: 'index.ts', path: 'src/index.ts', isDir: false },
      { name: 'readme-helper.ts', path: 'src/readme-helper.ts', isDir: false },
    ],
  },
]

describe('computeFileTreeSearchHits', () => {
  it.each([
    {
      name: 'a file by case-insensitive substring',
      query: 'readme',
      paths: ['README.md', 'src/readme-helper.ts'],
    },
    { name: 'a directory by its own name', query: 'src', paths: ['src'] },
    { name: 'an empty query', query: '', paths: [] },
    { name: 'a whitespace query', query: '   ', paths: [] },
    { name: 'nothing', query: 'zzz-nope', paths: [] },
  ])('finds hits for $name', ({ query, paths }) => {
    expect(computeFileTreeSearchHits(tree, query).map((h) => h.path)).toEqual(paths)
  })

  it('skips in-progress inline-edit placeholder nodes', () => {
    const withPlaceholder: FileEntry[] = [
      { name: '', path: 'src/', isDir: false, isNewItem: true, isEditing: true },
      { name: 'real.ts', path: 'real.ts', isDir: false },
    ]
    expect(computeFileTreeSearchHits(withPlaceholder, 'r').map((h) => h.path)).toEqual(['real.ts'])
  })
})

const nested = [
  {
    name: 'root',
    path: '/root',
    isDir: true,
    children: [
      {
        name: 'src',
        path: '/root/src',
        isDir: true,
        children: [
          {
            name: 'features',
            path: '/root/src/features',
            isDir: true,
            children: [
              {
                name: 'file-explorer',
                path: '/root/src/features/file-explorer',
                isDir: true,
                children: [
                  {
                    name: 'file-tree.tsx',
                    path: '/root/src/features/file-explorer/file-tree.tsx',
                    isDir: false,
                  },
                ],
              },
            ],
          },
        ],
      },
    ],
  },
]

describe('filterFileTreeForFffHits', () => {
  it('keeps matching files with their ancestors expanded', () => {
    const result = filterFileTreeForFffHits(nested, [
      { path: '/root/src/features/file-explorer/file-tree.tsx' },
    ])
    const rows = buildVisibleFileTreeRows(result.files, result.expandedPaths)

    expect(rows.map((row) => row.file.path)).toEqual([
      '/root',
      '/root/src',
      '/root/src/features',
      '/root/src/features/file-explorer',
      '/root/src/features/file-explorer/file-tree.tsx',
    ])
    expect(Array.from(result.matchedPaths)).toEqual([
      '/root/src/features/file-explorer/file-tree.tsx',
    ])
    expect(result.orderedMatchedPaths).toEqual(['/root/src/features/file-explorer/file-tree.tsx'])
    expect(result.matchCount).toBe(1)
  })

  it('keeps a matched folder without expanding unmatched descendants', () => {
    const result = filterFileTreeForFffHits(nested, [{ path: '/root/src/features' }])
    const rows = buildVisibleFileTreeRows(result.files, result.expandedPaths)

    expect(rows.map((row) => row.file.path)).toEqual(['/root', '/root/src', '/root/src/features'])
    expect(Array.from(result.matchedPaths)).toEqual(['/root/src/features'])
  })

  it('returns an empty tree for empty fff results', () => {
    const result = filterFileTreeForFffHits(nested, [])

    expect(result.files).toEqual([])
    expect(result.matchCount).toBe(0)
    expect(result.expandedPaths.size).toBe(0)
  })
})
