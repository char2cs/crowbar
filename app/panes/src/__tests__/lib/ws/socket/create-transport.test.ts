import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { shellSockets } from '@/__tests__/__fixtures__/daemon/mock-shell-web-socket'
import { createTransport } from '@/lib/ws/socket/create-transport'

vi.mock('@/lib/ws/socket/shell-web-socket', async () => ({
  ShellWebSocket: (await import('@/__tests__/__fixtures__/daemon/mock-shell-web-socket'))
    .MockShellWebSocket,
}))

class FakeNative {
  static instances: FakeNative[] = []
  constructor(public url: string) {
    FakeNative.instances.push(this)
  }
}

beforeEach(() => {
  vi.stubGlobal('WebSocket', FakeNative)
  FakeNative.instances = []
  shellSockets.length = 0
})

afterEach(() => {
  leaveShell()
  vi.unstubAllGlobals()
})

describe('createTransport', () => {
  it('opens the native WebSocket in a browser', () => {
    createTransport('/v1/ws/x')
    expect(FakeNative.instances).toHaveLength(1)
    expect(FakeNative.instances[0].url).toContain('/v1/ws/x')
  })

  it.each([
    ['this computer’s', '/v1/ws/x', 'local'],
    ['the named host’s', 'crowbar://box/v1/ws/x', 'box'],
  ])('opens %s relay in the shell for %s', (_name, endpoint, hostId) => {
    enterShell()
    createTransport(endpoint)
    expect(shellSockets).toMatchObject([{ path: '/v1/ws/x', hostId }])
    expect(FakeNative.instances).toEqual([])
  })
})
