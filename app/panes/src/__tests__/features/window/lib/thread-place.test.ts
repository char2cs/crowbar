import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { useFolderGone, useThreadPlace } from '@/features/window/lib/thread-place'
import {
  putEntities,
  resetEntities,
  threadAt,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

beforeEach(() => {
  resetEntities()
  threadAt('t1', '/repos/checkout')
})

describe('useThreadPlace', () => {
  it.each([
    ['t1', 'p1'],
    ['unlisted', ''],
  ])('places the thread %s in the space %j', (threadId, spaceId) => {
    expect(renderHook(() => useThreadPlace(threadId)).result.current).toMatchObject({ spaceId })
  })
})

describe('useFolderGone', () => {
  it('tells once the folder the thread worked in has gone', () => {
    const place = { spaceId: 'p1', forThread: 't1' }
    putEntities('folder', [folderRecord({ id: 'f1', ...place })])
    putEntities('thread', [threadRecord({ thread: 't1', spaceId: 'p1', folderId: 'f1' })])
    const { result } = renderHook(() => useFolderGone('t1'))
    expect(result.current).toBe(false)

    act(() => putEntities('folder', [folderRecord({ id: 'f1', ...place, detached: true })]))

    expect(result.current).toBe(true)
  })
})
