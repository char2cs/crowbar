import { beforeEach, describe, expect, it } from 'vitest'
import { shownRoots } from '@/core/entities/sidebar/shown-root'
import { entityStore } from '@/core/entities/entity/entity-store'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const REASON = 'Read-only: this branch is locked'

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 's1', root: '/space' })])
  putEntities('folder', [
    folderRecord({ id: 'locked', owner: 'git', writeDeny: { denied: true, reason: REASON } }),
    folderRecord({ id: 'tree', parentId: 'locked', path: '/tree' }),
    folderRecord({ id: 'mine', parentId: 'locked', path: '/mine' }),
    folderRecord({ id: 'below', owner: 'git', parentId: 'locked', path: '/below' }),
    folderRecord({ id: 'open', path: '/open' }),
    folderRecord({ id: 'plain', parentId: 'open' }),
    folderRecord({
      id: 'made',
      owner: 'git',
      forThread: 'maker',
      path: '/made',
      writeDeny: { denied: true, reason: REASON },
    }),
  ])
})

describe('the root a thread shows', () => {
  it.each([
    ['its folder’s path, read-only under a locked branch', 'tree', '/tree', REASON],
    ['read-only in a user folder of a locked branch', 'mine', '/mine', REASON],
    ['writable in an open branch nested in a locked one', 'below', '/below', null],
    ['the nearest path above its folder', 'plain', '/open', null],
    ['the Space’s root without a folder', undefined, '/space', null],
  ])('is %s', (_, folderId, path, readOnlyReason) => {
    putEntities('thread', [threadRecord({ thread: 't', folderId })])

    expect(shownRoots(entityStore.getState()).t).toEqual({ path, readOnlyReason })
  })

  it('is locked for a fork of the chat whose branch is locked', () => {
    putEntities('thread', [
      threadRecord({ thread: 'maker' }),
      threadRecord({ thread: 'fork', parentThreadId: 'maker' }),
    ])

    const roots = shownRoots(entityStore.getState())

    expect(roots.maker.readOnlyReason).toBe(REASON)
    expect(roots.fork.readOnlyReason).toBe(REASON)
  })
})
