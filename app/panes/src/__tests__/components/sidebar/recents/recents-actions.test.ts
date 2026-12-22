import { beforeEach, describe, expect, it, vi } from 'vitest'

const { openChatRoute } = vi.hoisted(() => ({ openChatRoute: vi.fn(() => true) }))
vi.mock('@/components/layout/action/open-actions', () => ({ openChatRoute }))
vi.mock('@/features/panes/lib/buffer/release-closed-chat', () => ({
  releaseClosedChat: vi.fn(async () => {}),
}))

import {
  closeRecent,
  closeRecentChat,
  focusRecent,
} from '@/components/sidebar/recents/recents-actions'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { viewChatIds } from '@/features/panes/lib/view/view-state'
function viewOf(chatId: string): string {
  const { panes } = windowPaneStore.getState()
  return panes[chatPaneIndex(panes).get(chatId)!].viewId!
}

beforeEach(() => {
  vi.clearAllMocks()
  resetWindowPaneStoreForTests()
  const { paneActions } = windowPaneStore.getState()
  paneActions.setActiveProject('p1')
  paneActions.openChat('chat-a', { workspaceId: 'ws-1' })
  paneActions.openChat('chat-b', { workspaceId: 'ws-1' })
})

function groupWithChatBFocused(): void {
  const { paneActions } = windowPaneStore.getState()
  const paneA = chatPaneIndex(windowPaneStore.getState().panes).get('chat-a')!
  paneActions.dropChatOnPane('chat-b', paneA, 'right')
  paneActions.setActivePane(chatPaneIndex(windowPaneStore.getState().panes).get('chat-b')!)
}

describe('focusRecent', () => {
  it.each([
    {
      name: 'switches to the row’s view, then routes to its chat',
      arrange: () => undefined,
      routed: 'chat-a',
    },
    {
      name: 'focuses the member of a group that was focused last',
      arrange: groupWithChatBFocused,
      routed: 'chat-b',
    },
  ])('$name', ({ arrange, routed }) => {
    arrange()
    focusRecent(viewOf('chat-a'), vi.fn() as never)
    expect(windowPaneStore.getState().activeViewId).toBe(viewOf('chat-a'))
    expect(openChatRoute).toHaveBeenCalledWith(routed, expect.anything())
  })

  it('is a no-op for a row that no longer exists', () => {
    focusRecent('gone', vi.fn() as never)
    expect(openChatRoute).not.toHaveBeenCalled()
  })
})

describe('closeRecent / closeRecentChat', () => {
  it('closeRecent ends the whole view — its row goes in one press', () => {
    const view = viewOf('chat-a')
    closeRecent(view)
    expect(windowPaneStore.getState().viewOrder).not.toContain(view)
    expect(chatPaneIndex(windowPaneStore.getState().panes).has('chat-a')).toBe(false)
  })

  it('closeRecentChat takes one member out of a group, leaving the rest grouped', () => {
    const { paneActions } = windowPaneStore.getState()
    paneActions.openChat('chat-c', { workspaceId: 'ws-1' })
    const paneA = chatPaneIndex(windowPaneStore.getState().panes).get('chat-a')!
    paneActions.dropChatOnPane('chat-b', paneA, 'right')
    paneActions.dropChatOnPane('chat-c', paneA, 'bottom')
    const group = viewOf('chat-a')

    closeRecentChat('chat-b')

    expect(viewChatIds(windowPaneStore.getState(), group)).toEqual(['chat-a', 'chat-c'])
  })
})
