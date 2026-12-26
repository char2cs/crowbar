import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import '@/features/agent/stores/outbox/chat-outbox'
import { followChatLifecycle } from '@/features/agent/stores/chat-lifecycle'
import { chatStore, expand } from '@/features/agent/stores/chat-store'
import { openFeed } from '@/features/agent/stores/feed/feed-folds'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  forgetEntities,
  markProjectsSynced,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const panes = () => windowPaneStore.getState().panes
const actions = () => windowPaneStore.getState().paneActions

const failedMessage = {
  requestId: 'r1',
  wsId: 'w',
  text: 'hi',
  acceptsDuring: [],
  state: 'failed' as const,
}

let stop = () => {}

beforeEach(() => {
  resetEntities()
  resetChatStore()
  resetWindowPaneStoreForTests()
  stop = followChatLifecycle()
})

afterEach(() => stop())

describe('a chat the daemon deleted', () => {
  it('takes its feed, its waiting prompts, its opened rows and its pane with it', () => {
    writeChat({ id: 'c1' })
    openFeed('c1')
    chatStore.setState({ outbox: { c1: [failedMessage] } })
    actions().openChat('c1')
    expand('c1', { 't:a': { open: true } })

    forgetEntities('chat', ['c1'])

    expect(chatStore.getState().feeds.c1).toBeUndefined()
    expect(chatStore.getState().outbox.c1).toBeUndefined()
    expect(chatStore.getState().expanded.c1).toBeUndefined()
    expect(chatPaneIndex(panes()).has('c1')).toBe(false)
  })
})

describe('a runner leaving its chat', () => {
  it('frees the pane that showed that runner, and only that one', () => {
    writeChat({ id: 'c1', liveRunnerId: 'r1' })
    actions().openChat('c1', { runnerId: 'r1' })
    const paneId = chatPaneIndex(panes()).get('c1')!

    writeChat({ id: 'c1', title: 'renamed' })
    expect(panes()[paneId]?.runnerId).toBe('r1')

    writeChat({ id: 'c1', liveRunnerId: '' })
    expect(panes()[paneId]?.runnerId).toBeNull()
  })
})

describe('a chat that starts working with no pane on it', () => {
  it.each([
    { when: 'once the snapshot has landed', synced: true, adopted: true },
    { when: 'never while the first snapshot is still landing', synced: false, adopted: false },
  ])('is adopted in the background: $when', ({ synced, adopted }) => {
    if (synced) markProjectsSynced()
    writeChat({ id: 'c1', projectId: 'p1', workspaceId: 'w1' })
    writeChat({ id: 'c1', working: true })

    expect(chatPaneIndex(panes()).has('c1')).toBe(adopted)
  })
})
