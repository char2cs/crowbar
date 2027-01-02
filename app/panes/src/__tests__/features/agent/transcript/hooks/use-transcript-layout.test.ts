import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { chatStore } from '@/features/agent/stores/chat-store'
import { useTranscriptFeed } from '@/features/agent/transcript/hooks/use-transcript-feed'
import { useTranscriptLayout } from '@/features/agent/transcript/hooks/use-transcript-layout'

beforeEach(() =>
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {}, expanded: {} }),
)

describe('useTranscriptLayout', () => {
  it.each([
    { name: 'a chat with rows', chatId: 'chat-1', empty: false },
    { name: 'a chat nobody fed', chatId: 'nobody', empty: true },
  ])('lays out $name with no floor before anything is pinned', ({ chatId, empty }) => {
    seedFeed('chat-1', [ledger().prompt('r1', 'look')])
    const { result } = renderHook(() => {
      const feed = useTranscriptFeed({ chatId, working: false })
      return useTranscriptLayout({ chatId, feed, dockHeight: 0, headerClearancePx: 0 })
    })
    expect(result.current.empty).toBe(empty)
    expect(result.current.floor).toBe(0)
    expect(result.current.virtualizer.options.count).toBe(empty ? 0 : 1)
  })
})
