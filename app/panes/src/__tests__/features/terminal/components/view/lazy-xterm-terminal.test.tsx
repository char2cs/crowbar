import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

vi.mock('@/features/terminal/components/view/terminal', () => ({
  XtermTerminal: (props: { sessionId: string }) => <div data-testid="xterm">{props.sessionId}</div>,
}))

import { LazyXtermTerminal } from '@/features/terminal/components/view/lazy-xterm-terminal'

describe('LazyXtermTerminal', () => {
  it.each([{ sessionId: 'pty-7' }, { sessionId: 'pty-9' }])(
    'loads the terminal on demand and passes $sessionId through',
    async ({ sessionId }) => {
      render(<LazyXtermTerminal sessionId={sessionId} workspaceId="ws-1" isActive />)
      expect((await screen.findByTestId('xterm')).textContent).toBe(sessionId)
    },
  )
})
