import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useThreadLifecycle } from '@/features/agent/pane/frame/use-thread-lifecycle'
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

describe('useThreadLifecycle', () => {
  it.each([
    { state: 'pending' as const, shown: 'pending' },
    { state: 'ready' as const, shown: undefined },
    { state: 'running' as const, shown: undefined },
  ])('reads a $state thread as $shown', ({ state, shown }) => {
    setThread(state)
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

  it.each([
    {
      name: 'retries',
      act: 'retry' as const,
      path: '/v1/spaces/p1/threads/c1/retry',
      method: 'POST',
      meanwhile: 'pending',
      title: 'Could not retry that thread',
    },
    {
      name: 'deletes',
      act: 'remove' as const,
      path: '/v1/spaces/p1/threads/c1',
      method: 'DELETE',
      meanwhile: undefined,
      title: 'Could not delete that thread',
    },
  ])(
    '$name at once and puts the thread back with a toast when refused',
    async ({ act: verb, path, method, meanwhile, title }) => {
      const answer = deferred<unknown>()
      apiFetch.mockReturnValue(answer.promise)
      const { failed } = failedThread()
      act(() => failed()[verb]())
      expect(apiFetch).toHaveBeenCalledWith(path, { method })
      expect(held()).toBe(meanwhile)
      await act(async () => answer.reject(new Error('refused')))
      expect(held()).toBe('failed')
      expect(addToast).toHaveBeenCalledWith(expect.objectContaining({ title }))
    },
  )
})
