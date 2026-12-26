import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import { useOutboxPin } from '@/features/agent/transcript/hooks/pin/use-outbox-pin'

const item = (requestId: string, state: OutboxItem['state'] = 'sending'): OutboxItem => ({
  requestId,
  wsId: 'ws-1',
  text: requestId,
  state,
  acceptsDuring: [],
})

const outboxOf = (...items: OutboxItem[]) => chatStore.setState({ outbox: { 'chat-1': items } })

interface Props {
  working: boolean
}

function watch(start: Props) {
  const setPinnedId = vi.fn()
  const stick = vi.fn()
  const landed = () => true
  const view = renderHook(
    (props: Props) =>
      useOutboxPin({
        chatId: 'chat-1',
        pinnedId: null,
        setPinnedId,
        working: props.working,
        landed,
        stick,
      }),
    { initialProps: start },
  )
  return { setPinnedId, stick, view }
}

beforeEach(() => chatStore.setState({ feeds: {}, outbox: {}, expanded: {} }))

describe('useOutboxPin', () => {
  it.each([
    { name: 'a prompt that is being sent while nothing works', working: false, pinned: true },
    { name: 'nothing for a prompt sent behind a running turn', working: true, pinned: false },
  ])('pins $name', ({ working, pinned }) => {
    const { setPinnedId, stick } = watch({ working })
    act(() => outboxOf(item('r2')))
    expect(stick.mock.calls.length > 0).toBe(pinned)
    expect(setPinnedId.mock.calls).toEqual(pinned ? [['p:r2']] : [])
  })

  it('pins a queued prompt once the turn ends and it is sent', () => {
    const { setPinnedId, view } = watch({ working: true })
    act(() => outboxOf(item('r2', 'queued')))
    view.rerender({ working: false })
    act(() => outboxOf(item('r2', 'sending')))
    expect(setPinnedId).toHaveBeenCalledWith('p:r2')
  })

  it('pins nothing for prompts that were in the outbox before it was watched', () => {
    outboxOf(item('r1'))
    const { setPinnedId } = watch({ working: false })
    expect(setPinnedId).not.toHaveBeenCalled()
  })
})
