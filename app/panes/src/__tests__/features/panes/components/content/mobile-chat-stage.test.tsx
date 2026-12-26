import { createElement } from 'react'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))
vi.mock('@/features/panes/components/content/pane-chat-view', () => ({
  PaneChatView: (props: { chatId: string; alongsideEditor: boolean; chatFillsPane: boolean }) =>
    createElement('div', {
      'data-testid': 'chat-view',
      'data-chat': props.chatId,
      'data-header': String(props.alongsideEditor || props.chatFillsPane),
    }),
}))

const { MobileChatStage } = await import('@/features/panes/components/content/mobile-chat-stage')

const ambient = createWorkspaceStore('ws-1')
const renderStage = () =>
  render(
    <WorkspaceStoreContext.Provider value={ambient}>
      <MobileChatStage />
    </WorkspaceStoreContext.Provider>,
  )

const actions = () => windowPaneStore.getState().paneActions
const open = (chatId: string) =>
  act(() => actions().openChat(chatId, { projectId: 'p1', workspaceId: 'ws-1' }))

beforeEach(() => resetWindowPaneStoreForTests())
afterEach(() => resetWindowPaneStoreForTests())

function openTwoChats() {
  open('c1')
  open('c2')
}

function openSplitFocusingFirst() {
  open('c1')
  const c1Pane = chatPaneIndex(windowPaneStore.getState().panes).get('c1')!
  act(() => actions().dropChatOnPane('c2', c1Pane, 'right', 'ws-1'))
  act(() => actions().setActivePane(c1Pane))
}

describe('MobileChatStage', () => {
  it.each([
    ['shows the focused chat alone, with no pane header', openTwoChats, 'c2', 'false'],
    ['collapses a split to its focused pane', openSplitFocusingFirst, 'c1', null],
  ])('%s', (_, setup, focusedChat, header) => {
    setup()
    renderStage()
    const views = screen.getAllByTestId('chat-view')
    expect(views).toHaveLength(1)
    expect(views[0]).toHaveAttribute('data-chat', focusedChat)
    if (header) expect(views[0]).toHaveAttribute('data-header', header)
  })

  it('offers the chat list while no chat is open', () => {
    useMobileScreenStore.setState({ chatListOpen: false })
    renderStage()
    expect(screen.queryByTestId('chat-view')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /choose a chat/i }))
    expect(useMobileScreenStore.getState().chatListOpen).toBe(true)
  })
})
