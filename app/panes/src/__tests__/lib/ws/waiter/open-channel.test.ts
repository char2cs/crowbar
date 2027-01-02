import { describe, it, expect, vi } from 'vitest'

vi.mock('@/lib/ws/socket/create-transport', async () => {
  const { fakeSocket } = await import('@/__tests__/__fixtures__/daemon/ws-context')
  return { createTransport: () => fakeSocket(0) }
})

const { openChannel, retryOf } = await import('@/lib/ws/waiter/open-channel')
const { fakeChannel, fakeContext, fakePorts, fakeSocket } =
  await import('@/__tests__/__fixtures__/daemon/ws-context')

describe('openChannel', () => {
  it('dials a dialable endpoint and registers the channel', () => {
    const ctx = fakeContext()
    const ch = openChannel(ctx, '/v1/ws/x')
    expect(ch.socket).not.toBeNull()
    expect(ctx.channels.get('/v1/ws/x')).toBe(ch)
  })

  it.each([
    ['crowbar://box/v1/ws/x', 'box'],
    ['crowbar://other/v1/ws/y', 'other'],
  ])('parks %s while its host may not be dialled and watches the host', (endpoint, hostId) => {
    const ctx = fakeContext({ ports: fakePorts({ mayDial: () => false }) })
    const ch = openChannel(ctx, endpoint)
    expect(ch.socket).toBeNull()
    expect(ctx.parked.watch).toHaveBeenCalledWith(hostId)
  })

  it('leaves nobody waiting on a channel parked for a lost host', () => {
    const reject = vi.fn()
    const old = fakeChannel({ waiters: [{ resolve: vi.fn(), reject }] })
    const ports = fakePorts({ mayDial: () => false, isHostLost: () => true })
    openChannel(fakeContext({ ports }), old.endpoint, retryOf(old, 4000))
    expect(reject).toHaveBeenCalledOnce()
  })

  it.each([2, 3])(
    'does not close again a socket in state %s when the host needs an update',
    (state) => {
      const onHostOutdated = vi.fn((_hostId: string, _listener: VoidFunction) => () => {})
      const ctx = fakeContext({ ports: fakePorts({ onHostOutdated }) })
      const ch = openChannel(ctx, 'crowbar://box/v1/ws/x')
      ch.socket = fakeSocket(state)

      onHostOutdated.mock.calls[0]?.[1]()

      expect(ch.socket.close).not.toHaveBeenCalled()
    },
  )

  it('closes a remote socket when its host comes to need an update, dropping what was queued', () => {
    const onHostOutdated = vi.fn((_hostId: string, _listener: VoidFunction) => () => {})
    const ctx = fakeContext({ ports: fakePorts({ onHostOutdated }) })
    const ch = openChannel(ctx, 'crowbar://box/v1/ws/x')
    ch.outbox.push('queued')

    onHostOutdated.mock.calls[0]?.[1]()

    expect(ch.socket?.close).toHaveBeenCalledTimes(1)
    expect(ch.outbox).toHaveLength(0)
  })

  it('takes subscribers and waiters over from a retry', () => {
    const old = fakeChannel({
      callbacks: new Set([vi.fn()]),
      waiters: [{ resolve: vi.fn(), reject: vi.fn() }],
    })
    const ch = openChannel(fakeContext(), old.endpoint, retryOf(old, 4000))
    expect(ch.callbacks).toBe(old.callbacks)
    expect(ch.waiters).toHaveLength(1)
    expect(old.waiters).toHaveLength(0)
    expect(ch.reconnectDelay).toBe(4000)
  })
})
