import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { LifecycleMessage } from '@/review/session/lifecycle-message'
import type { ReviewClient } from '@/review/review-client'
import { useReviewSession } from '@/review/session/use-review-session'
import { revealParams } from '@/review/session/reveal-params'

function fakeClient() {
  const listeners: ((message: LifecycleMessage) => void)[] = []
  const stop = vi.fn()
  function subscribe(listener: (message: LifecycleMessage) => void) {
    listeners.push(listener)
    return stop
  }
  const client: ReviewClient = {
    onLifecycle: vi.fn(subscribe),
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
  it.each([
    { events: ['deactivate'], active: false },
    { events: ['deactivate', 'activate'], active: true },
  ] as const)('after $events the pane is active=$active', ({ events, active }) => {
    const { client, send } = fakeClient()
    const { result } = renderHook(() => useReviewSession(client))

    send({ params: { threadId: 'ws-1', ...revealParams('a.ts', 1) } })
    events.forEach((event) => send({ event }))

    expect(result.current.session).toMatchObject({ wsId: 'ws-1', view: 'files', active })
  })

  it('saves nothing before the shell has sent the saved state', () => {
    const { client, send } = fakeClient()
    renderHook(() => useReviewSession(client))
    expect(client.setState).not.toHaveBeenCalled()

    send({ params: { threadId: 'ws-1' }, state: { view: 'files' } })

    expect(client.setState).toHaveBeenCalledTimes(1)
    expect(client.setState).toHaveBeenCalledWith({ view: 'files', diffStyle: 'split' })
  })

  it('saves the view and layout so the pane comes back the same', () => {
    const { client, send } = fakeClient()
    const { result } = renderHook(() => useReviewSession(client))
    send({ params: { threadId: 'ws-1' } })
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
