import { describe, expect, it } from 'vitest'
import { sortByPlacement, toSidebarChat } from '@/lib/store/sidebar-rows'

describe('toSidebarChat carries the row’s type', () => {
  it('keeps a workflow row’s type through the reshape', () => {
    const chat = toSidebarChat({
      id: 'b1',
      repoId: 'r1',
      projectId: 'p1',
      type: 'workflow',
      workspaceId: 'ws1',
      parentId: '',
      title: '',
      order: 0,
    })
    expect(chat.type).toBe('workflow')
  })

  it('leaves it undefined on a row cached before the daemon emitted it', () => {
    const chat = toSidebarChat({
      id: 'c1',
      repoId: 'r1',
      projectId: 'p1',
      workspaceId: 'ws1',
      parentId: '',
      title: 'Talk',
      order: 0,
    })
    expect(chat.type).toBeUndefined()
  })
})

describe('a tied level sorts the way the daemon sorts it', () => {
  it('breaks an order tie by createdAt, then id — never by arrival', () => {
    const level = [
      { id: 'b', order: 0, createdAt: '2026-01-03T00:00:00Z' },
      { id: 'z', order: 0, createdAt: '2026-01-01T00:00:00Z' },
      { id: 'c', order: 1, createdAt: '2026-01-01T00:00:00Z' },
      { id: 'a', order: 0, createdAt: '2026-01-03T00:00:00Z' },
      { id: 'y', order: 0 },
    ]
    expect(sortByPlacement(level).map((row) => row.id)).toEqual(['y', 'z', 'a', 'b', 'c'])
    expect(sortByPlacement(level.slice().reverse()).map((row) => row.id)).toEqual([
      'y',
      'z',
      'a',
      'b',
      'c',
    ])
  })

  it('breaks a tie on the INSTANT, not the ISO string', () => {
    const level = [
      { id: 'a', order: 0, createdAt: '2026-11-01T01:30:00-07:00' },
      { id: 'b', order: 0, createdAt: '2026-11-01T01:15:00-08:00' },
      { id: 'c', order: 0, createdAt: '2026-09-17T20:36:46.53Z' },
      { id: 'd', order: 0, createdAt: '2026-09-17T20:36:46.5Z' },
    ]
    expect(sortByPlacement(level).map((row) => row.id)).toEqual(['d', 'c', 'a', 'b'])
  })
})
