import { describe, it, expect, beforeEach, vi } from 'vitest'
import { killTerminalSession } from '@/features/terminal/lib/session/kill-terminal-session'
import { useTerminalStore } from '@/features/terminal/stores/terminal-store'
import { terminalKill } from '@/lib/terminal/terminal-sessions'

vi.mock('@/lib/terminal/terminal-sessions', () => ({
  terminalKill: vi.fn(async () => {}),
}))

beforeEach(() => {
  vi.clearAllMocks()
  useTerminalStore.setState({ sessions: new Map() })
})

describe('killTerminalSession', () => {
  it('closes the backend connection for the session and drops the store entry', async () => {
    useTerminalStore.getState().updateSession('tab-1', { connectionId: 'pty-42' })

    await killTerminalSession('tab-1')

    expect(terminalKill).toHaveBeenCalledWith('pty-42')
    expect(useTerminalStore.getState().getSession('tab-1')).toBeUndefined()
  })

  it.each([
    ['a session that never connected', 'tab-2', true],
    ['an unknown session id', 'missing', false],
  ])('does not call the backend for %s', async (_case, id, known) => {
    if (known) useTerminalStore.getState().updateSession(id, {})

    await killTerminalSession(id)

    expect(terminalKill).not.toHaveBeenCalled()
    expect(useTerminalStore.getState().getSession(id)).toBeUndefined()
  })
})
