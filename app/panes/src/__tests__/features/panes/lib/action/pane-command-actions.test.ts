import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { isSpaceKey } from '@/core/entities/operation/list/space-of-key'

vi.mock('@/core/entities/operation/list/space-of-key', () => ({
  isSpaceKey: vi.fn(),
}))

describe('ensurePaneChatThenOpen', () => {
  beforeEach(() => {
    resetWindowPaneStoreForTests()
    vi.mocked(isSpaceKey).mockReset()
  })

  it('runs openTab directly when the pane already has a chat — never asks what the key is', async () => {
    const { ensurePaneChatThenOpen } =
      await import('@/features/panes/lib/action/pane-command-actions')
    windowPaneStore.getState().paneActions.openChat('existing-chat', { runnerId: 'runner-1' })
    const openTab = vi.fn()

    ensurePaneChatThenOpen('ws-1', ROOT_PANE_ID, openTab)

    expect(openTab).toHaveBeenCalledExactlyOnceWith(ROOT_PANE_ID, 'ws-1')
    expect(isSpaceKey).not.toHaveBeenCalled()
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.chatId).toBe('existing-chat')
  })

  it.each([
    ['attaches the thread of the key to a chatless pane, then opens', false, 'ws-1'],
    ['does nothing for a Space root, which no thread owns', true, null],
  ])('%s', async (_, spaceRoot, owningChat) => {
    const { ensurePaneChatThenOpen } =
      await import('@/features/panes/lib/action/pane-command-actions')
    vi.mocked(isSpaceKey).mockReturnValue(spaceRoot)
    const openTab = vi.fn()

    ensurePaneChatThenOpen('ws-1', ROOT_PANE_ID, openTab)

    expect(isSpaceKey).toHaveBeenCalledWith('ws-1')
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.chatId).toBe(owningChat)
    expect(openTab).toHaveBeenCalledTimes(owningChat ? 1 : 0)
  })

  it('reveals a pane already showing the owning chat rather than duplicating it into this one', async () => {
    const { ensurePaneChatThenOpen } =
      await import('@/features/panes/lib/action/pane-command-actions')
    const paneActions = windowPaneStore.getState().paneActions
    const otherPaneId = paneActions.splitPane(ROOT_PANE_ID, 'horizontal')
    if (!otherPaneId) throw new Error('split failed')
    paneActions.dropChatOnPane('ws-1', otherPaneId, 'center')
    paneActions.setActivePane(ROOT_PANE_ID)
    const openTab = vi.fn()

    ensurePaneChatThenOpen('ws-1', ROOT_PANE_ID, openTab)

    expect(windowPaneStore.getState().activePaneId).toBe(otherPaneId)
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.chatId).toBeNull()
    expect(openTab).toHaveBeenCalledExactlyOnceWith(otherPaneId, 'ws-1')
  })
})
