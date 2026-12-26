import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { tauriInstances } from '@/__tests__/__fixtures__/daemon/mock-tauri-websocket'

const isTauri = vi.hoisted(() => vi.fn(() => false))
vi.mock('@/lib/native/tauri-runtime', () => ({ isTauri }))
vi.mock('@/lib/ws/socket/tauri-web-socket', async () => ({
  TauriWebSocket: (await import('@/__tests__/__fixtures__/daemon/mock-tauri-websocket'))
    .MockTauriWebSocket,
}))

class MockWebSocket {
  static CONNECTING = 0
  static OPEN = 1
  static CLOSING = 2
  static CLOSED = 3
  static instances: MockWebSocket[] = []
  onmessage: ((e: MessageEvent) => void) | null = null
  onclose: (() => void) | null = null
  onopen: (() => void) | null = null
  onerror: (() => void) | null = null
  readyState: number = MockWebSocket.OPEN
  send = vi.fn()
  close = vi.fn()
  addEventListener = vi.fn()
  constructor(public url: string) {
    MockWebSocket.instances.push(this)
  }
  simulateOpen() {
    this.onopen?.()
  }
  simulateClose() {
    this.readyState = MockWebSocket.CLOSED
    this.onclose?.()
  }
}

vi.stubGlobal('WebSocket', MockWebSocket)

const { createWSManager } = await import('@/lib/ws/create-ws-manager')
const { hostPorts } = await import('@/features/hosts/lib/transport/ws-host-ports')
const {
  useConnectionStore,
  reportChannelOpened,
  reportChannelClosed,
  reportChannelGone,
  reportDaemonRefusal,
} = await import('@/lib/ws/connection/connection-store')
const { useDaemonHaltStore } = await import('@/features/window/stores/notice/daemon-halt-store')
const { destroyHostRuntime, getOrCreateHostRuntime } =
  await import('@/features/hosts/host-runtime-registry')
const { pairRemoteHost, greetRemoteHost, resetHostWorld } =
  await import('@/__tests__/__fixtures__/entities/remote-host')

const status = () => useConnectionStore.getState().status
const reconnects = () => useConnectionStore.getState().reconnects
const degraded = () => useConnectionStore.getState().degraded

beforeEach(() => {
  MockWebSocket.instances = []
  tauriInstances.length = 0
  isTauri.mockReturnValue(false)
  useConnectionStore.setState(useConnectionStore.getInitialState())
  useDaemonHaltStore.getState().clear()
})

