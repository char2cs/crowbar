import { describe, it, expect, vi, beforeEach } from 'vitest'

const state = vi.hoisted(() => ({ tauri: false, shell: false }))
vi.mock('@/lib/native/tauri-runtime', () => ({ isTauri: () => state.tauri }))
vi.mock('@/lib/ws/daemon/in-shell', () => ({ inShell: () => state.shell }))
vi.mock('@/lib/ws/socket/shell-web-socket', () => ({
  ShellWebSocket: class {
    constructor(
      public shell: string,
      public host: string,
    ) {}
  },
}))

class FakeNative {
  static instances: FakeNative[] = []
  constructor(public url: string) {
    FakeNative.instances.push(this)
  }
}
vi.stubGlobal('WebSocket', FakeNative)

const { createTransport } = await import('@/lib/ws/socket/create-transport')
const { TauriWebSocket } = await import('@/lib/ws/socket/tauri-web-socket')

const isLocal = (hostId: string) => hostId === 'local'

beforeEach(() => {
  state.tauri = false
  state.shell = false
  FakeNative.instances = []
})

describe('createTransport', () => {
  it('opens the native WebSocket in a browser', () => {
    createTransport('/v1/ws/x', isLocal)
    expect(FakeNative.instances).toHaveLength(1)
    expect(FakeNative.instances[0].url).toContain('/v1/ws/x')
  })

  it('opens the shell relay for a local endpoint in the shell', () => {
    state.shell = true
    expect(createTransport('/v1/ws/x', isLocal)).toMatchObject({
      shell: '/v1/ws/x',
      host: 'local',
    })
  })

  it("opens the named host's relay for a remote endpoint in the shell", () => {
    state.shell = true
    expect(createTransport('crowbar://box/v1/ws/x', isLocal)).toMatchObject({
      shell: '/v1/ws/x',
      host: 'box',
    })
  })

  it.each([['/v1/ws/x'], ['crowbar://box/v1/ws/x']])(
    'opens the unix-socket shim under Tauri for %s',
    (endpoint) => {
      state.tauri = true
      expect(createTransport(endpoint, isLocal)).toBeInstanceOf(TauriWebSocket)
    },
  )
})
