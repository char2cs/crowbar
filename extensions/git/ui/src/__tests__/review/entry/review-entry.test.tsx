import { followTheme } from '@crowbar/pane-sdk'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { LifecycleMessage } from '@/review/entry/lifecycle-message'
import { ReviewEntry } from '@/review/entry/review-entry'
import type { ReviewClient } from '@/review/entry/review-client'

vi.mock('@crowbar/pane-sdk', () => ({ followTheme: vi.fn() }))
vi.mock('@/review/components/branch-review-pane', () => ({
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
  const client: ReviewClient = {
    onLifecycle: vi.fn((next) => {
      listener = next
      return vi.fn()
    }),
    onTheme: vi.fn(() => vi.fn()),
    setState: vi.fn(),
  }
  const send = (message: Partial<LifecycleMessage>) =>
    act(() => listener({ paneId: 'p1', event: 'mount', params: {}, state: undefined, ...message }))
  return { client, send }
}

beforeEach(() => {
  vi.mocked(followTheme).mockReset()
})

describe('ReviewEntry', () => {
  it('renders nothing until the shell says which review to open and follows the theme', () => {
    const { client } = fakeClient()

    const { container } = render(<ReviewEntry client={client} />)

    expect(container.textContent).toBe('')
    expect(followTheme).toHaveBeenCalledWith(client)
  })

  it('opens the review of the page params, on the saved view, at the requested path', () => {
    const { client, send } = fakeClient()
    render(<ReviewEntry client={client} />)

    send({ params: { thread: 'ws-1', path: 'src/a.ts' }, state: { diffStyle: 'unified' } })

    expect(screen.getByRole('button').textContent).toBe('ws-1 files unified true src/a.ts')
  })

  it('reveals another path when the open pane is activated again and goes inactive when parked', () => {
    const { client, send } = fakeClient()
    render(<ReviewEntry client={client} />)
    send({ params: { thread: 'ws-1' } })

    send({ event: 'activate', params: { path: 'b.ts' } })
    expect(screen.getByRole('button').textContent).toBe('ws-1 files split true b.ts')
    send({ event: 'park' })

    expect(screen.getByRole('button').textContent).toBe('ws-1 files split false b.ts')
  })

  it('lets the review change its own view', () => {
    const { client, send } = fakeClient()
    render(<ReviewEntry client={client} />)
    send({ params: { thread: 'ws-1' } })

    fireEvent.click(screen.getByRole('button'))

    expect(screen.getByRole('button').textContent).toBe('ws-1 files split true -')
  })
})
