import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { MobileChatTitle } from '@/components/layout/mobile/mobile-chat-title'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetChatStore()
})
afterEach(() => resetWindowPaneStoreForTests())

describe('MobileChatTitle', () => {
  it.each([
    ['no chat is focused', () => undefined],
    [
      'the focused chat is unknown',
      () =>
        windowPaneStore
          .getState()
          .paneActions.openChat('c1', { projectId: 'p1', workspaceId: 'ws-1' }),
    ],
  ])('renders nothing while %s', (_state, arrange) => {
    act(arrange)
    const { container } = render(<MobileChatTitle />)

    expect(container).toBeEmptyDOMElement()
  })

  it('heads the screen with the focused chat’s title', () => {
    act(() =>
      windowPaneStore
        .getState()
        .paneActions.openChat('c1', { projectId: 'p1', workspaceId: 'ws-1' }),
    )
    act(() => writeChat({ id: 'c1', workspaceId: 'ws-1', title: 'Fix the build' }))
    render(<MobileChatTitle />)

    expect(screen.getByRole('heading', { name: 'Fix the build' })).toBeInTheDocument()
  })
})
