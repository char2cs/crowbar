import { createElement } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render, screen } from '@testing-library/react'

vi.mock('@/features/terminal/components/view/terminal-tab', () => ({
  TerminalTab: (props: { sessionId: string; isActive: boolean }) =>
    createElement('div', { 'data-testid': 'terminal-tab', 'data-session': props.sessionId }),
}))

import { TerminalPane } from '@/features/panes/components/content/terminal-pane'

afterEach(cleanup)

const pane = (sessionId: string | undefined) => (
  <TerminalPane sessionId={sessionId} bufferId="b1" paneId="p1" workspaceId="ws-1" isActive />
)

describe('TerminalPane', () => {
  it('renders nothing until the buffer has a terminal session', () => {
    const { container } = render(pane(undefined))
    expect(container).toBeEmptyDOMElement()
  })

  it('mounts the terminal tab for its session', async () => {
    render(pane('sess-1'))
    expect((await screen.findByTestId('terminal-tab')).getAttribute('data-session')).toBe('sess-1')
  })
})
