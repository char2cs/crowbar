import { freshWindowPaneStore } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))
vi.mock('@/features/panes/lib/buffer/release-closed-chat', () => ({
  releaseClosedChat: vi.fn(async () => {}),
}))

import { type WindowPaneStore } from '@/features/panes/stores/window-pane-store'
import { viewChatIds, viewHasChat, viewMembers } from '@/features/panes/lib/view/view-state'
import { buildViewState } from '@/__tests__/__fixtures__/panes/view-state'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { releaseClosedChat } from '@/features/panes/lib/buffer/release-closed-chat'

describe('view records carry their members’ identity', () => {
  let store: WindowPaneStore
  const actions = () => store.getState().paneActions
  const paneOf = (chatId: string) => chatPaneIndex(store.getState().panes).get(chatId)!

  beforeEach(() => {
    store = freshWindowPaneStore()
    actions().setActiveProject('p1')
  })

  it('every opening gesture records the member’s workspace', () => {
    actions().openChat('c1', { workspaceId: 'ws-a' })
    actions().dropChatOnPane('c2', paneOf('c1'), 'right', 'ws-b')
    actions().adoptBackgroundChat('c3', 'p1', 'ws-c')

    const [grouped, background] = store.getState().viewOrder
    expect(viewMembers(store.getState(), grouped)).toEqual([
      { chatId: 'c1', workspaceId: 'ws-a' },
      { chatId: 'c2', workspaceId: 'ws-b' },
    ])
    expect(viewMembers(store.getState(), background)).toEqual([
      { chatId: 'c3', workspaceId: 'ws-c' },
    ])
  })

  it('a runner move changes the chat a pane follows, never the views or the workspace', () => {
    actions().openChat('c1', { workspaceId: 'ws-a', runnerId: 'r1' })
    const before = store.getState().viewOrder
    actions().retargetPane(paneOf('c1'), 'c1-next', 'r1')

    expect(store.getState().viewOrder).toEqual(before)
    expect(viewMembers(store.getState(), before[0])).toEqual([
      { chatId: 'c1-next', workspaceId: 'ws-a' },
    ])
  })

  it('a project switch creates and deletes no view', () => {
    actions().openChat('c1', { workspaceId: 'ws-a', projectId: 'p1' })
    actions().openChat('c2', { workspaceId: 'ws-b', projectId: 'p2' })
    const views = Object.keys(store.getState().views).sort()

    actions().setActiveProject('p2')
    actions().setActiveProject('p1')

    expect(Object.keys(store.getState().views).sort()).toEqual(views)
  })

  it('closing a view releases each member against its recorded workspace', () => {
    actions().openChat('c1', { workspaceId: 'ws-a' })
    actions().dropChatOnPane('c2', paneOf('c1'), 'right', 'ws-b')
    vi.mocked(releaseClosedChat).mockClear()

    actions().closeView(store.getState().viewOrder[0])

    const calls = vi.mocked(releaseClosedChat).mock.calls.map(([chatId, ws]) => [chatId, ws])
    expect(calls).toEqual([
      ['c1', 'ws-a'],
      ['c2', 'ws-b'],
    ])
  })
})

describe('view membership', () => {
  const twoViews = () =>
    buildViewState({
      views: [
        { id: 'v1', panes: [{ id: 'a', chatId: 'chat-a' }] },
        {
          id: 'v2',
          panes: [
            { id: 'b', chatId: 'chat-b' },
            { id: 'c', editorTabIds: ['t'] },
          ],
        },
      ],
    })

  it.each([
    ['v1', ['chat-a']],
    ['v2', ['chat-b']],
    ['gone', []],
  ])('viewChatIds lists the chats of view %s', (viewId, expected) => {
    expect(viewChatIds(twoViews(), viewId)).toEqual(expected)
  })

  it.each([
    ['v1', true],
    ['gone', false],
  ])('viewHasChat for view %s is %s', (viewId, expected) => {
    expect(viewHasChat(twoViews(), viewId)).toBe(expected)
  })
})
