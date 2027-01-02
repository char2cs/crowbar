import { events, followTheme, request } from '@crowbar/pane-sdk'
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { LifecycleMessage } from '@/review/session/lifecycle-message'
import { ReviewEntry } from '@/review/review-entry'
import type { ReviewClient } from '@/review/review-client'
import { revealParams } from '@/review/session/reveal-params'

vi.mock('@crowbar/pane-sdk', () => ({
  followTheme: vi.fn(),
  request: vi.fn(),
  events: { on: vi.fn() },
}))
vi.mock('@/review/pane/branch-review-pane', () => ({
  BranchReviewPane: (props: {
    wsId: string
    view: string
    diffStyle: string
    isActivePane: boolean
    reveal?: { path: string }
    onViewChange(view: 'files'): void
  }) => (
    <button onClick={() => props.onViewChange('files')}>
      {`${props.wsId} ${props.view} ${props.diffStyle} ${props.isActivePane} ${props.reveal?.path ?? '-'}`}
    </button>
  ),
}))

function fakeClient() {
  let listener: (message: LifecycleMessage) => void = () => undefined
  function subscribe(next: (message: LifecycleMessage) => void) {
    listener = next
    return vi.fn()
  }
  const client: ReviewClient = {
    onLifecycle: vi.fn(subscribe),
    onTheme: vi.fn(() => vi.fn()),
    setState: vi.fn(),
  }
  const send = (message: Partial<LifecycleMessage>) =>
    act(() => listener({ paneId: 'p1', event: 'mount', params: {}, state: undefined, ...message }))
  return { client, send }
}

beforeEach(() => {
  vi.mocked(followTheme).mockReset()
  vi.mocked(request).mockReset()
  vi.mocked(request).mockResolvedValue([])
  vi.mocked(events.on).mockReturnValue(vi.fn())
})

describe('ReviewEntry', () => {
  it('renders nothing until the shell says which review to open and follows the theme', () => {
    const { client } = fakeClient()

    const { container } = render(<ReviewEntry client={client} />)

    expect(container.textContent).toBe('')
    expect(followTheme).toHaveBeenCalledWith(client)
  })

  it.each([
    {
      name: 'opens the review of the page params, on the saved view, at the requested path',
      messages: [
        {
          params: { threadId: 'ws-1', ...revealParams('src/a.ts', 1) },
          state: { diffStyle: 'unified' },
        },
      ],
      shown: 'ws-1 files unified true src/a.ts',
    },
    {
      name: 'reveals another path when the open pane is activated again',
      messages: [
        { params: { threadId: 'ws-1' } },
        { event: 'activate', params: { ...revealParams('b.ts', 2) } },
      ],
      shown: 'ws-1 files split true b.ts',
    },
    {
      name: 'goes inactive when parked',
      messages: [
        { params: { threadId: 'ws-1' } },
        { event: 'activate', params: { ...revealParams('b.ts', 2) } },
        { event: 'park' },
      ],
      shown: 'ws-1 files split false b.ts',
    },
  ] as const)('$name', ({ messages, shown }) => {
    const { client, send } = fakeClient()
    render(<ReviewEntry client={client} />)

    messages.forEach((message) => send(message))

    expect(screen.getByRole('button').textContent).toBe(shown)
  })

  it('asks git.log on load and again when the branch changes', async () => {
    const changed: (() => void)[] = []
    vi.mocked(events.on).mockImplementation((name, handler) => {
      if (name !== 'git.status-changed') return vi.fn()
      changed.push(() => handler({ folderId: 'f', threadIds: ['ws-1'] }))
      return vi.fn()
    })
    const { client, send } = fakeClient()
    render(<ReviewEntry client={client} />)
    send({ params: { threadId: 'ws-1' } })

    await waitFor(() => expect(request).toHaveBeenCalledTimes(1))
    expect(request).toHaveBeenCalledWith('git.log', { workspace: 'ws-1', limit: 50, skip: 0 })
    act(() => changed.forEach((handler) => handler()))

    await waitFor(() => expect(request).toHaveBeenCalledTimes(2))
  })

  it('lets the review change its own view', () => {
    const { client, send } = fakeClient()
    render(<ReviewEntry client={client} />)
    send({ params: { threadId: 'ws-1' } })

    fireEvent.click(screen.getByRole('button'))

    expect(screen.getByRole('button').textContent).toBe('ws-1 files split true -')
  })
})
