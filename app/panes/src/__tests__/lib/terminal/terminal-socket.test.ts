import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'

import { shellSockets } from '@/__tests__/__fixtures__/daemon/mock-shell-web-socket'

vi.mock('@/lib/ws/socket/shell-web-socket', async () => ({
  ShellWebSocket: (await import('@/__tests__/__fixtures__/daemon/mock-shell-web-socket'))
    .MockShellWebSocket,
}))

import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { openTerminalSocket } from '@/lib/terminal/terminal-socket'

class FakeWebSocket {
  static instances: FakeWebSocket[] = []
  binaryType = 'blob'
  constructor(public url: string) {
    FakeWebSocket.instances.push(this)
  }
}

describe('openTerminalSocket', () => {
  beforeEach(() => {
    FakeWebSocket.instances = []
    shellSockets.length = 0
    vi.stubGlobal('WebSocket', FakeWebSocket as unknown as typeof WebSocket)
    useHostConfigStore.setState({
      hosts: [
        { id: 'h1', name: 'Box', endpoint: 'box:3737', pairedFingerprint: 'ff', clientId: 'c1' },
      ],
    })
  })
  afterEach(() => {
    leaveShell()
    vi.unstubAllGlobals()
    useHostConfigStore.setState({ hosts: [] })
  })

  it('dials the daemon directly in a browser, receiving binary frames as ArrayBuffers', () => {
    openTerminalSocket('/v1/chats/c1/terminals/s1/ws')
    expect(FakeWebSocket.instances[0].url).toContain('/v1/chats/c1/terminals/s1/ws')
    expect(FakeWebSocket.instances[0].binaryType).toBe('arraybuffer')
  })

  it.each([
    ['a local terminal dials the local daemon', '/v1/chats/c1/terminals/s1/ws', 'local'],
    [
      'a remote terminal dials that host with the prefix stripped',
      'crowbar://h1/v1/chats/c1/terminals/s1/ws',
      'h1',
    ],
  ])('in the shell, %s', (_name, qualified, hostId) => {
    enterShell()
    openTerminalSocket(qualified)
    expect(FakeWebSocket.instances).toHaveLength(0)
    expect(shellSockets).toMatchObject([
      { path: '/v1/chats/c1/terminals/s1/ws', hostId, binaryType: 'arraybuffer' },
    ])
  })

  it('a remote terminal cannot be opened from the browser', () => {
    expect(() => openTerminalSocket('crowbar://h1/v1/chats/c1/terminals/s1/ws')).toThrow(
      /desktop app/,
    )
    expect(FakeWebSocket.instances).toHaveLength(0)
  })
})
