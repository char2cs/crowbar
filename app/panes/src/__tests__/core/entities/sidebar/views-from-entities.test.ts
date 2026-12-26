import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { entityStore } from '@/core/entities/entity/entity-store'
import { createViewsFromEntities } from '@/core/entities/sidebar/views-from-entities'
import {
  chatEntity,
  markProjectsSynced,
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import type { Operation } from '@/core/entities/operation/operation'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

const viewsFromEntities = createViewsFromEntities()
const views = () => viewsFromEntities(entityStore.getState())

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 'p1', order: 1 }), projectDTO({ id: 'p0', order: 0 })])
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
      read: () => views().spaces.map((p) => p.id),
      expected: ['p0', 'p1'],
    },
    {
      title: 'keys every root by Space and thread id',
      read: () => Object.keys(views().roots).sort(),
      expected: ['c-fork', 'c-home', 'c-thread', 'p0', 'p1'],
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

  it("files a Space's threads and folders in its tree", () => {
    expect(
      views()
        .trees.p1?.map((row) => row.id)
        .sort(),
    ).toEqual(['c-fork', 'c-home', 'c-thread', 'f-home'])
    expect(views().trees.p0).toEqual([])
  })

  it('shows a thread at the nearest folder path above it, read-only under a locked branch', () => {
    putEntities('folder', [
      folderRecord({
        id: 'top',
        spaceId: 'p1',
        owner: 'git',
        writeDeny: { denied: true, reason: 'locked' },
      }),
      folderRecord({ id: 'mid', spaceId: 'p1', parentId: 'top', path: '/wt/mid' }),
      folderRecord({ id: 'leaf', spaceId: 'p1', parentId: 'mid' }),
    ])
    putEntities('thread', [threadRecord({ thread: 'deep', spaceId: 'p1', folderId: 'leaf' })])
    expect(views().roots.deep).toEqual({ path: '/wt/mid', readOnlyReason: 'locked' })
    expect(views().roots['c-fork']).toEqual({ path: views().roots.p1.path, readOnlyReason: null })
  })

  it('drops the row of a thread being deleted and draws it again when the delete is forgotten', () => {
    const op = (kind: string, state: Operation['state']): Operation => ({
      ...{ id: kind, kind, state, label: kind, spaceId: 'p1', threadId: 'gone' },
      ...{ items: [], dismissed: false, createdAt: '', updatedAt: '' },
    })
    putEntities('thread', [threadRecord({ thread: 'gone', spaceId: 'p1', state: 'failed' })])
    const ids = () => views().trees.p1?.map((row) => row.id)
    const create = { ...op('thread.create', 'failed') }
    useLocalOperationsStore.setState({ ops: { create } })
    expect(ids()).toContain('gone')

    const deletion = op('thread.remove', 'accepted')
    useLocalOperationsStore.setState({ ops: { create, deletion } })
    expect(ids()).not.toContain('gone')

    useLocalOperationsStore.setState({ ops: { create } })
    expect(ids()).toContain('gone')
    useLocalOperationsStore.setState({ ops: {} })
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
    expect(after.roots.p1).toBe(before.roots.p1)
    expect(after.chats['c-fork']).toBe(before.chats['c-fork'])
    const row = (v: typeof after, id: string) => v.trees.p1?.find((r) => r.id === id)
    expect(row(after, 'f-home')).toBe(row(before, 'f-home'))
    expect(row(after, 'c-home')?.label).toBe('renamed')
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
    putEntities('space', [projectDTO({ id: 'pa', order: 0, hostId: 'host-a' })], 'host-a')
    putEntities('space', [projectDTO({ id: 'pb', order: 0, hostId: 'host-b' })], 'host-b')
    putEntities('space', [projectDTO({ id: 'pl', order: 3 })])
    expect(views().spaces.map((p) => [p.hostId, p.id])).toEqual([
      ['local', 'pl'],
      ['host-b', 'pb'],
      ['host-a', 'pa'],
    ])
  })

  it('a twin shows once', () => {
    putEntities('space', [projectDTO({ id: 'p1', hostId: 'host-a' })], 'host-a')
    putEntities('space', [projectDTO({ id: 'p1' })])
    expect(views().spaces.filter((p) => p.id === 'p1')).toHaveLength(1)
  })
})
