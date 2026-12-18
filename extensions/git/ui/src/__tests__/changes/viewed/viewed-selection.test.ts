import { describe, expect, it } from 'vitest'
import { rowMarks, rowPath, viewedPose } from '@/changes/viewed/viewed-selection'
import type { ChangeRow } from '@/changes/tree/model/change-row'

const FILE: ChangeRow = {
  kind: 'file',
  file: { path: 'src/a.ts', status: 'added', added: 1, deleted: 0, signature: 'A||1|0' },
  name: 'a.ts',
  depth: 1,
  threads: 0,
  viewed: true,
}

function folder(viewed: number): ChangeRow {
  return {
    kind: 'folder',
    path: 'src',
    label: 'src',
    depth: 0,
    expanded: true,
    marks: [
      { path: 'src/a.ts', signature: 'A||1|0' },
      { path: 'src/b.ts', signature: 'M||2|1' },
    ],
    viewed,
  }
}

describe('viewed selection', () => {
  it.each([
    ['a viewed file', FILE, { checked: true, mixed: false }],
    ['a folder with none viewed', folder(0), { checked: false, mixed: false }],
    ['a folder with some viewed', folder(1), { checked: false, mixed: true }],
    ['a folder with all viewed', folder(2), { checked: true, mixed: false }],
  ])('%s', (_name, row, pose) => {
    expect(viewedPose(row)).toEqual(pose)
  })

  it('a file marks itself with its current signature', () => {
    expect(rowMarks(FILE)).toEqual([{ path: 'src/a.ts', signature: 'A||1|0' }])
    expect(rowPath(FILE)).toBe('src/a.ts')
  })

  it('a folder marks every file under it', () => {
    expect(rowMarks(folder(0)).map((mark) => mark.path)).toEqual(['src/a.ts', 'src/b.ts'])
    expect(rowPath(folder(0))).toBe('src')
  })
})
