import { describe, expect, it } from 'vitest'
import { computeGuideTargets } from '@/features/file-explorer/file-explorer/lib/file-tree-guide-targets'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/visible-file-tree-rows'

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
