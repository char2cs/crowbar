import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { chatStore } from '@/features/agent/stores/chat-store'
import { usePinRelease, usePinState } from '@/features/agent/transcript/hooks/pin/use-pin-state'

beforeEach(() =>
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {}, expanded: {} }),
)

describe('usePinState', () => {
  it('knows the pinned turn is over once its prompt left pending and nothing works', () => {
    const l = ledger()
    seedFeed('chat-1', [l.prompt('r1', 'one')])
    const view = renderHook(({ working }) => usePinState({ chatId: 'chat-1', working }), {
      initialProps: { working: false },
    })
    expect(view.result.current.pinnedId).toBeNull()
    expect(view.result.current.turnOver).toBe(false)

    act(() => view.result.current.setPinnedId('p:r1'))
    expect(view.result.current.pinnedId).toBe('p:r1')
    expect(view.result.current.turnOver).toBe(false)

    act(() => seedFeed('chat-1', [l.start('turn-1', 'r1'), l.end('turn-1')]))
    expect(view.result.current.turnOver).toBe(true)
    view.rerender({ working: true })
    expect(view.result.current.turnOver).toBe(false)
  })
})

describe('usePinRelease', () => {
  it('releases once the turn is over while the bottom is held and keeps it released', () => {
    const view = renderHook(
      ({ turnOver, holding }) => usePinRelease({ pinnedId: 'p:r1', turnOver, holding }),
      {
        initialProps: { turnOver: false, holding: false },
      },
    )
    expect(view.result.current).toBe(false)
    view.rerender({ turnOver: true, holding: false })
    expect(view.result.current).toBe(false)
    view.rerender({ turnOver: true, holding: true })
    expect(view.result.current).toBe(true)
    view.rerender({ turnOver: true, holding: false })
    expect(view.result.current).toBe(true)
    view.rerender({ turnOver: false, holding: false })
    expect(view.result.current).toBe(false)
  })
})
