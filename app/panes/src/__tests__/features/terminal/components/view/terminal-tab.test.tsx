import { createElement } from 'react'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { terminalKill } from '@/lib/terminal/terminal-sessions'
import { useTerminalStore } from '@/features/terminal/stores/terminal-store'
import { BOTTOM_PANE_ID, ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

type XtermProps = {
  workspaceId?: string
  sessionId?: string
  onTerminalExit?: (id: string) => void
  ref?: { current: { send: (data: string) => void } | null }
}

const xterm = vi.hoisted(() => ({ props: {} as XtermProps, send: vi.fn() }))

function FakeXterm(props: XtermProps) {
  xterm.props = props
  if (props.ref) props.ref.current = { send: xterm.send }
  return createElement('div', { 'data-testid': 'xterm' })
}

vi.mock('@/features/terminal/components/view/terminal', () => ({ XtermTerminal: FakeXterm }))
const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))
vi.mock('@/lib/terminal/terminal-sessions', () => ({ terminalKill: vi.fn(async () => {}) }))

import { TerminalTab } from '@/features/terminal/components/view/terminal-tab'
import { required } from '@/__tests__/__fixtures__/required'

function seedTerminalBuffer(paneId: string, bufferId: string) {
  resetWindowPaneStoreForTests()
  const buffer = { id: bufferId, type: 'terminal', name: 'Terminal', sessionId: 'pty-1' }
  windowPaneStore.setState((s) => {
    s.buffers = [{ ...buffer, workspaceId: 'w1' } as (typeof s.buffers)[number]]
    s.panes[paneId] = { ...s.panes[paneId], editorTabIds: [bufferId], activeEditorTabId: bufferId }
    return s
  })
}

const mouseDownOnTerminal = () =>
  fireEvent.mouseDown(required(screen.getByTestId('xterm').parentElement))

function renderTab(paneId: string | undefined, bufferId: string, ambient = 'w1') {
  const store = createWorkspaceStore(ambient)
  return render(
    createElement(
      WorkspaceStoreContext.Provider,
      { value: store },
      createElement(TerminalTab, { sessionId: 'pty-1', bufferId, paneId, workspaceId: 'w1' }),
    ),
  )
}

describe('TerminalTab — the phone key bar', () => {
  afterEach(() => {
    platform.mobile = false
  })

  it('draws no key bar on the desktop', () => {
    seedTerminalBuffer(ROOT_PANE_ID, 'buf-term-1')
    renderTab(ROOT_PANE_ID, 'buf-term-1')
    expect(screen.queryByRole('button', { name: 'Escape' })).not.toBeInTheDocument()
  })

  it('sends its keys to this terminal on the phone', () => {
    platform.mobile = true
    seedTerminalBuffer(ROOT_PANE_ID, 'buf-term-1')
    renderTab(ROOT_PANE_ID, 'buf-term-1')
    fireEvent.click(screen.getByRole('button', { name: 'Escape' }))
    expect(xterm.send).toHaveBeenCalledWith('\x1b')
  })
})

describe('TerminalTab — activating a pane terminal', () => {
  it.each([
    ['when paneId is known', BOTTOM_PANE_ID, 'buf-term-1'],
    ['by resolving the holding pane when paneId is not passed', undefined, 'buf-term-2'],
  ])('activates the tab and its pane %s', (_case, paneId, bufferId) => {
    seedTerminalBuffer(BOTTOM_PANE_ID, bufferId)
    windowPaneStore.getState().paneActions.setActivePane(ROOT_PANE_ID)
    act(() => void renderTab(paneId, bufferId))

    act(mouseDownOnTerminal)

    expect(windowPaneStore.getState().activePaneId).toBe(BOTTOM_PANE_ID)
    expect(windowPaneStore.getState().panes[BOTTOM_PANE_ID]?.activeEditorTabId).toBe(bufferId)
  })
})

describe('TerminalTab — the shell exits', () => {
  it('closes the tab without asking the daemon to kill the PTY that already exited', async () => {
    seedTerminalBuffer(ROOT_PANE_ID, 'buf-term-3')
    useTerminalStore.setState({ sessions: new Map() })
    useTerminalStore.getState().updateSession('pty-1', { connectionId: 'daemon-pty-9' })
    act(() => void renderTab(ROOT_PANE_ID, 'buf-term-3'))

    act(() => xterm.props.onTerminalExit?.('pty-1'))
    await vi.dynamicImportSettled()

    expect(windowPaneStore.getState().buffers.some((b) => b.id === 'buf-term-3')).toBe(false)
    expect(terminalKill).not.toHaveBeenCalled()
  })
})

describe('TerminalTab — resolves its own workspace, not the ambient one', () => {
  it('threads the buffer workspaceId into the terminal even when the ambient context names another', () => {
    seedTerminalBuffer(ROOT_PANE_ID, 'buf-owner')
    act(() => void renderTab(ROOT_PANE_ID, 'buf-owner', 'w-ambient'))
    expect(xterm.props.workspaceId).toBe('w1')
  })
})
