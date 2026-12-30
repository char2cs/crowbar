import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const hosts = vi.hoisted(() => ({
  resolved: null as string | null,
  unavailable: null as string | null,
  view: { name: 'Build box', state: 'up' as string },
}))
vi.mock('@/lib/host/host-resolve', () => ({ useResolvedHost: () => hosts.resolved }))
vi.mock('@/lib/host/availability/host-unavailability', () => ({
  useHostUnavailable: () => hosts.unavailable,
}))
vi.mock('@/features/hosts/components/use-host-status', () => ({
  useHostView: () => hosts.view,
}))

import { TerminalHostNotice } from '@/features/terminal/components/terminal-host-notice'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'

describe('TerminalHostNotice', () => {
  beforeEach(() => {
    hosts.resolved = null
    hosts.unavailable = null
    hosts.view = { name: 'Build box', state: 'up' }
  })

  it.each([
    [null, 'Waiting for this terminal’s host…'],
    ['host-unavailable', 'The host this terminal runs on is not available right now'],
    ['project-missing', 'Its project is no longer in your list'],
  ])('explains an unresolved host (%s)', (reason, title) => {
    hosts.unavailable = reason
    render(<TerminalHostNotice wsId="ws-1" />)
    expect(screen.getByRole('status').textContent).toBe(title)
  })

  it('says nothing for a local terminal', () => {
    hosts.resolved = LOCAL_HOST.id
    const { container } = render(<TerminalHostNotice wsId="ws-1" />)
    expect(container).toBeEmptyDOMElement()
  })

  it.each([
    ['no-live-stream', 'Build box: no live stream — this terminal can’t attach'],
    ['unknown', 'Waiting for Build box…'],
    ['probing', 'Waiting for Build box…'],
  ])('describes a remote host in state %s', (state, title) => {
    hosts.resolved = 'h1'
    hosts.view = { name: 'Build box', state }
    render(<TerminalHostNotice wsId="ws-1" />)
    expect(screen.getByRole('status').textContent).toBe(title)
  })

  it('says nothing for a remote host that is up', () => {
    hosts.resolved = 'h1'
    const { container } = render(<TerminalHostNotice wsId="ws-1" />)
    expect(container).toBeEmptyDOMElement()
  })
})
