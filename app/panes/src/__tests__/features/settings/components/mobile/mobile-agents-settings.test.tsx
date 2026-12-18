import { act, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const bridge = vi.hoisted(() => ({
  post: vi.fn(),
  deliver: null as null | ((snapshot: unknown) => void),
}))
vi.mock('@/lib/bridge/shell-page-bridge', () => ({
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
})
