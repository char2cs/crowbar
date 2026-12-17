import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

vi.mock('@/features/terminal/components/terminal', () => ({
  XtermTerminal: (props: { sessionId: string }) => <div data-testid="xterm">{props.sessionId}</div>,
}))

import { LazyXtermTerminal } from '@/features/terminal/components/lazy-xterm-terminal'

describe('LazyXtermTerminal', () => {
  it('loads the terminal on demand and passes its props through', async () => {
    render(<LazyXtermTerminal sessionId="pty-7" workspaceId="ws-1" isActive />)
    expect((await screen.findByTestId('xterm')).textContent).toBe('pty-7')
  })
})
