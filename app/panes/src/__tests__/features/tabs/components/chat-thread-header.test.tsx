import { act, fireEvent, render, screen } from '@testing-library/react'
import { createElement } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AgentChat } from '@/features/agent/api/agent-chat-reads'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat-label'
import { ChatThreadHeader } from '@/features/tabs/components/chat-thread-header'
import { WorkspaceStoreContext } from '@/features/workspace/stores/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import type { Project } from '@/lib/types'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/agent-chat'
import {
  resetEntities,
  seedHomeTree,
  seedProjects,
  type Chat,
} from '@/__tests__/__fixtures__/sidebar-entities'

vi.mock('@/components/sidebar/lib/row-actions', () => ({
  performRenameChat: vi.fn().mockResolvedValue(undefined),
}))

function makeChat(overrides: Partial<AgentChat> = {}): AgentChat {
  return {
    id: 'chat-1',
    workspaceId: 'w1',
    title: 'Seeding test',
    liveRunnerId: '',
    terminalSessionId: '',
    activeProviderId: '',
    createdAt: new Date().toISOString(),
    parentId: '',
    ...overrides,
  } as AgentChat
}

function makeSidebarChat(overrides: Partial<Chat> = {}): Chat {
  return { id: 'chat-1', title: 'Seeding test', order: 0, ...overrides }
}

function renderHeader({
  working = false,
  title = 'Seeding test',
  wsId = 'w1' as string | null,
}: {
  working?: boolean
  title?: string
  wsId?: string | null
} = {}) {
  const store = createWorkspaceStore('w1')
  resetChatStore()
  writeChat({ ...makeChat({ title }), working })

  return render(
    createElement(
      WorkspaceStoreContext.Provider,
      { value: store },
      createElement(ChatThreadHeader, { chatId: 'chat-1', wsId }),
    ),
  )
}

function renderHeaderWithoutChatRecord() {
  const store = createWorkspaceStore('w1')
  resetChatStore()

  return render(
    createElement(
      WorkspaceStoreContext.Provider,
      { value: store },
      createElement(ChatThreadHeader, { chatId: 'chat-1', wsId: 'w1' }),
    ),
  )
}

afterEach(() => {
  vi.clearAllMocks()
})

