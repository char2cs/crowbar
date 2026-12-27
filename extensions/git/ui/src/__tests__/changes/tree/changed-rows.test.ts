import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { changedRows } from '@/changes/tree/changed-rows'
import { arrangeFolder } from '@/changes/tree/folder/arrange-folder'
import { buildFolderTree } from '@/changes/tree/folder/folder-tree'
import type { ChangeRow } from '@/changes/tree/node/change-row'

function line(row: ChangeRow): string {
  if (row.kind === 'file') return `${row.depth} ${row.entry.label}`
  const { label, total } = row.folder
  return `${row.depth} ${label}/ (${total})${row.expanded ? '' : ' folded'}`
}

interface Case {
  name: string
  paths: string[]
  folded: string[]
  outline: string[]
}

const CASES: Case[] = [
  {
    name: 'folders first, then files, both by name',
    paths: ['README.md', 'src/pricing.ts', 'src/Bill.ts', 'src/stock/a.ts', 'src/Area/b.ts'],
    folded: [],
    outline: [
      '0 src/ (4)',
      '1 Area/ (1)',
      '2 b.ts',
      '1 stock/ (1)',
      '2 a.ts',
      '1 Bill.ts',
      '1 pricing.ts',
      '0 README.md',
    ],
  },
  {
    name: 'a chain of lone folders is one row',
    paths: ['chain/only/x.ts', 'chain/only/y.ts'],
    folded: [],
    outline: ['0 chain/only/ (2)', '1 x.ts', '1 y.ts'],
  },
  {
    name: 'folding a chain hides its files',
    paths: ['chain/only/x.ts', 'chain/only/y.ts'],
    folded: ['chain/only'],
    outline: ['0 chain/only/ (2) folded'],
  },
  {
    name: 'an untracked folder is named by its whole path',
    paths: ['src/utils/', 'src/pricing.ts'],
    folded: [],
    outline: ['0 src/ (2)', '1 pricing.ts', '1 src/utils/'],
  },
]

describe('changedRows', () => {
  it.each(CASES)('$name', ({ paths, folded, outline }) => {
    const root = arrangeFolder(buildFolderTree(paths.map((path) => listed(path))))
    expect(changedRows(root, new Set(folded)).map(line)).toEqual(outline)
  })
})
