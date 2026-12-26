import { describe, expect, it } from 'vitest'
import { buildVisibleFileTreeRows } from '@/features/file-explorer/lib/row/visible-file-tree-rows'

const tree = [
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

const ROOT = '/root'
const SRC = '/root/src'
const FEATURES = '/root/src/features'
const EXPLORER = '/root/src/features/file-explorer'
const TREE_FILE = '/root/src/features/file-explorer/file-tree.tsx'

describe('buildVisibleFileTreeRows', () => {
  it.each([
    {
      name: 'shows only the expanded root branch',
      expanded: [ROOT],
      paths: [ROOT, SRC],
      depths: [0, 1],
    },
    {
      name: 'shows third-level rows when parent folders are expanded',
      expanded: [ROOT, SRC, FEATURES],
      paths: [ROOT, SRC, FEATURES, EXPLORER],
      depths: [0, 1, 2, 3],
    },
    {
      name: 'shows deeper descendants once every ancestor is expanded',
      expanded: [ROOT, SRC, FEATURES, EXPLORER],
      paths: [ROOT, SRC, FEATURES, EXPLORER, TREE_FILE],
      depths: [0, 1, 2, 3, 4],
    },
    {
      name: 'hides nested descendants when a middle folder collapses',
      expanded: [ROOT, SRC],
      paths: [ROOT, SRC, FEATURES],
      depths: [0, 1, 2],
    },
  ])('$name', ({ expanded, paths, depths }) => {
    const rows = buildVisibleFileTreeRows(tree, new Set(expanded))

    expect(rows.map((row) => row.file.path)).toEqual(paths)
    expect(rows.map((row) => row.depth)).toEqual(depths)
  })

  it.each([
    {
      name: 'compacts expanded single-child folder chains',
      expanded: [ROOT, SRC, FEATURES],
      paths: [EXPLORER],
      displayNames: ['root/src/features/file-explorer'],
      isExpanded: [false],
    },
    {
      name: 'stops compacting at the collapsed folder',
      expanded: [ROOT, SRC],
      paths: [FEATURES],
      displayNames: ['root/src/features'],
      isExpanded: [false],
    },
  ])('$name', ({ expanded, paths, displayNames, isExpanded }) => {
    const rows = buildVisibleFileTreeRows(tree, new Set(expanded), { compactFolders: true })

    expect(rows.map((row) => row.file.path)).toEqual(paths)
    expect(rows.map((row) => row.displayName)).toEqual(displayNames)
    expect(rows.map((row) => row.isExpanded)).toEqual(isExpanded)
    expect(rows.map((row) => row.depth)).toEqual([0])
  })
})
