import { beforeEach, describe, expect, it } from 'vitest'
import { entityStore } from '@/core/entities/entity/entity-store'
import { threadFolderId } from '@/features/extension-page/thread-folder'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

beforeEach(() => {
  resetEntities()
  putEntities('folder', [
    folderRecord({ id: 'checkout', path: '/r' }),
    folderRecord({ id: 'plain', parentId: 'checkout' }),
    folderRecord({ id: 'loose' }),
    folderRecord({ id: 'looped', parentId: 'looped' }),
  ])
})

describe('threadFolderId', () => {
  it.each([
    ['its own checkout', 'checkout', 'checkout'],
    ['the checkout above a plain folder', 'plain', 'checkout'],
    ['nothing above a folder with no checkout', 'loose', undefined],
    ['nothing round a loop', 'looped', undefined],
    ['nothing outside any folder', undefined, undefined],
  ])('names %s', (_name, folderId, expected) => {
    putEntities('thread', [threadRecord({ thread: 't1', folderId })])
    expect(threadFolderId(entityStore.getState(), 'local', 't1')).toBe(expected)
  })
})
