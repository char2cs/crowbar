import { createElement } from 'react'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))
vi.mock('@/features/panes/components/content/terminal-pane', () => ({
  TerminalPane: (props: { bufferId: string; isVisible?: boolean }) =>
    createElement('div', {
      'data-testid': `terminal-${props.bufferId}`,
      'data-visible': String(props.isVisible ?? false),
    }),
}))

const { useScreenStore } = await import('@/features/window/stores/viewport/screen-store')
const { IdeScreen } = await import('@/components/layout/browser/ide-screen')
const { openNewTabPage } = await import('@/features/panes/lib/pane-command-actions')

beforeEach(() => {
  resetWindowPaneStoreForTests()
  act(() =>
    windowPaneStore.getState().paneActions.openChat('c1', { projectId: 'p1', workspaceId: 'ws-1' }),
  )
})
afterEach(() => {
  resetWindowPaneStoreForTests()
  resetChatStore()
})

describe('IdeScreen', () => {
  it('greets an empty workspace with what it can open', () => {
    render(<IdeScreen hidden={false} />)
    expect(screen.getByRole('button', { name: /new terminal/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /new file/i })).toBeInTheDocument()
  })

  it('keeps each terminal mounted while another is shown', () => {
    render(<IdeScreen hidden={false} />)
    fireEvent.click(screen.getByRole('button', { name: /new terminal/i }))
    const paneId = windowPaneStore.getState().activePaneId
    act(() => openNewTabPage('ws-1', paneId))
    fireEvent.click(screen.getByRole('button', { name: /new terminal/i }))
    const [first, second] = windowPaneStore.getState().buffers.map((b) => b.id)
    expect(screen.getByTestId(`terminal-${first}`)).toHaveAttribute('data-visible', 'false')
    expect(screen.getByTestId(`terminal-${second}`)).toHaveAttribute('data-visible', 'true')
    act(() => windowPaneStore.getState().paneActions.activateEditorTabInPane(paneId, first))
    expect(screen.getByTestId(`terminal-${first}`)).toHaveAttribute('data-visible', 'true')
  })

  it.each(['tablist', 'heading'] as const)('draws no %s of its own', (role) => {
    render(<IdeScreen hidden={false} />)
    fireEvent.click(screen.getByRole('button', { name: /new terminal/i }))
    expect(screen.queryByRole(role)).not.toBeInTheDocument()
  })

  it('shows the workspace’s files over its tabs, and Back puts them away', () => {
    useScreenStore.setState({ screen: 'ide', filesOpen: false })
    render(<IdeScreen hidden={false} />)
    fireEvent.click(screen.getByRole('button', { name: 'Files' }))
    expect(screen.getByRole('region', { name: 'Files' })).toBeVisible()
    fireEvent.click(screen.getAllByRole('button', { name: 'Back' })[0])
    expect(screen.queryByRole('region', { name: 'Files' })).not.toBeInTheDocument()
    expect(useScreenStore.getState().screen).toBe('ide')
  })

  it('opens a listed chat’s tabs under its own thread', () => {
    act(() => writeChat({ id: 'c1' }))
    render(<IdeScreen hidden={false} />)
    fireEvent.click(screen.getByRole('button', { name: /new terminal/i }))
    expect(windowPaneStore.getState().buffers.map((b) => b.workspaceId)).toEqual(['c1'])
  })

  it('renders nothing while no chat is focused', () => {
    resetWindowPaneStoreForTests()
    render(<IdeScreen hidden={false} />)
    expect(screen.queryByRole('region', { name: 'IDE' })).not.toBeInTheDocument()
  })
})
