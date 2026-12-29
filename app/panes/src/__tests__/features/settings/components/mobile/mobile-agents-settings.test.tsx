import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const bridge = vi.hoisted(() => ({
  post: vi.fn(),
  deliver: null as null | ((snapshot: unknown) => void),
}))
vi.mock('@/lib/shell/shell-page-bridge', () => ({
  postToShell: bridge.post,
  receiveShellSnapshots: (_channel: string, callback: (snapshot: unknown) => void) => {
    bridge.deliver = callback
    return () => {}
  },
}))

import { MobileAgentsSettings } from '@/features/settings/components/mobile/mobile-agents-settings'

const snapshot = {
  status: 'ready',
  permissionLevel: 'guarded',
  blockedDescriptors: [],
  refusal: null,
  providers: [
    {
      id: 'claude',
      displayName: 'Claude',
      icon: '',
      connected: true,
      enabled: true,
      mcpEnabled: true,
    },
  ],
}

const broken = {
  id: 'broken',
  custom: true,
  findings: [{ rule: 'r', severity: 'error', path: '', line: 0, message: 'bad' }],
}
const removable = {
  ...snapshot,
  providers: [{ ...snapshot.providers[0], custom: true }],
  blockedDescriptors: [broken],
}

beforeEach(() => {
  bridge.post.mockReset()
  bridge.deliver = null
})

describe('MobileAgentsSettings', () => {
  it('shows a loading notice until the shell sends a snapshot', () => {
    render(<MobileAgentsSettings />)

    expect(screen.getByTestId('providers-loading')).toBeInTheDocument()
  })

  it('lists the agents the shell reports', () => {
    render(<MobileAgentsSettings />)

    act(() => bridge.deliver?.(snapshot))

    expect(screen.getByTestId('provider-toggle-claude')).toBeInTheDocument()
  })

  it.each([
    ['a listed custom agent', 'Remove Claude', 'claude'],
    ['a blocked custom agent', 'Remove broken', 'broken'],
  ])('asks the shell to remove %s', (_name, button, id) => {
    render(<MobileAgentsSettings />)
    act(() => bridge.deliver?.(removable))

    fireEvent.click(screen.getByRole('button', { name: button }))

    expect(bridge.post).toHaveBeenCalledWith('agents', { type: 'removeProvider', id })
  })

  it('shows why the shell could not remove one', () => {
    render(<MobileAgentsSettings />)

    act(() => bridge.deliver?.({ ...snapshot, refusal: 'This agent has running chats.' }))

    expect(screen.getByRole('alert')).toHaveTextContent('This agent has running chats.')
  })
})
