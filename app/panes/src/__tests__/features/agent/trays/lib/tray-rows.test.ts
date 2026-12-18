import { describe, expect, it } from 'vitest'
import type { TrayRow } from '@/features/agent/trays/lib/tray-row'
import { summarizeRows, windowRows } from '@/features/agent/trays/lib/tray-rows'

const row = (
  id: string,
  kind: TrayRow['kind'] = 'subagent',
  status: TrayRow['status'] = 'running',
): TrayRow => ({ id, kind, label: id, detail: '', status, startedAt: '2026-10-01T12:00:00Z' })

const ids = (entries: ReturnType<typeof windowRows>['entries']) =>
  entries.map((entry) => (entry.type === 'row' ? entry.row.id : `# ${entry.text}`))

describe('windowRows', () => {
  it.each([
    {
      name: 'shows up to four rows as they are',
      rows: [row('a'), row('b'), row('c'), row('d')],
      mode: 'folded',
      shown: ['a', 'b', 'c', 'd'],
      more: null,
      canCollapse: false,
    },
    {
      name: 'shows no label for the one kind left once the rest fold away',
      rows: [row('a'), row('b'), row('c'), row('sh', 'shell'), row('mo', 'monitor')],
      mode: 'folded',
      shown: ['a', 'b', 'c'],
      more: { hidden: 2, running: 2 },
      canCollapse: false,
    },
    {
      name: 'folds past four into three rows and a group row counting what runs',
      rows: [row('a'), row('b'), row('c'), row('d', 'subagent', 'done'), row('e')],
      mode: 'folded',
      shown: ['a', 'b', 'c'],
      more: { hidden: 2, running: 1 },
      canCollapse: false,
    },
    {
      name: 'shows every row once expanded and offers to fold again',
      rows: ['a', 'b', 'c', 'd', 'e'].map((id) => row(id)),
      mode: 'expanded',
      shown: ['a', 'b', 'c', 'd', 'e'],
      more: null,
      canCollapse: true,
    },
  ] as const)('$name', ({ rows, mode, shown, more, canCollapse }) => {
    const view = windowRows([...rows], mode)
    expect(ids(view.entries)).toEqual(shown)
    expect(view.more).toEqual(more)
    expect(view.canCollapse).toBe(canCollapse)
  })

  it('labels the groups only when more than one kind shows, in the order subagents, shells, monitors', () => {
    const view = windowRows([row('mo', 'monitor'), row('sh', 'shell'), row('ag')], 'folded')
    expect(ids(view.entries)).toEqual(['# Subagents', 'ag', '# Shells', 'sh', '# Monitors', 'mo'])
    expect(ids(windowRows([row('mo', 'monitor'), row('sh', 'shell')], 'folded').entries)).toEqual([
      '# Shells',
      'sh',
      '# Monitors',
      'mo',
    ])
    expect(ids(windowRows([row('mo', 'monitor')], 'folded').entries)).toEqual(['mo'])
    expect(ids(windowRows([row('ag')], 'folded').entries)).toEqual(['ag'])
    expect(ids(windowRows([row('sh', 'shell')], 'folded').entries)).toEqual(['sh'])
  })
})

describe('summarizeRows', () => {
  it('counts each kind present, in tray order, singular or plural', () => {
    const rows = [
      row('m', 'monitor'),
      row('a'),
      row('b'),
      row('c'),
      row('s1', 'shell'),
      row('s2', 'shell'),
    ]
    expect(summarizeRows(rows)).toBe('3 subagents · 2 shells · 1 monitor')
    expect(summarizeRows([row('a'), row('s', 'shell')])).toBe('1 subagent · 1 shell')
  })
})
