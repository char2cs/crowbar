import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { isThreadGone, useHostThreads } from '@/features/window/space-rows/host-threads'
import { entityStore } from '@/core/entities/entity/entity-store'
import { putLocalOperation } from '@/core/entities/operation/list/operations'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import {
  forgetEntities,
  projectDTO,
  resetEntities,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const chat = (id: string, title: string, day = '01') => ({
  id,
  title,
  order: 0,
  repoId: '',
  createdAt: `2026-01-${day}T00:00:00Z`,
})

beforeEach(() => {
  resetHostWorld()
  resetEntities()
  resetOperations()
  pairRemoteHost('host-1')
  seedProjects([
    projectDTO({ id: 'p1', name: 'Shop', order: 0 }),
    projectDTO({ id: 'p2', name: 'Site', order: 1 }),
    projectDTO({ id: 'far', name: 'Far', hostId: 'host-1' }),
  ])
  seedHomeTree('p1', { chats: [chat('old', 'Old\n one', '02'), chat('new', 'New one', '03')] })
  seedHomeTree('p2', { chats: [chat('site', '')] })
  seedHomeTree('far', { chats: [chat('away', 'Away')] })
})

const removal = (threadId: string) => ({
  id: `op-${threadId}`,
  kind: 'thread.remove',
  label: '',
  spaceId: 'p1',
  threadId,
  state: 'running' as const,
  items: [],
  dismissed: false,
  createdAt: '2026-01-04T00:00:00Z',
  updatedAt: '2026-01-04T00:00:00Z',
  local: true as const,
})

describe('useHostThreads', () => {
  it.each([
    { from: 'old', listed: ['New one · Shop', 'Old one · Shop', 'Untitled chat · Site'] },
    { from: 'p2', listed: ['Untitled chat · Site', 'New one · Shop', 'Old one · Shop'] },
    { from: 'away', listed: ['Away · Far'] },
    { from: null, listed: [] },
  ])('lists the threads of the computer of $from, its own space first', ({ from, listed }) => {
    const { result } = renderHook(() => useHostThreads(from))
    expect(result.current.map(({ name, space }) => `${name} · ${space}`)).toEqual(listed)
  })

  it('drops a thread the moment it is being removed', () => {
    const { result } = renderHook(() => useHostThreads('old'))
    act(() => putLocalOperation(removal('new')))
    expect(result.current.map(({ id }) => id)).toEqual(['old', 'site'])
  })
})

describe('isThreadGone', () => {
  it.each([
    ['one that is there', 'new', () => {}, false],
    ['one of another space', 'site', () => {}, false],
    ['one of another computer', 'away', () => {}, true],
    ['one that was removed', 'new', () => forgetEntities('chat', ['new']), true],
    ['one that is being removed', 'new', () => putLocalOperation(removal('new')), true],
    [
      'an unknown one while the lists are not read',
      'nowhere',
      () => entityStore.setState({ loaded: {} }),
      false,
    ],
  ])('tells %s', (_, threadId, change, gone) => {
    change()
    expect(isThreadGone(threadId, 'old')).toBe(gone)
  })
})
