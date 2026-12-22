import { beforeEach, describe, expect, it } from 'vitest'
import { chatStore, expand } from '@/features/agent/stores/chat-store'
import { dropFeed, openFeed } from '@/features/agent/stores/feed/feed-folds'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'

beforeEach(resetChatStore)

describe('chatStore', () => {
  it('keeps what a person opened per chat, through the feed being dropped', () => {
    openFeed('chat-1')
    expand('chat-1', { 't:a': { open: true } })
    expand('chat-1', { 't:b': { open: false } })
    expand('chat-2', { 't:a': { open: false } })
    dropFeed('chat-1')
    expect(chatStore.getState().expanded).toEqual({
      'chat-1': { 't:a': { open: true }, 't:b': { open: false } },
      'chat-2': { 't:a': { open: false } },
    })
  })
})
