import { describe, expect, it } from 'vitest'
import { sortByPlacement, toSidebarChat } from '@/lib/store/sidebar-rows'

const CHAT_ROW = {
  id: 'c1',
  repoId: 'r1',
  projectId: 'p1',
  workspaceId: 'ws1',
  parentId: '',
  title: 'Talk',
  order: 0,
}

describe('toSidebarChat carries the row’s type', () => {
  it.each([
    ['keeps a workflow row’s type through the reshape', { type: 'workflow' as const }, 'workflow'],
    ['leaves it undefined on a row cached before the daemon emitted it', {}, undefined],
  ])('%s', (_name, extra, expected) => {
    expect(toSidebarChat({ ...CHAT_ROW, ...extra }).type).toBe(expected)
  })
})

describe('a tied level sorts the way the daemon sorts it', () => {
  const TIES: Array<[string, Array<{ id: string; order: number; createdAt?: string }>, string[]]> =
    [
      [
        'breaks an order tie by createdAt, then id — never by arrival',
        [
          { id: 'b', order: 0, createdAt: '2026-01-03T00:00:00Z' },
          { id: 'z', order: 0, createdAt: '2026-01-01T00:00:00Z' },
          { id: 'c', order: 1, createdAt: '2026-01-01T00:00:00Z' },
          { id: 'a', order: 0, createdAt: '2026-01-03T00:00:00Z' },
          { id: 'y', order: 0 },
        ],
        ['y', 'z', 'a', 'b', 'c'],
      ],
      [
        'breaks a tie on the INSTANT, not the ISO string',
        [
          { id: 'a', order: 0, createdAt: '2026-11-01T01:30:00-07:00' },
          { id: 'b', order: 0, createdAt: '2026-11-01T01:15:00-08:00' },
          { id: 'c', order: 0, createdAt: '2026-09-17T20:36:46.53Z' },
          { id: 'd', order: 0, createdAt: '2026-09-17T20:36:46.5Z' },
        ],
        ['d', 'c', 'a', 'b'],
      ],
    ]

  it.each(TIES)('%s', (_name, level, expected) => {
    expect(sortByPlacement(level).map((row) => row.id)).toEqual(expected)
    expect(sortByPlacement(level.slice().reverse()).map((row) => row.id)).toEqual(expected)
  })
})
