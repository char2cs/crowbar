import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { useSendPin } from '@/features/agent/transcript/hooks/pin/use-send-pin'

const send = (requestId: string) =>
  chatStore.setState({ sending: { 'chat-1': [{ requestId, wsId: 'ws-1', text: requestId }] } })

interface Props {
  working: boolean
}

function watch(start: Props) {
  const setPinnedId = vi.fn()
  const stick = vi.fn()
  const landed = () => true
  const view = renderHook(
    (props: Props) =>
      useSendPin({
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

beforeEach(() =>
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {}, expanded: {} }),
)

describe('useSendPin', () => {
  it.each([
    { name: 'a prompt that is being sent while nothing works', working: false, pinned: true },
    { name: 'nothing for a prompt sent behind a running turn', working: true, pinned: false },
  ])('pins $name', ({ working, pinned }) => {
    const { setPinnedId, stick } = watch({ working })
    act(() => send('r2'))
    expect(stick.mock.calls.length > 0).toBe(pinned)
    expect(setPinnedId.mock.calls).toEqual(pinned ? [['p:r2']] : [])
  })

  it('pins a queued prompt once the daemon sends it', () => {
    const l = ledger()
    const { setPinnedId } = watch({ working: true })
    act(() => seedFeed('chat-1', [l.queue('r2', 'later')]))
    expect(setPinnedId).not.toHaveBeenCalled()
    act(() => seedFeed('chat-1', [l.prompt('r2', 'later')]))
    expect(setPinnedId).toHaveBeenCalledWith('p:r2')
  })

  it('pins nothing for prompts that were on their way before they were watched', () => {
    send('r1')
    const { setPinnedId } = watch({ working: false })
    expect(setPinnedId).not.toHaveBeenCalled()
  })
})
