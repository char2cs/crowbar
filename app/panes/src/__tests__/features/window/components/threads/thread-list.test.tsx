import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ThreadList } from '@/features/window/components/threads/thread-list'
import { useScreenStore } from '@/features/window/stores/viewport/screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import {
  projectDTO,
  resetEntities,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'

const navigate = vi.hoisted(() => vi.fn())
vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  useNavigate: () => navigate,
}))

const projects = [projectDTO({ id: 'p1' }), projectDTO({ id: 'p2', name: 'Beta' })]
const activeChatId = () => {
  const { panes, activePaneId } = windowPaneStore.getState()
  return panes[activePaneId]?.chatId ?? null
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetEntities()
  navigate.mockClear()
  useScreenStore.setState({ chatListOpen: true })
  useUIState.setState({ isSettingsOpen: false })
  seedProjects(projects)
  seedHomeTree('p1', {
    folders: [],
    chats: [{ id: 'c-a', repoId: '', title: 'Alpha', order: 1, workspaceId: 'home-1' }],
  })
})

describe('ThreadList', () => {
  it('opens the thread that was chosen', async () => {
    render(<ThreadList spaceId="p1" projects={projects} onSelectProject={vi.fn()} />)
    fireEvent.click(screen.getByText('Alpha'))
    await vi.waitFor(() => expect(activeChatId()).toBe('c-a'))
  })

  it('starts an empty thread in the Space', async () => {
    render(<ThreadList spaceId="p1" projects={projects} onSelectProject={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'New thread' }))
    await vi.waitFor(() => expect(isDraftChatId(activeChatId())).toBe(true))
  })

  it.each([
    ['the thread that was chosen', () => screen.getByText('Alpha')],
    ['an empty thread', () => screen.getByRole('button', { name: 'New thread' })],
    ['Settings', () => screen.getByRole('button', { name: 'Settings' })],
  ])('puts itself away for %s', async (_name, target) => {
    render(<ThreadList spaceId="p1" projects={projects} onSelectProject={vi.fn()} />)
    fireEvent.click(target())
    await vi.waitFor(() => expect(useScreenStore.getState().chatListOpen).toBe(false))
  })

  it('opens Settings', () => {
    render(<ThreadList spaceId="p1" projects={projects} onSelectProject={vi.fn()} />)
    fireEvent.click(screen.getByRole('button', { name: 'Settings' }))
    expect(useUIState.getState().isSettingsOpen).toBe(true)
  })

  it('switches to another Space', () => {
    const onSelectProject = vi.fn()
    render(<ThreadList spaceId="p1" projects={projects} onSelectProject={onSelectProject} />)
    fireEvent.click(screen.getByRole('button', { name: 'Beta' }))
    expect(onSelectProject).toHaveBeenCalledWith('p2')
  })
})
