import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  useThreadDeleting,
  useThreadLifecycle,
} from '@/features/agent/pane/frame/use-thread-lifecycle'
import { followChatLifecycle } from '@/features/agent/stores/chat-lifecycle'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { spaceRows } from '@/features/window/space-rows/space-rows'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import { entityStore } from '@/core/entities/entity/entity-store'
import * as fetchApi from '@/lib/api/fetch'
import { toastManager } from '@/lib/interaction/toast-manager'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import type { Thread } from '@/core/entities/wire/thread'

const apiFetch = vi.spyOn(fetchApi, 'apiFetch')
const addToast = vi.spyOn(toastManager, 'add')

afterEach(() => {
  apiFetch.mockReset()
  addToast.mockReset()
  resetEntities()
  useLocalOperationsStore.setState({ ops: {} })
})

function setThread(state: Thread['state']) {
  putEntities('thread', [threadRecord({ thread: 'c1', spaceId: 'p1', state })])
}

function failCreate(
  id: string,
  message: string,
  updatedAt: string,
  state: 'failed' | 'lapsed' = 'failed',
) {
  putEntities('operation', [
    {
      id,
      kind: 'thread.create',
      label: 'New thread',
      spaceId: 'p1',
      threadId: 'c1',
      state,
      items: [],
      error: { code: 'internal', message },
      dismissed: false,
      createdAt: '2026-01-01T00:00:00Z',
      updatedAt,
    },
  ])
}

const localCreate = {
  id: 'c1',
  kind: 'thread.create',
  label: 'New thread',
  spaceId: 'p1',
  threadId: 'c1',
  items: [],
  dismissed: false,
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
  local: true as const,
}

const lifecycle = () => renderHook(() => useThreadLifecycle('local', 'c1')).result
const held = () => entityStore.getState().byKind.thread.c1?.data.state

function failedThread() {
  setThread('failed')
  failCreate('op1', 'first try', '2026-01-01T00:00:00Z')
  failCreate('op2', 'second try', '2026-01-02T00:00:00Z')
  const result = lifecycle()
  const failed = () => {
    if (result.current?.state !== 'failed') throw new Error('the thread is not failed')
    return result.current
  }
  return { result, failed }
}

const PLACE = { id: 'c1', kind: 'chat' as const, rank: 2 as const, parentId: null, order: 0 }
const TREE_ROW = { ...PLACE, label: 'c1', working: false }

describe('useThreadLifecycle', () => {
  it.each([
    { state: 'pending' as const, shown: 'pending' },
    { state: 'ready' as const, shown: undefined },
    { state: 'running' as const, shown: undefined },
  ])('reads a $state thread as $shown', ({ state, shown }) => {
    setThread(state)
    expect(lifecycle().current?.state).toBe(shown)
  })

  it.each([
    { state: 'accepted' as const, shown: 'pending' },
    { state: 'succeeded' as const, shown: 'pending' },
    { state: 'failed' as const, shown: undefined },
  ])('reads a $state create of a thread not listed yet as $shown', ({ state, shown }) => {
    useLocalOperationsStore.setState({
      ops: { c1: { ...localCreate, state } },
    })
    expect(lifecycle().current?.state).toBe(shown)
  })

  it.each([
    { state: 'running' as const, shown: 'pending' },
    { state: 'succeeded' as const, shown: undefined },
  ])('reads a create told as $state while the host is being read as $shown', ({ state, shown }) => {
    const { local: _, ...told } = localCreate
    putEntities('operation', [{ ...told, state, snapshot: true }])
    expect(lifecycle().current?.state).toBe(shown)
  })

  it('reads the reason from the newest failed thread.create of this thread', () => {
    const { failed } = failedThread()
    expect(failed().error?.message).toBe('second try')
  })

  it.each(['failed' as const, 'lapsed' as const])(
    'reads the reason of a thread.create that ended %s',
    (state) => {
      setThread('failed')
      failCreate('op1', 'the daemon restarted', '2026-01-01T00:00:00Z', state)
      expect(lifecycle().current).toMatchObject({ error: { message: 'the daemon restarted' } })
    },
  )

  it('retries at once and puts the thread back with a toast when refused', async () => {
    const answer = deferred<unknown>()
    apiFetch.mockReturnValue(answer.promise)
    const { failed } = failedThread()
    act(() => failed().retry())
    expect(apiFetch).toHaveBeenCalledWith('/v1/spaces/p1/threads/c1/retry', { method: 'POST' })
    expect(held()).toBe('pending')
    await act(async () => answer.reject(new Error('refused')))
    expect(held()).toBe('failed')
    expect(addToast).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Could not retry that thread' }),
    )
  })

  it('deletes at once and loses nothing of the pane when refused', async () => {
    resetWindowPaneStoreForTests()
    const stop = followChatLifecycle()
    const answer = deferred<unknown>()
    apiFetch.mockReturnValue(answer.promise)
    const { failed } = failedThread()
    windowPaneStore.getState().paneActions.openChat('c1')
    const deleting = renderHook(() => useThreadDeleting('c1')).result
    expect(deleting.current).toBe(false)

    act(() => failed().remove())
    expect(apiFetch).toHaveBeenCalledWith('/v1/spaces/p1/threads/c1', { method: 'DELETE' })
    expect(deleting.current).toBe(true)

    await act(async () => answer.reject(new Error('refused')))
    expect(deleting.current).toBe(false)
    expect(held()).toBe('failed')
    expect(chatPaneIndex(windowPaneStore.getState().panes).has('c1')).toBe(true)
    expect(addToast).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Could not delete that thread' }),
    )
    stop()
  })

  it('drops the row at once on the banner’s delete and brings it back when refused', async () => {
    const answer = deferred<unknown>()
    apiFetch.mockReturnValue(answer.promise)
    const { failed } = failedThread()
    const rows = () =>
      spaceRows({
        spaceId: 'p1',
        hostId: 'local',
        tree: [TREE_ROW],
        folders: {},
        threads: entityStore.getState().byKind.thread,
        decorations: undefined,
        operations: useLocalOperationsStore.getState().ops,
      }).map((row) => row.id)
    expect(rows()).toEqual(['c1'])

    act(() => failed().remove())
    expect(rows()).toEqual([])

    await act(async () => answer.reject(new Error('refused')))
    expect(rows()).toEqual(['c1'])
  })

  it('keeps reading as deleting once the daemon has accepted the delete', async () => {
    apiFetch.mockResolvedValue(undefined)
    const { failed } = failedThread()
    const deleting = renderHook(() => useThreadDeleting('c1')).result
    await act(async () => failed().remove())
    expect(deleting.current).toBe(true)
  })
})
