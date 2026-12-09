import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { LifecycleMessage } from '@/review/entry/lifecycle-message'
import type { ReviewClient } from '@/review/entry/review-client'
import { useReviewSession } from '@/review/entry/use-review-session'

function fakeClient() {
  const listeners: ((message: LifecycleMessage) => void)[] = []
  const stop = vi.fn()
  const client: ReviewClient = {
    onLifecycle: vi.fn((listener) => {
      listeners.push(listener)
      return stop
    }),
    onTheme: vi.fn(() => vi.fn()),
    setState: vi.fn(),
  }
  const send = (message: Partial<LifecycleMessage>) =>
    act(() =>
      listeners.forEach((listener) =>
        listener({ paneId: 'p1', event: 'mount', params: {}, state: undefined, ...message }),
      ),
    )
  return { client, send, stop }
}

describe('useReviewSession', () => {
  it('follows the lifecycle of the pane', () => {
    const { client, send } = fakeClient()
    const { result } = renderHook(() => useReviewSession(client))

    send({ params: { thread: 'ws-1', path: 'a.ts' } })
    send({ event: 'deactivate' })

    expect(result.current.session).toMatchObject({
      wsId: 'ws-1',
      view: 'files',
      active: false,
      reveal: { path: 'a.ts', nonce: 1 },
    })
  })

  it('saves the view and layout so the pane comes back the same', () => {
    const { client } = fakeClient()
    const { result } = renderHook(() => useReviewSession(client))
    expect(client.setState).toHaveBeenLastCalledWith({ view: 'conversation', diffStyle: 'split' })

    act(() => result.current.setView('files'))
    act(() => result.current.setDiffStyle('unified'))

    expect(client.setState).toHaveBeenLastCalledWith({ view: 'files', diffStyle: 'unified' })
  })

  it('stops listening when it unmounts', () => {
    const { client, stop } = fakeClient()
    const hook = renderHook(() => useReviewSession(client))

    hook.unmount()

    expect(stop).toHaveBeenCalledTimes(1)
  })
})
