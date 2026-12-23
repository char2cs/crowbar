import { beforeEach, describe, expect, it } from 'vitest'
import { shownRoots } from '@/core/entities/sidebar/shown-root'
import { entityStore } from '@/core/entities/entity/entity-store'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 's1', root: '/space' })])
  putEntities('folder', [
    folderRecord({ id: 'locked', writeDeny: { denied: true } }),
    folderRecord({ id: 'tree', parentId: 'locked', path: '/tree' }),
    folderRecord({ id: 'open', path: '/open' }),
    folderRecord({ id: 'plain', parentId: 'open' }),
  ])
})

describe('the root a thread shows', () => {
  it.each([
    ['its folder’s path, read-only under a denied folder', 'tree', '/tree', true],
    ['the nearest path above its folder', 'plain', '/open', false],
    ['the Space’s root without a folder', undefined, '/space', false],
  ])('is %s', (_, folderId, path, readOnly) => {
    putEntities('thread', [threadRecord({ thread: 't', folderId })])

    expect(shownRoots(entityStore.getState()).t).toEqual({ path, readOnly })
  })
})