describe('connection store', () => {
  it('starts idle and becomes connected when a channel opens', () => {
    const mgr = createWSManager(hostPorts)
    expect(status()).toBe('idle')
    mgr.subscribe('/v1/ws/git', vi.fn())
    expect(status()).toBe('idle')
    MockWebSocket.instances[0].simulateOpen()
    expect(status()).toBe('connected')
  })

  it('goes disconnected when every channel is closed, connected when any is open', () => {
    const mgr = createWSManager(hostPorts)
    mgr.subscribe('/v1/ws/git', vi.fn())
    mgr.subscribe('/v1/ws/files', vi.fn())
    MockWebSocket.instances[0].simulateOpen()
    MockWebSocket.instances[1].simulateOpen()
    expect(status()).toBe('connected')

    MockWebSocket.instances[0].simulateClose()
    expect(status()).toBe('connected')

    MockWebSocket.instances[1].simulateClose()
    expect(status()).toBe('disconnected')
  })

  it('returns to connected after a successful reconnect', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('/v1/ws/git', vi.fn())
      MockWebSocket.instances[0].simulateOpen()
      MockWebSocket.instances[0].simulateClose()
      expect(status()).toBe('disconnected')

      vi.advanceTimersByTime(1000)
      expect(MockWebSocket.instances).toHaveLength(2)
      expect(status()).toBe('disconnected')
      MockWebSocket.instances[1].simulateOpen()
      expect(status()).toBe('connected')
    } finally {
      vi.useRealTimers()
    }
  })

  it('returns to idle when the last subscriber leaves', () => {
    const mgr = createWSManager(hostPorts)
    const unsub = mgr.subscribe('/v1/ws/git', vi.fn())
    MockWebSocket.instances[0].simulateOpen()
    expect(status()).toBe('connected')
    unsub()
    expect(status()).toBe('idle')
  })

  it('a stale socket closing after reconnect does not flag the endpoint as down', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('/v1/ws/git', vi.fn())
      MockWebSocket.instances[0].simulateClose()
      vi.advanceTimersByTime(1000)
      MockWebSocket.instances[1].simulateOpen()
      expect(status()).toBe('connected')
      MockWebSocket.instances[0].simulateClose()
      expect(status()).toBe('connected')
    } finally {
      vi.useRealTimers()
    }
  })

  it.each([
    ['daemon_migrating', 'Crowbar is starting', 'migrating', 'Crowbar is starting', null] as const,
    ['daemon_halted', 'layout 9 is newer', 'disconnected', undefined, 'layout 9 is newer'] as const,
  ])('a %s refusal is a state, not a drop', (code, message, status_, migrating, halt) => {
    reportChannelClosed('/a', 'local')

    expect(reportDaemonRefusal({ code, message })).toBe(true)

    expect(status()).toBe(status_)
    expect(useConnectionStore.getState().migrating?.message).toBe(migrating)
    expect(useDaemonHaltStore.getState().message).toBe(halt)
  })

  it('a refusal that is not about the daemon is left to the caller', () => {
    expect(reportDaemonRefusal({ code: 'not_found', message: 'no such chat' })).toBe(false)
  })

  it('an open socket clears the migrating state', () => {
    reportChannelClosed('/a', 'local')
    reportDaemonRefusal({ code: 'daemon_migrating', message: 'Crowbar is starting' })
    reportChannelOpened('/a', 'local')

    expect(status()).toBe('connected')
    expect(useConnectionStore.getState().migrating).toBeNull()
    reportChannelClosed('/a', 'local')
    expect(status()).toBe('disconnected')
  })

  it('a refusal while a socket is open does not change the status', () => {
    reportChannelOpened('/a', 'local')
    reportDaemonRefusal({ code: 'daemon_migrating', message: 'Crowbar is starting' })

    expect(status()).toBe('connected')
    expect(useConnectionStore.getState().migrating).toBeNull()
  })

  it('counts a reconnect only when the backend comes back after being lost', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('/v1/ws/git', vi.fn())
      MockWebSocket.instances[0].simulateOpen()
      expect(reconnects()).toBe(0)

      MockWebSocket.instances[0].simulateClose()
      vi.advanceTimersByTime(1000)
      MockWebSocket.instances[1].simulateOpen()
      expect(reconnects()).toBe(1)

      MockWebSocket.instances[1].simulateClose()
      vi.advanceTimersByTime(2000)
      MockWebSocket.instances[2].simulateOpen()
      expect(reconnects()).toBe(2)
    } finally {
      vi.useRealTimers()
    }
  })

  it('a channel dropping while another stays open is degraded, not a lost backend', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('/v1/ws/git', vi.fn())
      mgr.subscribe('/v1/ws/files', vi.fn())
      MockWebSocket.instances[0].simulateOpen()
      MockWebSocket.instances[1].simulateOpen()
      expect(degraded()).toBe(false)

      MockWebSocket.instances[0].simulateClose()
      expect(degraded()).toBe(true)
      expect(status()).toBe('connected')

      vi.advanceTimersByTime(1000)
      MockWebSocket.instances[2].simulateOpen()
      expect(degraded()).toBe(false)
      expect(reconnects()).toBe(0)
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('live streams per remote host', () => {
  const remoteStatus = (hostId: string) => useConnectionStore.getState().hostStreams[hostId]

  it('tracks a remote host’s channels apart from the local backend', () => {
    reportChannelOpened('crowbar://h1/v1/projects', 'h1')
    expect(remoteStatus('h1')).toBe('connected')
    expect(status()).toBe('idle')

    reportChannelClosed('crowbar://h1/v1/projects', 'h1')
    expect(remoteStatus('h1')).toBe('disconnected')
    expect(status()).toBe('idle')

    reportChannelGone('crowbar://h1/v1/projects')
    expect(remoteStatus('h1')).toBeUndefined()
  })

  it('keeps one host’s channels from speaking for another’s', () => {
    reportChannelOpened('crowbar://h1/v1/projects', 'h1')
    reportChannelClosed('crowbar://h2/v1/projects', 'h2')
    expect(remoteStatus('h1')).toBe('connected')
    expect(remoteStatus('h2')).toBe('disconnected')
  })
})

describe('remote stream failures', () => {
  beforeEach(() => {
    pairRemoteHost('h1')
    pairRemoteHost('h2')
  })
  afterEach(() => resetHostWorld())

  describe('over the desktop transport', () => {
    const failureOn = (endpoint: string) => useConnectionStore.getState().failures[endpoint]

    beforeEach(() => {
      vi.useFakeTimers()
      isTauri.mockReturnValue(true)
      greetRemoteHost('h1')
      greetRemoteHost('h2')
      tauriInstances.length = 0
      useConnectionStore.setState(useConnectionStore.getInitialState())
    })
    afterEach(() => {
      vi.useRealTimers()
      destroyHostRuntime('h1')
    })

    it('surfaces a changed host identity, not just that the stream closed', () => {
      createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())

      tauriInstances[0].onerror?.('host-identity-changed: the certificate no longer matches')
      tauriInstances[0].onclose?.()

      expect(failureOn('crowbar://h1/v1/projects')).toMatchObject({
        problem: { code: 'host_identity_changed' },
        hostId: 'h1',
      })
    })

    it('surfaces an unreachable host as a different failure', () => {
      createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())

      tauriInstances[0].onerror?.('host-unreachable: cannot reach box:3737: connection refused')
      tauriInstances[0].onclose?.()

      expect(failureOn('crowbar://h1/v1/projects')).toMatchObject({
        problem: { code: 'host_unreachable' },
        hostId: 'h1',
      })
    })

    it('records nothing for a failure that carries no marker', () => {
      createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())

      tauriInstances[0].onerror?.('ws upgrade: HTTP error: 401 Unauthorized')
      tauriInstances[0].onclose?.()

      expect(useConnectionStore.getState().failures).toEqual({})
    })

    it('keeps the failure through reconnect attempts and drops it once the stream opens', () => {
      createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())
      tauriInstances[0].onerror?.('host-unreachable: dial timed out')
      tauriInstances[0].onclose?.()

      vi.advanceTimersByTime(1000)
      expect(tauriInstances).toHaveLength(2)
      expect(failureOn('crowbar://h1/v1/projects')?.problem.code).toBe('host_unreachable')

      tauriInstances[1].onopen?.()
      expect(useConnectionStore.getState().failures).toEqual({})
    })

    it('drops the failure when the last subscriber leaves', () => {
      const unsubscribe = createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())
      tauriInstances[0].onerror?.('host-identity-changed: x')
      tauriInstances[0].onclose?.()

      unsubscribe()

      expect(useConnectionStore.getState().failures).toEqual({})
    })

    it('keeps each host’s failure apart', () => {
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('crowbar://h1/v1/projects', vi.fn())
      mgr.subscribe('crowbar://h2/v1/projects', vi.fn())

      tauriInstances[1].onerror?.('host-identity-changed: x')

      expect(failureOn('crowbar://h1/v1/projects')).toBeUndefined()
      expect(failureOn('crowbar://h2/v1/projects')?.hostId).toBe('h2')
    })

    it('never lets a remote outage look like a local one', () => {
      createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())

      tauriInstances[0].onopen?.()
      tauriInstances[0].onerror?.('host-identity-changed: certificate mismatch')
      tauriInstances[0].onclose?.()

      expect(useConnectionStore.getState().status).toBe('idle')
    })

    it('opens nothing for a host that needs repair, and reopens every channel once it is up', () => {
      const h1 = getOrCreateHostRuntime('h1').getState()
      h1.setStatus('up')
      const mgr = createWSManager(hostPorts)
      const projects = vi.fn()
      const repos = vi.fn()
      mgr.subscribe('crowbar://h1/v1/projects', projects)
      mgr.subscribe('crowbar://h1/v1/spaces/p/tree', repos)
      tauriInstances.forEach((s) => s.onopen?.())

      h1.setStatus('needs-repair')
      tauriInstances[0].onerror?.('host-identity-changed: certificate mismatch')
      tauriInstances[0].onclose?.()
      tauriInstances[1].onclose?.()
      vi.advanceTimersByTime(120_000)
      mgr.subscribe('crowbar://h1/v1/chats/c/ws', vi.fn())
      mgr.subscribe('crowbar://h1/v1/projects', vi.fn())
      expect(tauriInstances).toHaveLength(2)

      h1.setStatus('up')
      expect(tauriInstances.slice(2).map((s) => [s.path, s.options?.hostId])).toEqual([
        ['/v1/projects', 'h1'],
        ['/v1/spaces/p/tree', 'h1'],
        ['/v1/chats/c/ws', 'h1'],
      ])
      tauriInstances[2].onopen?.()
      tauriInstances[3].onopen?.()
      expect(projects).toHaveBeenCalledWith({ reconnected: true })
      expect(repos).toHaveBeenCalledWith({ reconnected: true })
      expect(useConnectionStore.getState().failures).toEqual({})
    })

    it('does not redial a host that is down, until it is up again', () => {
      const h1 = getOrCreateHostRuntime('h1').getState()
      h1.setStatus('up')
      createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())

      h1.setStatus('down')
      tauriInstances[0].onerror?.('host-unreachable: connection refused')
      tauriInstances[0].onclose?.()
      vi.advanceTimersByTime(120_000)
      h1.setStatus('down')
      expect(tauriInstances).toHaveLength(1)

      h1.setStatus('up')
      expect(tauriInstances).toHaveLength(2)
    })

    it('reopens nothing nobody holds any more', () => {
      const h1 = getOrCreateHostRuntime('h1').getState()
      h1.setStatus('needs-repair')
      const unsubscribe = createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())

      unsubscribe()
      h1.setStatus('up')

      expect(tauriInstances).toHaveLength(0)
    })

    it('never dials a host that is not configured, however long its channel is held', () => {
      const h1 = getOrCreateHostRuntime('h1').getState()
      h1.setStatus('up')
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('crowbar://h1/v1/projects', vi.fn())
      tauriInstances[0].onopen?.()

      resetHostWorld()
      tauriInstances[0].onclose?.()
      vi.advanceTimersByTime(60_000)
      h1.setStatus('up')
      destroyHostRuntime('h1')
      mgr.subscribe('crowbar://h1/v1/spaces/p/tree', vi.fn())
      mgr.subscribe('crowbar://h9/v1/projects', vi.fn())

      expect(tauriInstances).toHaveLength(1)
    })

    it('holds back no other host and never the local daemon', () => {
      getOrCreateHostRuntime('h1').getState().setStatus('needs-repair')
      const mgr = createWSManager(hostPorts)

      mgr.subscribe('/v1/projects', vi.fn())
      mgr.subscribe('crowbar://h2/v1/projects', vi.fn())
      mgr.subscribe('crowbar://h1/v1/projects', vi.fn())

      expect(tauriInstances.map((s) => s.options?.hostId)).toEqual([undefined, 'h2'])
    })

    it('keeps redialling an unreachable host, backing off', () => {
      createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())

      for (const [attempt, wait] of [
        [1, 1000],
        [2, 2000],
        [3, 4000],
      ]) {
        tauriInstances[attempt - 1].onerror?.('host-unreachable: connection refused')
        tauriInstances[attempt - 1].onclose?.()
        vi.advanceTimersByTime(wait - 1)
        expect(tauriInstances).toHaveLength(attempt)
        vi.advanceTimersByTime(1)
        expect(tauriInstances).toHaveLength(attempt + 1)
      }
    })

    it('does not let a remote stream stand in for the local backend’s connection', () => {
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('/v1/projects', vi.fn())
      mgr.subscribe('crowbar://h1/v1/projects', vi.fn())

      tauriInstances[1].onopen?.()
      expect(useConnectionStore.getState().status).toBe('idle')

      tauriInstances[0].onopen?.()
      expect(useConnectionStore.getState().status).toBe('connected')

      tauriInstances[0].onclose?.()
      expect(useConnectionStore.getState().status).toBe('disconnected')
    })
  })
})
