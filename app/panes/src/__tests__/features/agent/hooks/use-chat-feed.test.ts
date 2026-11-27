import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { resetChatStore } from '@/__tests__/__fixtures__/agent-chat'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/ledger-rows'
import { useDisplayRows } from '@/features/agent/hooks/use-chat-feed'

beforeEach(resetChatStore)

describe('useDisplayRows', () => {
  it('groups a feed once for all who read it', () => {
    const l = ledger()
    seedFeed('chat-1', [l.start('turn-1'), l.tool('turn-1', 'a', 'pre')])
    const first = renderHook(() => useDisplayRows('chat-1'))
    const second = renderHook(() => useDisplayRows('chat-1'))
    expect(second.result.current).toBe(first.result.current)

    seedFeed('chat-1', [l.tool('turn-1', 'b', 'pre')])
    first.rerender()
    second.rerender()
    expect(first.result.current[0]!.members).toEqual(['t:a', 't:b'])
    expect(second.result.current).toBe(first.result.current)
  })
})
