import { describe, expect, it } from 'vitest'
import {
  computeGuideTargets,
  getGuideAncestorRows,
} from '@/features/file-explorer/lib/sticky/file-tree-guide-targets'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/row/visible-file-tree-row'

const rows: VisibleFileTreeRow[] = [
  { file: { name: 'src', path: '/r/src', isDir: true }, depth: 0, isExpanded: true },
  { file: { name: 'a.ts', path: '/r/src/a.ts', isDir: false }, depth: 1, isExpanded: false },
]

describe('computeGuideTargets', () => {
  it('gives a top-level row no guides', () => {
    expect(computeGuideTargets(rows, undefined)[0]).toEqual([])
  })

  it.each([
    { name: 'no active path', activePath: undefined, isActive: false },
    { name: 'an empty active path', activePath: '', isActive: false },
    { name: 'the open file below the ancestor', activePath: '/r/src/a.ts', isActive: true },
    { name: 'the ancestor itself', activePath: '/r/src', isActive: true },
    { name: 'a sibling with a shared prefix', activePath: '/r/src2/a.ts', isActive: false },
  ])('flags the ancestor guide for $name', ({ activePath, isActive }) => {
    expect(computeGuideTargets(rows, activePath)[1]).toEqual([
      { path: '/r/src', name: 'src', isDir: true, isActive },
    ])
  })
})

const deepRows: VisibleFileTreeRow[] = [
  '/root',
  '/root/src',
  '/root/src/features',
  '/root/src/features/x',
]
  .map((path, depth) => ({
    file: { name: path.split('/').pop() ?? '', path, isDir: true },
    depth,
    isExpanded: true,
  }))
  .concat([
    {
      file: { name: 'f.tsx', path: '/root/src/features/x/f.tsx', isDir: false },
      depth: 4,
      isExpanded: false,
    },
  ])

describe('getGuideAncestorRows', () => {
  it('finds guide ancestors for each visible depth level', () => {
    expect(getGuideAncestorRows(deepRows, 4).map((row) => row?.file.path)).toEqual([
      '/root',
      '/root/src',
      '/root/src/features',
      '/root/src/features/x',
    ])
  })

  it('returns no ancestors for a top-level or missing row', () => {
    expect(getGuideAncestorRows(deepRows, 0)).toEqual([])
    expect(getGuideAncestorRows(deepRows, 99)).toEqual([])
  })
})
