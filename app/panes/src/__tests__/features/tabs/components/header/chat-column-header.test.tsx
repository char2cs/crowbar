import { render, screen } from '@testing-library/react'
import { createElement } from 'react'
import { afterEach, describe, expect, it } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/tabs/components/header/chat-column-header.test.tsx
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import { ChatColumnHeader } from '@/features/tabs/components/header/chat-column-header'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
=======
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import { ChatColumnHeader } from '@/features/tabs/components/header/chat-column-header'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/tabs/components/chat-column-header.test.tsx
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/agent-chat'
import {
  resetEntities,
  seedRepos,
  type Repo,
  type Workspace,
} from '@/__tests__/__fixtures__/sidebar-entities'

function makeChat(overrides: Partial<AgentChat> = {}): AgentChat {
  return {
    id: 'chat-1',
    workspaceId: 'w1',
    title: 'My Chat',
    liveRunnerId: '',
    terminalSessionId: '',
    activeProviderId: '',
    createdAt: new Date().toISOString(),
    parentId: '',
    ...overrides,
  } as AgentChat
}

const REPO = {
  id: 'repo-1',
  name: 'crowbar',
  workspaces: [{ id: 'w1', branch: 'fix/refactor-chats' } as Workspace],
} as Repo

function renderHeader() {
  const store = createWorkspaceStore('w1')
  resetChatStore()
  writeChat(makeChat())
  return render(
    createElement(
      WorkspaceStoreContext.Provider,
      { value: store },
      createElement(ChatColumnHeader, {
        chatId: 'chat-1',
        wsId: 'w1',
        isBottomPane: false,
      }),
    ),
  )
}

describe('ChatColumnHeader', () => {
  afterEach(resetEntities)

  it.each([
    ['branch route, the extension pushes it', 'chat-thread-header-route'],
    ['branch-review shortcut', 'branch-review-shortcut'],
  ])('draws no %s of its own', (_, testId) => {
    seedRepos([REPO])
    renderHeader()
    expect(screen.queryByTestId(testId)).not.toBeInTheDocument()
  })

  it('carries the window drag region', () => {
    renderHeader()
    expect(screen.getByTestId('pane-top-row')).toHaveAttribute('data-tauri-drag-region')
  })

  it("renders the chat's own identity header", () => {
    renderHeader()
    expect(screen.getByTestId('chat-thread-header')).toHaveTextContent('My Chat')
  })

  it('takes the chat’s own glass: the progressive-blur dissolve', () => {
    renderHeader()
    expect(screen.getByTestId('edge-dissolve')).toBeInTheDocument()
  })

  it('renders no close-view control of its own', () => {
    renderHeader()
    expect(screen.queryByRole('button', { name: 'Close view' })).not.toBeInTheDocument()
  })
})
