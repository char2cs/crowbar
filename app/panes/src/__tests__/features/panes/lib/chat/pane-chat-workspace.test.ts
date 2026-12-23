import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import {
  resolveChatWorkspaceId,
  resolveOnscreenPaneForWorkspace,
} from '@/features/panes/lib/chat/pane-chat-workspace'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

const paneActions = () => windowPaneStore.getState().paneActions

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetChatStore()
})

const openOnScreen = () => paneActions().openChat('c1', { workspaceId: 'ws-a' })
const openThenListed = () => {
  openOnScreen()
  writeChat({ id: 'c1' })
}
const nothingOpen = () => {}

describe('resolveChatWorkspaceId', () => {
  it.each([
    [
      'answers from the pane record the opening gesture wrote',
      openOnScreen,
      'c1',
      undefined,
      'ws-a',
    ],
    [
      'prefers the record over the caller’s hint when the two disagree',
      openOnScreen,
      'c1',
      'ws-other',
      'ws-a',
    ],
    [
      'answers with the chat’s own thread once listed, not the pane record',
      openThenListed,
      'c1',
      'ws-a',
      'c1',
    ],
    ['falls back to the hint for a chat not on screen', nothingOpen, 'c1', 'ws-a', 'ws-a'],
    [
      'is null when nothing can name a workspace for the chat',
      nothingOpen,
      'c-ghost',
      undefined,
      null,
    ],
  ])('%s', (_, setup, chatId, hint, expected) => {
    setup()

    expect(resolveChatWorkspaceId(chatId, hint)).toBe(expected)
  })
})

describe('resolveOnscreenPaneForWorkspace', () => {
  it('returns null when the active pane already belongs to the target workspace', () => {
    paneActions().openChat('c1', { workspaceId: 'ws-a' })
    paneActions().setActivePane(ROOT_PANE_ID)

    expect(resolveOnscreenPaneForWorkspace('ws-a')).toBeNull()
  })

  it('names the on-screen sibling pane that belongs to the target workspace', () => {
    paneActions().openChat('c1', { workspaceId: 'ws-a' })
    paneActions().dropChatOnPane('c2', ROOT_PANE_ID, 'right', 'ws-b')
    const secondPaneId = chatPaneIndex(windowPaneStore.getState().panes).get('c2')
    paneActions().setActivePane(ROOT_PANE_ID)

    expect(resolveOnscreenPaneForWorkspace('ws-b')).toBe(secondPaneId)
  })

  it('returns null when no on-screen pane belongs to the target workspace', () => {
    paneActions().openChat('c1', { workspaceId: 'ws-a' })
    paneActions().setActivePane(ROOT_PANE_ID)

    expect(resolveOnscreenPaneForWorkspace('ws-nobody-showing')).toBeNull()
  })

  it('never targets a pane sitting in a PARKED (off-screen) view', () => {
    paneActions().openChat('c2', { workspaceId: 'ws-b' })
    paneActions().openChat('c1', { workspaceId: 'ws-a' })

    expect(resolveOnscreenPaneForWorkspace('ws-b')).toBeNull()
  })

  it('targets the pane of a listed chat by its thread, not the pane record', () => {
    paneActions().openChat('t-b', { workspaceId: 'ws-a' })
    paneActions().setActivePane(ROOT_PANE_ID)
    writeChat({ id: 't-b' })

    expect(resolveOnscreenPaneForWorkspace('t-b')).toBeNull()
    paneActions().dropChatOnPane('c2', ROOT_PANE_ID, 'right', 'ws-c')
    expect(resolveOnscreenPaneForWorkspace('ws-a')).toBeNull()
    expect(resolveOnscreenPaneForWorkspace('t-b')).toBe(ROOT_PANE_ID)
  })
})
