import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createElement } from 'react'
import { beforeEach, afterEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/tabs/components/header/chat-only-pane-header.test.tsx
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import { ChatOnlyPaneHeader } from '@/features/tabs/components/header/chat-only-pane-header'
=======
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import { ChatOnlyPaneHeader } from '@/features/tabs/components/header/chat-only-pane-header'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/tabs/components/chat-only-pane-header.test.tsx
import { ROOT_PANE_ID, BOTTOM_PANE_ID } from '@/features/panes/constants/pane'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/window-pane-store'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/agent-chat'
import {
  seedRepos,
  type Chat,
  type Repo,
  type Workspace,
} from '@/__tests__/__fixtures__/sidebar-entities'

beforeEach(resetChatStore)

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

function makePane(overrides: Partial<PaneGroup> = {}): PaneGroup {
  return {
    id: ROOT_PANE_ID,
    type: 'group',
    chatId: 'chat-1',
    runnerId: null,
    editorTabIds: [],
    activeEditorTabId: null,
    editorOpen: false,
    viewId: null,
    ...overrides,
  }
}

const OWNER_CHAT: Chat = {
  id: 'chat-1',
  repoId: 'repo-1',
  title: 'main',
  order: 0,
  workspaceId: 'w1',
  ownsFolder: true,
}

const THREAD_CHATS: Chat[] = [
  { ...OWNER_CHAT, id: 'chat-main' },
  {
    id: 'chat-1',
    repoId: 'repo-1',
    title: 'My Chat',
    order: 1,
    workspaceId: 'w1',
    ownsFolder: false,
    parentId: 'chat-main',
  },
]

function seedRepoChats(chats: Chat[]) {
  seedRepos([
    {
      id: 'repo-1',
      projectId: 'proj-1',
      name: 'crowbar',
      avatarLabel: 'C',
      avatarColor: '#000',
      workspaces: [],
      defaultWorkspaceId: 'w1',
      defaultOwningChatId: chats[0].id,
      chats,
    } as Repo,
  ])
}

function renderHeader(pane: PaneGroup, wsId: string | null = 'w1') {
  const store = createWorkspaceStore('w1')
  writeChat({ repoId: 'repo-1', ...makeChat() })
  resetWindowPaneStoreForTests()
  if (pane.id !== BOTTOM_PANE_ID && pane.chatId) {
    windowPaneStore.getState().paneActions.openChat(pane.chatId)
  }
  return render(
    createElement(
      WorkspaceStoreContext.Provider,
      { value: store },
      createElement(ChatOnlyPaneHeader, { pane, wsId }),
    ),
  )
}

describe('ChatOnlyPaneHeader', () => {
  afterEach(() => {
    seedRepos([])
    vi.clearAllMocks()
  })

  it('carries the window drag region, same as TabBar’s own row', () => {
    renderHeader(makePane())
    const row = screen.getByTestId('pane-top-row')
    expect(row).toHaveAttribute('data-tauri-drag-region')
  })

  it('dissolves its edge into the chat’s own glass', () => {
    renderHeader(makePane())
    expect(screen.getByTestId('edge-dissolve')).toBeInTheDocument()
  })

  it("renders the chat's own identity header", () => {
    renderHeader(makePane())
    expect(screen.getByTestId('chat-thread-header')).toHaveTextContent('My Chat')
  })

  it('draws no branch route of its own, the extension pushes it', () => {
    seedRepos([
      {
        id: 'repo-1',
        name: 'crowbar',
        workspaces: [{ id: 'w1', branch: 'fix/refactor-chats' } as Workspace],
      } as Repo,
    ])
    renderHeader(makePane())
    expect(screen.queryByTestId('chat-thread-header-route')).not.toBeInTheDocument()
  })

  it('offers no branch review, even for a chat that owns its worktree', () => {
    seedRepoChats([OWNER_CHAT])
    renderHeader(makePane(), 'w1')
    expect(screen.queryByRole('button', { name: /review/i })).not.toBeInTheDocument()
  })

  it('renders no close control', () => {
    renderHeader(makePane())
    expect(screen.queryByRole('button', { name: /close/i })).not.toBeInTheDocument()
  })

  it.each([
    { name: 'a chat that owns its folder', chats: [OWNER_CHAT], wsId: 'w1', offered: true },
    {
      name: 'a thread, which runs on its parent workspace',
      chats: THREAD_CHATS,
      wsId: 'w1',
      offered: true,
    },
    { name: 'a chat with no workspace', chats: [] as Chat[], wsId: null, offered: false },
  ])('Open editor for $name: $offered', ({ chats, wsId, offered }) => {
    if (chats.length > 0) seedRepoChats(chats)
    renderHeader(makePane(), wsId)
    const button = screen.queryByRole('button', { name: 'Open editor' })
    expect(button !== null).toBe(offered)
  })

  it('opens its pane’s editor area on Open editor', async () => {
    renderHeader(makePane())
    await userEvent.click(screen.getByRole('button', { name: 'Open editor' }))
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID].editorOpen).toBe(true)
  })
})
