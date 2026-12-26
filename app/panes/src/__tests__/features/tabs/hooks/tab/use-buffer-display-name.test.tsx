import { act, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { useBufferDisplayName } from '@/features/tabs/hooks/tab/use-buffer-display-name'
import { useTerminalStore } from '@/features/terminal/stores/terminal-store'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import type { TerminalContent } from '@/features/panes/types/content/terminal-content'

const editorBuffer: EditorContent = {
  id: 'buf-editor',
  type: 'editor',
  authority: 'workspace',
  path: '/project/foo.ts',
  name: 'foo.ts',
  isDirty: false,
  isVirtual: false,
  isPinned: false,
  isPreview: false,
  workspaceId: 'w1',
}

function terminalBuffer(id: string, sessionId: string): TerminalContent {
  return {
    id,
    type: 'terminal',
    path: '',
    name: 'Terminal',
    isPinned: false,
    isPreview: false,
    sessionId,
    workspaceId: 'w1',
  }
}

let renderCount = 0

function Probe({ buffers }: { buffers: PaneContent[] }) {
  renderCount++
  const getBufferDisplayName = useBufferDisplayName({ buffers })
  return <div data-testid="probe">{buffers.map((b) => getBufferDisplayName(b)).join('|')}</div>
}

const OWN_TITLE_UPDATE = { title: 'my session', currentDirectory: '/Users/x/My Project' }

describe('useBufferDisplayName session subscription', () => {
  afterEach(() => {
    act(() => {
      useTerminalStore.setState({ sessions: new Map() })
    })
    renderCount = 0
  })

  it.each([
    [
      'only non-terminal buffers are shown and an unrelated terminal session updates',
      [editorBuffer],
      'unrelated-session',
    ],
    [
      'a terminal-buffer consumer’s DIFFERENT session updates',
      [terminalBuffer('buf-a', 'session-a')],
      'session-b',
    ],
  ])('does not re-render when %s', (_name, buffers, updated) => {
    render(<Probe buffers={buffers} />)
    const before = renderCount

    act(() => {
      useTerminalStore.getState().updateSession(updated, { title: 'other tab title' })
    })

    expect(renderCount).toBe(before)
  })

  it('DOES re-render a terminal-buffer consumer when its own session title changes (projection is not over-narrow)', () => {
    const bufA = terminalBuffer('buf-a', 'session-a')
    render(<Probe buffers={[bufA]} />)
    const before = renderCount

    act(() => {
      useTerminalStore.getState().updateSession('session-a', OWN_TITLE_UPDATE)
    })

    expect(renderCount).toBeGreaterThan(before)
    expect(screen.getByTestId('probe').textContent).toBe('my session')
  })

  it('distinguishes two directories that share a prefix up to a control byte (OSC7 paths arrive sanitized)', () => {
    const bufA = terminalBuffer('buf-a', 'session-a')
    render(<Probe buffers={[bufA]} />)

    const benign = '/repo/app'
    const hostile = '/repo/apptwo'

    act(() => {
      useTerminalStore.getState().updateSession('session-a', { currentDirectory: benign })
    })
    expect(screen.getByTestId('probe').textContent).toBe('app')

    act(() => {
      useTerminalStore.getState().updateSession('session-a', { currentDirectory: hostile })
    })
    expect(useTerminalStore.getState().getSession('session-a')?.currentDirectory).toBe(
      '/repo/apptwo',
    )
    expect(screen.getByTestId('probe').textContent).toBe('apptwo')
  })

  it('DOES re-render when the session gains a customName (own-session, different field)', () => {
    const bufA = terminalBuffer('buf-a', 'session-a')
    render(<Probe buffers={[bufA]} />)
    const before = renderCount

    act(() => {
      useTerminalStore.getState().updateSession('session-a', { customName: true, name: 'Renamed' })
    })

    expect(renderCount).toBeGreaterThan(before)
    expect(screen.getByTestId('probe').textContent).toBe('Renamed')
  })
})
