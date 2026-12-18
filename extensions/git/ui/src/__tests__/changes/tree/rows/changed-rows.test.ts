import { describe, expect, it } from 'vitest'
import { changedRows } from '@/changes/tree/rows/changed-rows'
import type { ChangeRow } from '@/changes/tree/model/change-row'
import type { ChangedFile } from '@/changes/tree/model/changed-file'

function file(path: string): ChangedFile {
  return { path, status: 'modified', added: 1, deleted: 0, signature: 's' }
}

function line(row: ChangeRow): string {
  if (row.kind === 'file') {
    return `${row.depth} ${row.name}${row.threads ? ` (${row.threads})` : ''}${row.viewed ? ' viewed' : ''}`
  }
  return `${row.depth} ${row.label}/ ${row.viewed}/${row.marks.length}${row.expanded ? '' : ' folded'}`
}

interface Case {
  name: string
  paths: string[]
  folded: string[]
  outline: string[]
}

const CASES: Case[] = [
  {
    name: 'folders first, a folder counts the viewed files under it',
    paths: ['README.md', 'src/pricing.ts', 'src/pricing.test.ts', 'src/stock/a.ts'],
    folded: [],
    outline: [
      '0 src/ 1/3',
      '1 stock/ 0/1',
      '2 a.ts',
      '1 pricing.test.ts',
      '1 pricing.ts (2) viewed',
      '0 README.md',
    ],
  },
  {
    name: 'a chain of lone folders is one row',
    paths: ['chain/only/x.ts', 'chain/only/y.ts'],
    folded: [],
    outline: ['0 chain/only/ 0/2', '1 x.ts', '1 y.ts'],
  },
  {
    name: 'folding a chain hides its files',
    paths: ['chain/only/x.ts', 'chain/only/y.ts'],
    folded: ['chain/only'],
    outline: ['0 chain/only/ 0/2 folded'],
  },
  {
    name: 'an untracked folder is named by its whole path',
    paths: ['src/utils/', 'src/pricing.ts'],
    folded: [],
    outline: ['0 src/ 1/2', '1 pricing.ts (2) viewed', '1 src/utils/'],
  },
]

describe('changedRows', () => {
  it.each(CASES)('$name', ({ paths, folded, outline }) => {
    const status = { files: paths.map(file), threads: { 'src/pricing.ts': 2 } }
    const viewed = { 'src/pricing.ts': 's', 'src/stock/a.ts': 'changed since' }
    expect(changedRows(status, viewed, new Set(folded)).map(line)).toEqual(outline)
  })

  it('a viewed mark with another signature is not viewed', () => {
    const rows = changedRows({ files: [file('a.ts')], threads: {} }, { 'a.ts': 'old' }, new Set())
    expect(rows[0]).toMatchObject({ kind: 'file', viewed: false })
  })
})
