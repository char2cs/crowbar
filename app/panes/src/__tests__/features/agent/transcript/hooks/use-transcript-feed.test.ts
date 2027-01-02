import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { chatStore } from '@/features/agent/stores/chat-store'
import { useTranscriptFeed } from '@/features/agent/transcript/hooks/use-transcript-feed'

beforeEach(() =>
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {}, expanded: {} }),
)

describe('useTranscriptFeed', () => {
  it.each([
    { name: 'a chat with rows', chatId: 'chat-1', rows: 1 },
    { name: 'a chat nobody fed', chatId: 'nobody', rows: 0 },
  ])('gathers the rows, pin and scroll of $name', ({ chatId, rows }) => {
    seedFeed('chat-1', [ledger().prompt('r1', 'look')])
    const { result } = renderHook(() => useTranscriptFeed({ chatId, working: false }))
    expect(result.current.model.rows).toHaveLength(rows)
    expect(result.current.pin.pinnedId).toBeNull()
    expect(result.current.released).toBe(false)
    expect(result.current.away).toBe(false)
    expect(result.current.handover.id).toBeUndefined()
    expect(result.current.scroll.anchor.scrollRef.current).toBeNull()
  })
})
