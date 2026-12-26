import { act, fireEvent, render, renderHook, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import {
  ThreadNoticesProvider,
  useThreadNotices,
} from '@/features/agent/transcript/rows/thread-notices-provider'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'

const notice = (action?: string): SlotNotice => ({
  extensionId: 'git',
  text: 'Becoming a branch',
  tone: 'muted',
  params: { branch: 'heron' },
  ...(action && { action }),
})

class NoticeFeed {
  readonly slotAction = vi.fn()
  private notices: SlotNotice[]
  private readonly listeners = new Set<(items: SlotNotice[]) => void>()

  constructor(initial: SlotNotice[]) {
    this.notices = initial
  }

  threadNotices = () => this.notices

  onThreadNotices = (listener: (items: SlotNotice[]) => void) => {
    this.listeners.add(listener)
    return () => {
      this.listeners.delete(listener)
    }
  }

  push(next: SlotNotice[]): void {
    this.notices = next
    this.listeners.forEach((listener) => listener(next))
  }
}

function Show() {
  const thread = useThreadNotices()
  return (
    <>
      {thread.notices.map((n) => (
        <button key={n.text} onClick={() => thread.onAction(n)}>
          {n.text}
        </button>
      ))}
    </>
  )
}

describe('ThreadNoticesProvider', () => {
  it('hands the notices of the client to its readers as they arrive', () => {
    const client = new NoticeFeed([])
    render(
      <ThreadNoticesProvider client={client}>
        <Show />
      </ThreadNoticesProvider>,
    )
    expect(screen.queryByRole('button')).toBeNull()
    act(() => client.push([notice()]))
    expect(screen.getByRole('button', { name: 'Becoming a branch' })).toBeInTheDocument()
  })

  it.each([
    { name: 'sends the action of a notice that has one', action: 'git.retry', sent: true },
    { name: 'sends nothing for a notice without an action', action: undefined, sent: false },
  ])('$name', ({ action, sent }) => {
    const client = new NoticeFeed([notice(action)])
    render(
      <ThreadNoticesProvider client={client}>
        <Show />
      </ThreadNoticesProvider>,
    )
    fireEvent.click(screen.getByRole('button'))
    const calls = sent ? [['git', 'git.retry', { branch: 'heron' }]] : []
    expect(client.slotAction.mock.calls).toEqual(calls)
  })

  it('reads no notices outside a provider', () => {
    const { result } = renderHook(() => useThreadNotices())
    expect(result.current.notices).toEqual([])
    expect(result.current.onAction(notice('x'))).toBeUndefined()
  })
})
