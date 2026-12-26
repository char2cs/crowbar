import { beforeEach, describe, expect, it } from 'vitest'
import {
  chatStore,
  expand,
  getScrollPosition,
  setScrollPosition,
} from '@/features/agent/stores/chat-store'
import { followChatLifecycle } from '@/features/agent/stores/chat-lifecycle'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { forgetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { dropFeed, openFeed } from '@/features/agent/stores/feed/feed-folds'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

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

describe('a transcript scroll position', () => {
  it.each([['never-seen'], ['c2']])('returns null for chat %s with no saved position', (id) => {
    expect(getScrollPosition(id)).toBeNull()
  })

  it('writes and reads back a position for that chat only', () => {
    setScrollPosition('c1', { stuck: false, distanceFromBottom: 240 })
    setScrollPosition('c2', { stuck: true, distanceFromBottom: 0 })

    expect(getScrollPosition('c1')).toEqual({ stuck: false, distanceFromBottom: 240 })
    expect(getScrollPosition('c2')).toEqual({ stuck: true, distanceFromBottom: 0 })
  })

  it('replaces a previous entry rather than merging it', () => {
    setScrollPosition('c1', { stuck: false, distanceFromBottom: 240 })
    setScrollPosition('c1', { stuck: true, distanceFromBottom: 400 })

    expect(getScrollPosition('c1')).toEqual({ stuck: true, distanceFromBottom: 400 })
  })

  it('is forgotten with its chat, and only that one', () => {
    const stop = followChatLifecycle()
    writeChat({ id: 'c1' })
    setScrollPosition('c1', { stuck: false, distanceFromBottom: 240 })
    setScrollPosition('c2', { stuck: false, distanceFromBottom: 8 })

    forgetEntities('chat', ['c1'])

    expect(getScrollPosition('c1')).toBeNull()
    expect(getScrollPosition('c2')).toEqual({ stuck: false, distanceFromBottom: 8 })
    stop()
  })

  it('survives the workspace store that was live when it was written being replaced by a new one', () => {
    createWorkspaceStore('w1')
    setScrollPosition('c1', { stuck: false, distanceFromBottom: 500 })
    createWorkspaceStore('w1')

    expect(getScrollPosition('c1')).toEqual({ stuck: false, distanceFromBottom: 500 })
  })
})
