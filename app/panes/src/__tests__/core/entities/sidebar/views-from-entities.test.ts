import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { entityStore } from '@/core/entities/entity/entity-store'
import { viewsFromEntities } from '@/core/entities/sidebar/views-from-entities'
import {
  chatEntity,
  markProjectsSynced,
  projectDTO,
  putEntities,
  resetEntities,
  workspaceDTO,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

const views = () => viewsFromEntities(entityStore.getState())

beforeEach(() => {
  resetEntities()
  putEntities('project', [projectDTO({ id: 'p1', order: 1 }), projectDTO({ id: 'p0', order: 0 })])
  putEntities('workspace', [
    workspaceDTO({ id: 'ws-main', repoId: 'r1', isDefault: true, localPath: '/r1' }),
    workspaceDTO({ id: 'ws-home', owningChatId: 'c-home' }),
  ])
  putEntities('chat', [
    chatEntity({ id: 'c-fork', workspaceId: 'ws-main', liveRunnerId: 'run-1' }),
    chatEntity({ id: 'c-thread', workspaceId: 'ws-main', parentId: 'c-fork' }),
    chatEntity({ id: 'c-home', workspaceId: 'ws-home' }),
  ])
  putEntities('folder', [
    { id: 'f-home', projectId: 'p1', repoId: '', parentId: '', name: 'Notes', order: 0 },
  ])
})

describe('the sidebar views of the entity store', () => {
  it.each([
    {
      title: 'draws projects in order',
      read: () => views().projects.map((p) => p.id),
      expected: ['p0', 'p1'],
    },
    {
      title: 'keys every workspace by id',
      read: () => Object.keys(views().workspaces).sort(),
      expected: ['ws-home', 'ws-main'],
    },
    {
      title: 'reads every chat for the chat surfaces',
      read: () => Object.keys(views().chats).sort(),
      expected: ['c-fork', 'c-home', 'c-thread'],
    },
    {
      title: 'reads which chat a runner runs',
      read: () => views().byRunner,
      expected: { 'run-1': 'c-fork' },
    },
  ])('$title', ({ read, expected }) => {
    expect(read()).toEqual(expected)
  })

  it("files a project's chats and folders under its home", () => {
    const home = views().homeTrees.p1
    expect(home?.chats.map((c) => c.id)).toEqual(['c-fork', 'c-home', 'c-thread'])
    expect(home?.folders.map((f) => f.id)).toEqual(['f-home'])
    expect(views().homeTrees.p0).toEqual({ chats: [], folders: [] })
  })

  it('is synced only once the projects scope has landed', () => {
    expect(views().synced).toBe(false)
    markProjectsSynced()
    expect(views().synced).toBe(true)
  })

  it('answers the same object until a kind it reads changes', () => {
    const before = views()
    entityStore.setState({ epochs: { local: 'other' } })
    expect(views()).toBe(before)
  })

  it('a frame for one chat keeps every other row and chat object it drew', () => {
    const before = views()
    putEntities('chat', [chatEntity({ id: 'c-home', workspaceId: 'ws-home', title: 'renamed' })])
    const after = views()
    expect(after.workspaces).toBe(before.workspaces)
    expect(after.chats['c-fork']).toBe(before.chats['c-fork'])
    expect(after.homeTrees.p1?.folders).toBe(before.homeTrees.p1?.folders)
    expect(after.homeTrees.p1?.chats.find((c) => c.id === 'c-home')?.title).toBe('renamed')
  })
})

describe('projects of several hosts', () => {
  beforeEach(() => {
    resetHostWorld()
    pairRemoteHost('host-b')
    pairRemoteHost('host-a')
  })
  afterEach(() => resetHostWorld())

  it('lists local first, then each host in pairing order', () => {
    putEntities('project', [projectDTO({ id: 'pa', order: 0, hostId: 'host-a' })], 'host-a')
    putEntities('project', [projectDTO({ id: 'pb', order: 0, hostId: 'host-b' })], 'host-b')
    putEntities('project', [projectDTO({ id: 'pl', order: 3 })])
    expect(views().projects.map((p) => [p.hostId, p.id])).toEqual([
      ['local', 'pl'],
      ['host-b', 'pb'],
      ['host-a', 'pa'],
    ])
  })

  it('a twin shows once', () => {
    putEntities('project', [projectDTO({ id: 'p1', hostId: 'host-a' })], 'host-a')
    putEntities('project', [projectDTO({ id: 'p1' })])
    expect(views().projects.filter((p) => p.id === 'p1')).toHaveLength(1)
  })
})
