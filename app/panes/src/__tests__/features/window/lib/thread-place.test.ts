import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { extensionStore } from '@/core/entities/extension/extension-store'
import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'
import { useThreadSubtitle, useThreadPlace } from '@/features/window/lib/thread-place'
import {
  putEntities,
  resetEntities,
  threadAt,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

const subtitle = (...segments: [text: string, tone: string][]) => ({
  owner: 'git',
  surface: 'row.subtitle',
  kind: 'subtitle' as const,
  data: { segments: segments.map(([text, tone]) => ({ text, tone, mono: true })) },
})
const decorate = (decorations: SpaceDecorations) =>
  act(() => extensionStore.getState().keepDecorations('local', 'p1', decorations))
const mount = () => renderHook(() => useThreadSubtitle('t1')).result

beforeEach(() => {
  resetEntities()
  extensionStore.setState(extensionStore.getInitialState(), true)
  threadAt('t1', '/repos/checkout')
})

describe('useThreadSubtitle', () => {
  it.each([
    ['t1', 'p1'],
    ['unlisted', ''],
  ])('places the thread %s in the space %j', (threadId, spaceId) => {
    expect(renderHook(() => useThreadPlace(threadId)).result.current).toMatchObject({ spaceId })
  })

  it('reads the branch and counts from the thread row, and nothing without them', () => {
    const branch = mount()
    expect(branch.current).toBeUndefined()
    decorate({
      thread: { t1: [subtitle(['feat/x', 'muted'], ['+12', 'positive'], ['-3', 'negative'])] },
    })
    expect(branch.current).toEqual({ name: 'feat/x', added: '+12', deleted: '-3' })
    decorate({})
    expect(branch.current).toBeUndefined()
  })

  it('reads it from the folder the thread owns', () => {
    putEntities('folder', [folderRecord({ id: 'f1', spaceId: 'p1', forThread: 't1' })])
    const branch = mount()
    decorate({ folder: { f1: [subtitle(['main', 'muted'])] } })
    expect(branch.current).toEqual({ name: 'main' })
  })

  it('names no branch once the folder the thread worked in has gone', () => {
    putEntities('folder', [folderRecord({ id: 'f1', spaceId: 'p1', forThread: 't1' })])
    putEntities('thread', [threadRecord({ thread: 't1', spaceId: 'p1', folderId: 'f1' })])
    const branch = mount()
    decorate({
      folder: { f1: [subtitle(['main', 'muted'])] },
      thread: { t1: [subtitle(['main', 'muted'])] },
    })
    expect(branch.current).toEqual({ name: 'main' })

    act(() =>
      putEntities('folder', [
        folderRecord({ id: 'f1', spaceId: 'p1', forThread: 't1', detached: true }),
      ]),
    )

    expect(branch.current).toBeUndefined()
  })
})
