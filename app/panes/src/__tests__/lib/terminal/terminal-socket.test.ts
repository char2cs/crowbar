import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const tauri = vi.hoisted(() => ({
  instances: [] as Array<{ path: string; options?: { idleTimeoutMs?: number; hostId?: string } }>,
}))

vi.mock('@/lib/ws/socket/tauri-web-socket', () => ({
  TauriWebSocket: class {
    constructor(path: string, options?: { idleTimeoutMs?: number; hostId?: string }) {
      tauri.instances.push({ path, options })
    }
  },
}))

import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { openTerminalSocket } from '@/lib/terminal/terminal-socket'

const HALF_OPEN_FLOOR_MS = 45_000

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
    tauri.instances = []
    vi.stubGlobal('WebSocket', FakeWebSocket as unknown as typeof WebSocket)
    useHostConfigStore.setState({
      hosts: [
        { id: 'h1', name: 'Box', endpoint: 'box:3737', pairedFingerprint: 'ff', clientId: 'c1' },
      ],
    })
  })
  afterEach(() => {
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
  ])('on desktop, %s with the half-open idle timeout armed', (_name, qualified, hostId) => {
    vi.stubGlobal('__TAURI_INTERNALS__', {})
    openTerminalSocket(qualified)
    expect(FakeWebSocket.instances).toHaveLength(0)
    expect(tauri.instances[0].path).toBe('/v1/chats/c1/terminals/s1/ws')
    expect(tauri.instances[0].options).toMatchObject({ hostId })
    expect(tauri.instances[0].options?.idleTimeoutMs).toBeGreaterThan(HALF_OPEN_FLOOR_MS)
  })

  it('a remote terminal cannot be opened from the browser', () => {
    expect(() => openTerminalSocket('crowbar://h1/v1/chats/c1/terminals/s1/ws')).toThrow(
      /desktop app/,
    )
    expect(FakeWebSocket.instances).toHaveLength(0)
  })
})
