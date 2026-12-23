import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { tauriInstances } from '@/__tests__/__fixtures__/daemon/mock-tauri-websocket'
import { probeDaemon } from '@/lib/ws/daemon/daemon-probe'

const isTauri = vi.hoisted(() => vi.fn(() => false))
vi.mock('@/lib/native/tauri-runtime', () => ({ isTauri }))
vi.mock('@/lib/ws/socket/tauri-web-socket', async () => ({
  TauriWebSocket: (await import('@/__tests__/__fixtures__/daemon/mock-tauri-websocket'))
    .MockTauriWebSocket,
}))

vi.mock('@/lib/ws/daemon/daemon-probe', () => ({
  noteSocketOpened: vi.fn(),
  probeDaemon: vi.fn(() => Promise.resolve()),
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
  onerror: ((event: unknown) => void) | null = null
  readyState: number = MockWebSocket.OPEN
  send = vi.fn()
  close = vi.fn()
  addEventListener = vi.fn()
  constructor(
    public url: string,
    public protocols?: string[],
  ) {
    MockWebSocket.instances.push(this)
  }
  simulateMessage(data: string) {
    this.onmessage?.({ data } as MessageEvent)
  }
  simulateOpen() {
    this.readyState = MockWebSocket.OPEN
    this.onopen?.()
  }
  simulateClose() {
    this.readyState = MockWebSocket.CLOSED
    this.onclose?.()
  }
}

beforeEach(() => {
  MockWebSocket.instances = []
  tauriInstances.length = 0
  isTauri.mockReturnValue(false)
  vi.mocked(probeDaemon).mockClear()
})

vi.stubGlobal('WebSocket', MockWebSocket)

const { createWSManager } = await import('@/lib/ws/create-ws-manager')
const { hostPorts } = await import('@/features/hosts/lib/transport/ws-host-ports')
const { useConnectionStore } = await import('@/lib/ws/connection/connection-store')
const { pairRemoteHost, greetRemoteHost, resetHostWorld } =
  await import('@/__tests__/__fixtures__/entities/remote-host')
const { destroyHostRuntime, getOrCreateHostRuntime } =
  await import('@/features/hosts/host-runtime-registry')

describe('WSManager with no local daemon', () => {
  beforeEach(() => {
    useConnectionStore.setState(useConnectionStore.getInitialState())
  })

  it('never dials a local endpoint and reports no local outage', () => {
    const mgr = createWSManager({ ...hostPorts, hasLocalDaemon: () => false })
    const unsubscribe = mgr.subscribe('/v1/ws/git', vi.fn())

    expect(MockWebSocket.instances).toHaveLength(0)
    expect(useConnectionStore.getState().status).toBe('idle')
    unsubscribe()
    expect(useConnectionStore.getState().status).toBe('idle')
  })
})

describe('WSManager', () => {
  it('opens one socket for two subscribers to the same endpoint', () => {
    const mgr = createWSManager(hostPorts)
    const cb1 = vi.fn()
    const cb2 = vi.fn()
    mgr.subscribe('/v1/ws/git', cb1)
    mgr.subscribe('/v1/ws/git', cb2)
    expect(MockWebSocket.instances).toHaveLength(1)
  })

  it('calls all subscribers when a message arrives', () => {
    const mgr = createWSManager(hostPorts)
    const cb1 = vi.fn()
    const cb2 = vi.fn()
    mgr.subscribe('/v1/ws/git', cb1)
    mgr.subscribe('/v1/ws/git', cb2)
    MockWebSocket.instances[0].simulateMessage('{"changed":true}')
    expect(cb1).toHaveBeenCalledWith({ changed: true })
    expect(cb2).toHaveBeenCalledWith({ changed: true })
  })

  it('closes socket when last subscriber unsubscribes', () => {
    const mgr = createWSManager(hostPorts)
    const unsub1 = mgr.subscribe('/v1/ws/git', vi.fn())
    const unsub2 = mgr.subscribe('/v1/ws/git', vi.fn())
    unsub1()
    expect(MockWebSocket.instances[0].close).not.toHaveBeenCalled()
    unsub2()
    expect(MockWebSocket.instances[0].close).toHaveBeenCalled()
  })

  it('reopens the socket and keeps subscribers after a close', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      const cb = vi.fn()
      mgr.subscribe('/v1/ws/git', cb)
      MockWebSocket.instances[0].simulateClose()
      expect(MockWebSocket.instances).toHaveLength(1)
      vi.advanceTimersByTime(1000)
      expect(MockWebSocket.instances).toHaveLength(2)
      MockWebSocket.instances[1].simulateOpen()
      expect(cb).toHaveBeenCalledWith({ reconnected: true })
      MockWebSocket.instances[1].simulateMessage('{"after":"reconnect"}')
      expect(cb).toHaveBeenCalledWith({ after: 'reconnect' })
    } finally {
      vi.useRealTimers()
    }
  })

  it('emits the reconnect sentinel once the stream is back, not per failed attempt', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      const cb = vi.fn()
      mgr.subscribe('/v1/ws/git', cb)
      MockWebSocket.instances[0].simulateClose()
      vi.advanceTimersByTime(1000)
      MockWebSocket.instances[1].simulateClose()
      vi.advanceTimersByTime(2000)
      MockWebSocket.instances[2].simulateClose()
      vi.advanceTimersByTime(4000)
      expect(MockWebSocket.instances).toHaveLength(4)
      expect(cb).not.toHaveBeenCalled()

      MockWebSocket.instances[3].simulateOpen()
      expect(cb).toHaveBeenCalledTimes(1)
      expect(cb).toHaveBeenCalledWith({ reconnected: true })
    } finally {
      vi.useRealTimers()
    }
  })

  it('does not reopen when the last subscriber left during the reconnect delay', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      const unsub = mgr.subscribe('/v1/ws/git', vi.fn())
      MockWebSocket.instances[0].simulateClose()
      unsub()
      vi.advanceTimersByTime(60_000)
      expect(MockWebSocket.instances).toHaveLength(1)
    } finally {
      vi.useRealTimers()
    }
  })

  it('unsubscribing after a reconnect closes the live socket, not the stale one', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      const unsub = mgr.subscribe('/v1/ws/git', vi.fn())
      MockWebSocket.instances[0].simulateClose()
      vi.advanceTimersByTime(1000)
      expect(MockWebSocket.instances).toHaveLength(2)
      unsub()
      expect(MockWebSocket.instances[1].close).toHaveBeenCalled()
    } finally {
      vi.useRealTimers()
    }
  })

  it('backs off across consecutive failed reconnects', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('/v1/ws/git', vi.fn())
      MockWebSocket.instances[0].simulateClose()
      vi.advanceTimersByTime(1000)
      expect(MockWebSocket.instances).toHaveLength(2)
      MockWebSocket.instances[1].simulateClose()
      vi.advanceTimersByTime(1999)
      expect(MockWebSocket.instances).toHaveLength(2)
      vi.advanceTimersByTime(1)
      expect(MockWebSocket.instances).toHaveLength(3)
      MockWebSocket.instances[2].simulateOpen()
      MockWebSocket.instances[2].simulateClose()
      vi.advanceTimersByTime(1000)
      expect(MockWebSocket.instances).toHaveLength(4)
    } finally {
      vi.useRealTimers()
    }
  })

  describe('opened', () => {
    function connecting(mgr: ReturnType<typeof createWSManager>, endpoint = '/v1/chats/c1/ws') {
      const unsubscribe = mgr.subscribe(endpoint, vi.fn())
      const socket = MockWebSocket.instances.at(-1)!
      socket.readyState = MockWebSocket.CONNECTING
      return { socket, unsubscribe }
    }

    const settled = (p: Promise<void>) =>
      p.then(
        () => 'opened',
        () => 'refused',
      )

    it('resolves when the endpoint socket opens, and at once when it already is', async () => {
      const mgr = createWSManager(hostPorts)
      const { socket } = connecting(mgr)
      const waiting = settled(mgr.opened('/v1/chats/c1/ws'))

      socket.simulateOpen()

      expect(await waiting).toBe('opened')
      expect(await settled(mgr.opened('/v1/chats/c1/ws'))).toBe('opened')
    })

    it('rejects when the socket closes before it opens', async () => {
      vi.useFakeTimers()
      try {
        const mgr = createWSManager(hostPorts)
        const { socket } = connecting(mgr)
        const waiting = settled(mgr.opened('/v1/chats/c1/ws'))

        socket.simulateClose()

        expect(await waiting).toBe('refused')
      } finally {
        vi.useRealTimers()
      }
    })

    it('rejects with why the transport failed, as its cause', async () => {
      vi.useFakeTimers()
      try {
        const mgr = createWSManager(hostPorts)
        const { socket } = connecting(mgr)
        const waiting = mgr.opened('/v1/chats/c1/ws').catch((error: unknown) => error)

        socket.onerror?.('ws upgrade: HTTP error: 507 Insufficient Storage')
        socket.simulateClose()

        expect(((await waiting) as Error).cause).toBe(
          'ws upgrade: HTTP error: 507 Insufficient Storage',
        )
      } finally {
        vi.useRealTimers()
      }
    })

    it('rejects when nothing subscribes to the endpoint, or the last subscriber leaves first', async () => {
      const mgr = createWSManager(hostPorts)
      expect(await settled(mgr.opened('/v1/chats/c1/ws'))).toBe('refused')

      const { unsubscribe } = connecting(mgr)
      const waiting = settled(mgr.opened('/v1/chats/c1/ws'))
      unsubscribe()

      expect(await waiting).toBe('refused')
    })

    it('waits on a dropped socket for the reconnect it is waiting to make, and that one alone', async () => {
      vi.useFakeTimers()
      try {
        const mgr = createWSManager(hostPorts)
        const { socket } = connecting(mgr)
        socket.simulateOpen()
        socket.simulateClose()

        const back = settled(mgr.opened('/v1/chats/c1/ws'))
        vi.advanceTimersByTime(1000)
        MockWebSocket.instances[1].simulateOpen()
        expect(await back).toBe('opened')

        MockWebSocket.instances[1].simulateClose()
        const refused = settled(mgr.opened('/v1/chats/c1/ws'))
        vi.advanceTimersByTime(1000)
        MockWebSocket.instances[2].simulateClose()
        expect(await refused).toBe('refused')
      } finally {
        vi.useRealTimers()
      }
    })

    it('tells a drop listener when an open socket drops, never when its last subscriber leaves', () => {
      vi.useFakeTimers()
      try {
        const mgr = createWSManager(hostPorts)
        const dropped = vi.fn()
        mgr.onDrop('/v1/chats/c1/ws', dropped)
        const { socket, unsubscribe } = connecting(mgr)
        socket.simulateClose()
        expect(dropped).not.toHaveBeenCalled()

        vi.advanceTimersByTime(1000)
        MockWebSocket.instances[1].simulateOpen()
        MockWebSocket.instances[1].simulateClose()
        expect(dropped).toHaveBeenCalledTimes(1)

        vi.advanceTimersByTime(2000)
        MockWebSocket.instances[2].simulateOpen()
        MockWebSocket.instances[2].close.mockImplementation(() =>
          MockWebSocket.instances[2].simulateClose(),
        )
        unsubscribe()
        expect(dropped).toHaveBeenCalledTimes(1)
      } finally {
        vi.useRealTimers()
      }
    })
  })

  describe('send', () => {
    it('holds what is sent while the socket connects and sends it once, in order, on open', () => {
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('/v1/stream', vi.fn())
      const socket = MockWebSocket.instances[0]
      socket.readyState = MockWebSocket.CONNECTING

      mgr.send('/v1/stream', { op: 'sub', scope: 'spaces' })
      mgr.send('/v1/stream', { op: 'sub', scope: 'space:w1' })
      expect(socket.send).not.toHaveBeenCalled()

      socket.simulateOpen()
      mgr.send('/v1/stream', { op: 'unsub', scope: 'space:w1' })

      expect(socket.send.mock.calls).toEqual([
        ['{"op":"sub","scope":"spaces"}'],
        ['{"op":"sub","scope":"space:w1"}'],
        ['{"op":"unsub","scope":"space:w1"}'],
      ])
    })

    it('never replays on the reconnect what a socket that closed before opening held', () => {
      vi.useFakeTimers()
      try {
        const mgr = createWSManager(hostPorts)
        mgr.subscribe('/v1/stream', vi.fn())
        const socket = MockWebSocket.instances[0]
        socket.readyState = MockWebSocket.CONNECTING
        mgr.send('/v1/stream', { op: 'sub', scope: 'spaces' })

        socket.simulateClose()
        vi.advanceTimersByTime(1000)
        MockWebSocket.instances[1].simulateOpen()

        expect(socket.send).not.toHaveBeenCalled()
        expect(MockWebSocket.instances[1].send).not.toHaveBeenCalled()
      } finally {
        vi.useRealTimers()
      }
    })
  })

  it('opened rejects when the transport cannot carry a socket', async () => {
    vi.resetModules()
    vi.doUnmock('@/core/stream/ws-manager')
    vi.doMock('@/lib/ws/socket/url', async (importOriginal) => ({
      ...(await importOriginal<typeof import('@/lib/ws/socket/url')>()),
      isWebSocketCapable: () => false,
    }))
    try {
      const fresh = await import('@/lib/ws/create-ws-manager')
      const { hostPorts: freshPorts } = await import('@/features/hosts/lib/transport/ws-host-ports')
      const mgr = fresh.createWSManager(freshPorts)
      mgr.subscribe('/v1/chats/c1/ws', vi.fn())

      await expect(mgr.opened('/v1/chats/c1/ws')).rejects.toThrow()
      expect(MockWebSocket.instances).toHaveLength(0)
    } finally {
      vi.doUnmock('@/lib/ws/socket/url')
      vi.resetModules()
    }
  })

  it.each([['/v1/ws/git'], ['/v1/ws/files']])(
    'a socket on %s that closes before it opened probes the daemon once',
    (endpoint) => {
      const mgr = createWSManager(hostPorts)
      const unsubscribe = mgr.subscribe(endpoint, vi.fn())

      MockWebSocket.instances[0].simulateClose()

      expect(probeDaemon).toHaveBeenCalledTimes(1)
      unsubscribe()
    },
  )

  it('a socket that closed after opening does not probe until a reconnect fails', () => {
    vi.useFakeTimers()
    try {
      const mgr = createWSManager(hostPorts)
      const unsubscribe = mgr.subscribe('/v1/ws/git', vi.fn())
      MockWebSocket.instances[0].simulateOpen()
      MockWebSocket.instances[0].simulateClose()
      expect(probeDaemon).not.toHaveBeenCalled()

      vi.advanceTimersByTime(1000)
      MockWebSocket.instances[1].simulateClose()

      expect(probeDaemon).toHaveBeenCalledTimes(1)
      unsubscribe()
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('WSManager over a transport', () => {
  beforeEach(() => {
    for (const hostId of ['h1', 'h2']) {
      pairRemoteHost(hostId)
      greetRemoteHost(hostId)
    }
  })
  afterEach(() => resetHostWorld())

  describe('WSManager transport selection', () => {
    it('uses the native WebSocket in the browser', () => {
      isTauri.mockReturnValue(false)
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('/v1/spaces/p/threads', vi.fn())
      expect(MockWebSocket.instances).toHaveLength(1)
      expect(tauriInstances).toHaveLength(0)
    })

    it('uses the TauriWebSocket shim on desktop', () => {
      isTauri.mockReturnValue(true)
      const mgr = createWSManager(hostPorts)
      mgr.subscribe('/v1/spaces/p/threads', vi.fn())
      expect(tauriInstances).toHaveLength(1)
      expect(MockWebSocket.instances).toHaveLength(0)
      expect(tauriInstances[0].path).toBe('/v1/spaces/p/threads')
    })

    it('delivers frames through the Tauri shim onmessage to subscribers', () => {
      isTauri.mockReturnValue(true)
      const mgr = createWSManager(hostPorts)
      const cb = vi.fn()
      mgr.subscribe('/v1/spaces/p/threads', cb)
      tauriInstances[0].onmessage?.({ data: '{"id":"ws-1"}' })
      expect(cb).toHaveBeenCalledWith({ id: 'ws-1' })
    })
  })

  describe('WSManager in the GPUI shell', () => {
    afterEach(() => {
      vi.unstubAllGlobals()
      vi.stubGlobal('WebSocket', MockWebSocket)
      delete (window as unknown as Record<string, unknown>).crowbar
      delete (window as unknown as Record<string, unknown>).__CROWBAR__
    })

    it('dials the shell relay with the pane token as a subprotocol', async () => {
      vi.stubGlobal(
        'fetch',
        vi.fn(async () => {
          throw new TypeError('lookup unreachable')
        }),
      )
      const win = window as unknown as Record<string, unknown>
      win.crowbar = { post: vi.fn(), onmessage: null }
      win.__CROWBAR__ = {
        api: 'crowbar://local',
        host: 'local',
        ws: { url: 'ws://127.0.0.1:4100', token: 'abc' },
      }
      createWSManager(hostPorts).subscribe('/v1/stream', vi.fn())
      await vi.waitFor(() => expect(MockWebSocket.instances).toHaveLength(1))
      expect(MockWebSocket.instances[0]).toMatchObject({
        url: 'ws://127.0.0.1:4100/v1/stream',
        protocols: ['crowbar.relay.v1', 'crowbar.token.abc'],
      })
      expect(tauriInstances).toHaveLength(0)
    })
  })

  describe('WSManager host routing', () => {
    it('dials a qualified endpoint on the desktop shim for that host, prefix stripped', () => {
      isTauri.mockReturnValue(true)
      createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn())

      expect(tauriInstances).toHaveLength(1)
      expect(tauriInstances[0].path).toBe('/v1/projects')
      expect(tauriInstances[0].options).toEqual({ hostId: 'h1', idleTimeoutMs: 60_000 })
    })

    it('has a remote stream silent for two pings closed and reopened, its subscribers caught up', () => {
      vi.useFakeTimers()
      isTauri.mockReturnValue(true)
      const mgr = createWSManager(hostPorts)
      const remote = vi.fn()
      const local = vi.fn()
      mgr.subscribe('crowbar://h1/v1/spaces/p/tree', remote)
      mgr.subscribe('/v1/projects', local)
      expect(tauriInstances.map((s) => s.options)).toEqual([
        { hostId: 'h1', idleTimeoutMs: 60_000 },
        undefined,
      ])
      tauriInstances.forEach((s) => s.onopen?.())

      tauriInstances[0].onclose?.()
      vi.advanceTimersByTime(1_000)
      tauriInstances[2].onopen?.()

      expect(tauriInstances[2].options).toEqual({ hostId: 'h1', idleTimeoutMs: 60_000 })
      expect(remote).toHaveBeenCalledWith({ reconnected: true })
      expect(local).not.toHaveBeenCalled()
      vi.useRealTimers()
    })

    it('dials an unqualified endpoint exactly as before: the path alone, no options', () => {
      isTauri.mockReturnValue(true)
      createWSManager(hostPorts).subscribe('/v1/projects', vi.fn())

      expect(tauriInstances[0].path).toBe('/v1/projects')
      expect(tauriInstances[0].options).toBeUndefined()
    })

    it('reads the desktop spelling of the local daemon as local', () => {
      isTauri.mockReturnValue(true)
      createWSManager(hostPorts).subscribe('crowbar://localhost/v1/projects', vi.fn())

      expect(tauriInstances[0].path).toBe('/v1/projects')
      expect(tauriInstances[0].options).toBeUndefined()
    })

    it('keeps one stream per host: the same path on two hosts shares nothing', () => {
      isTauri.mockReturnValue(true)
      const mgr = createWSManager(hostPorts)
      const local = vi.fn()
      const h1 = vi.fn()
      const h2 = vi.fn()
      mgr.subscribe('/v1/projects', local)
      mgr.subscribe('crowbar://h1/v1/projects', h1)
      mgr.subscribe('crowbar://h2/v1/projects', h2)
      mgr.subscribe('crowbar://h1/v1/projects', vi.fn())

      expect(tauriInstances.map((s) => s.options?.hostId)).toEqual([undefined, 'h1', 'h2'])

      tauriInstances[1].onmessage?.({ data: '{"id":"from-h1"}' })
      expect(h1).toHaveBeenCalledExactlyOnceWith({ id: 'from-h1' })
      expect(local).not.toHaveBeenCalled()
      expect(h2).not.toHaveBeenCalled()

      mgr.send('crowbar://h2/v1/projects', { ping: 1 })
      expect(tauriInstances[2].send).toHaveBeenCalledExactlyOnceWith('{"ping":1}')
      expect(tauriInstances[0].send).not.toHaveBeenCalled()
      expect(tauriInstances[1].send).not.toHaveBeenCalled()
    })

    it('cannot dial a remote host from the browser, and does not fall back to local', () => {
      isTauri.mockReturnValue(false)

      expect(() =>
        createWSManager(hostPorts).subscribe('crowbar://h1/v1/projects', vi.fn()),
      ).toThrow(/desktop app/)
      expect(MockWebSocket.instances).toHaveLength(0)
    })

    it.each(['CROWBAR://h1/v1/projects', ' crowbar://h1/v1/projects', 'crowbar://h1//v1/projects'])(
      'refuses the malformed endpoint %j rather than dialling the local daemon',
      (endpoint) => {
        isTauri.mockReturnValue(true)

        expect(() => createWSManager(hostPorts).subscribe(endpoint, vi.fn())).toThrow()
        expect(tauriInstances).toHaveLength(0)
      },
    )
  })
})

describe('WSManager with a host that comes to need an update', () => {
  it('closes the open socket and dials it again only once the host is up', () => {
    vi.useFakeTimers()
    try {
      isTauri.mockReturnValue(true)
      pairRemoteHost('box')
      const set = getOrCreateHostRuntime('box').getState().setStatus
      set('up')
      const mgr = createWSManager(hostPorts)
      const unsubscribe = mgr.subscribe('crowbar://box/v1/stream', vi.fn())
      const socket = tauriInstances[0]
      socket.onopen?.()

      set('update-required')
      expect(socket.close).toHaveBeenCalledTimes(1)
      socket.onclose?.()
      vi.runOnlyPendingTimers()
      expect(tauriInstances).toHaveLength(1)

      set('up')
      expect(tauriInstances).toHaveLength(2)
      unsubscribe()
    } finally {
      destroyHostRuntime('box')
      resetHostWorld()
      vi.useRealTimers()
    }
  })
})