describe('ChatThreadHeader', () => {
  it('renders the chat title', () => {
    renderHeader()
    expect(screen.getByText('Seeding test')).toBeInTheDocument()
  })

  it('falls back to UNTITLED_CHAT_LABEL for an empty title', () => {
    renderHeader({ title: '' })
    expect(screen.getByText(UNTITLED_CHAT_LABEL)).toBeInTheDocument()
  })

  it('shows no title, not UNTITLED_CHAT_LABEL, for a chat the store has no record of', () => {
    renderHeaderWithoutChatRecord()
    const title = screen.getByTestId('chat-thread-header-title')
    expect(title).toHaveAttribute('data-title-pending', 'true')
    expect(title).toBeEmptyDOMElement()
    expect(screen.getByTestId('chat-thread-header')).not.toHaveTextContent('—')
    expect(screen.queryByText(UNTITLED_CHAT_LABEL)).not.toBeInTheDocument()
  })

  it('draws no branch mark and no dash for a draft with no workspace yet', () => {
    const store = createWorkspaceStore('w1')
    render(
      createElement(
        WorkspaceStoreContext.Provider,
        { value: store },
        createElement(ChatThreadHeader, { chatId: 'draft', wsId: null }),
      ),
    )
    expect(screen.queryByTestId('chat-thread-header-glyph')).not.toBeInTheDocument()
    expect(screen.getByTestId('chat-thread-header')).not.toHaveTextContent('—')
  })

  it('offers no rename for a chat the store has no record of — there is no title to edit', () => {
    renderHeaderWithoutChatRecord()
    fireEvent.doubleClick(screen.getByTestId('chat-thread-header'))
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  })

  it('leaves the branch of its workspace to the extension that pushes it', () => {
    renderHeader()
    expect(screen.getByText('Seeding test')).toBeInTheDocument()
    expect(screen.queryByText(/feature\/pricing-rounding/)).not.toBeInTheDocument()
    expect(screen.queryByTestId('chat-thread-header-route')).not.toBeInTheDocument()
    expect(screen.queryByTestId('chat-thread-header-repo-icon')).not.toBeInTheDocument()
  })

  it('shows a working spinner in place of the chat glyph while the chat is working', () => {
    renderHeader({ working: true })
    expect(screen.getByTestId('chat-thread-header-glyph').querySelector('svg')).toBeTruthy()
    expect(screen.queryByTestId('chat-thread-header-chat-icon')).not.toBeInTheDocument()
  })

  it('shows the chat glyph when the chat is not working', () => {
    renderHeader({ working: false })
    expect(screen.getByTestId('chat-thread-header-chat-icon')).toBeInTheDocument()
  })

  it('carries none of the sidebar row hover/selection chrome', () => {
    renderHeader()
    const header = screen.getByTestId('chat-thread-header')
    expect(header.className).not.toMatch(/hover:bg-sidebar-element-hover/)
  })

  it('has no fixed height/padding of its own — the caller controls sizing via className', () => {
    renderHeader()
    const header = screen.getByTestId('chat-thread-header')
    expect(header.className).not.toMatch(/\bh-8\b/)
    expect(header.className).not.toMatch(/\bpx-2\.5\b/)
  })

  it('merges a caller-supplied className onto its own root element', () => {
    const store = createWorkspaceStore('w1')
    resetChatStore()
    writeChat(makeChat())
    render(
      createElement(
        WorkspaceStoreContext.Provider,
        { value: store },
        createElement(ChatThreadHeader, {
          chatId: 'chat-1',
          wsId: null,
          className: 'h-full min-w-0 flex-1',
        }),
      ),
    )
    const header = screen.getByTestId('chat-thread-header')
    expect(header).toHaveClass('h-full', 'min-w-0', 'flex-1')
  })

  it('double-click enters rename mode with the current title pre-filled', () => {
    renderHeader()
    fireEvent.doubleClick(screen.getByTestId('chat-thread-header'))
    expect(screen.getByDisplayValue('Seeding test')).toBeInTheDocument()
  })

  describe('a chat created directly under a project', () => {
    function seedHomeChat(
      projects: unknown[] = [{ id: 'proj-1', name: 'Crowbar Seed', path: '/p' }],
    ) {
      seedHomeTree('proj-1', { chats: [makeSidebarChat()] })
      seedProjects(projects as Project[])
    }
    afterEach(resetEntities)

    it('shows the project icon on the left and the project name as the path', () => {
      renderHeader({ wsId: null })
      act(() => seedHomeChat())
      const header = screen.getByTestId('chat-thread-header')
      const icon = screen.getByTestId('chat-thread-header-project-icon')
      expect(icon.parentElement).toBe(header)
      const route = screen.getByTestId('chat-thread-header-route')
      expect(route).toHaveTextContent(/^Crowbar Seed$/)
      expect(route.previousElementSibling).toBe(screen.getByTestId('chat-thread-header-glyph'))
    })

    it('keeps the project route in place while the title is edited', () => {
      renderHeader({ wsId: null })
      act(() => seedHomeChat())
      fireEvent.doubleClick(screen.getByTestId('chat-thread-header'))
      const input = screen.getByDisplayValue('Seeding test')
      expect(input.parentElement).toContainElement(screen.getByTestId('chat-thread-header-route'))
      expect(screen.getByTestId('chat-thread-header-project-icon')).toBeInTheDocument()
    })

    it('keeps the plain fallback until the project resolves', () => {
      renderHeader({ wsId: null })
      act(() => seedHomeChat([]))
      expect(screen.queryByTestId('chat-thread-header-project-icon')).not.toBeInTheDocument()
      expect(screen.queryByTestId('chat-thread-header-route')).not.toBeInTheDocument()
    })
  })

  it('confirming a changed name renames the chat', async () => {
    const { performRenameChat } = await import('@/components/sidebar/lib/row-actions')
    renderHeader()
    fireEvent.doubleClick(screen.getByTestId('chat-thread-header'))
    const input = screen.getByDisplayValue('Seeding test')
    fireEvent.change(input, { target: { value: 'Renamed chat' } })
    fireEvent.keyDown(input, { key: 'Enter' })
    expect(performRenameChat).toHaveBeenCalledWith('chat-1', 'Renamed chat')
    expect(screen.queryByDisplayValue('Renamed chat')).not.toBeInTheDocument()
  })

  it('cancelling a rename leaves the title untouched', async () => {
    const { performRenameChat } = await import('@/components/sidebar/lib/row-actions')
    renderHeader()
    fireEvent.doubleClick(screen.getByTestId('chat-thread-header'))
    fireEvent.keyDown(screen.getByDisplayValue('Seeding test'), { key: 'Escape' })
    expect(performRenameChat).not.toHaveBeenCalled()
    expect(screen.getByText('Seeding test')).toBeInTheDocument()
  })
})
