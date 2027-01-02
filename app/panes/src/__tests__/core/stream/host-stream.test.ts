import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { HostStream } from '@/core/stream/host-stream'
import type { Frame } from '@/core/frame'
import type { ScopeKindHandler } from '@/core/stream/scope/scope-kind-handler'
import { startStream } from '@/core/stream/stream'
import { followSpaces } from '@/core/entities/entity/follow-spaces'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

const wire = vi.hoisted(() => {
  const state = {
    sent: [] as unknown[],
    sentTo: {} as Record<string, unknown[]>,
    by: {} as Record<string, (raw: unknown) => void>,
    deliver: (_raw: unknown) => {},
    drop: () => {},
    stopped: 0,
  }
  const stop = () => {
    state.stopped++
  }
  const subscribe = (endpoint: string, cb: (raw: unknown) => void) => {
    state.deliver = cb
    state.by[endpoint] = cb
    return stop
  }
  const send = (endpoint: string, data: unknown) => {
    state.sent.push(data)
    ;(state.sentTo[endpoint] ??= []).push(data)
  }
  const onDrop = (_endpoint: string, listener: () => void) => {
    state.drop = listener
    return () => {}
  }
  const opened = () => Promise.resolve()
  return Object.assign(state, { wsManager: { subscribe, send, onDrop, opened } })
})

vi.mock('@/core/stream/ws-manager', () => ({ wsManager: wire.wsManager }))

let stream: HostStream
const frames: Frame[] = []
const handler: ScopeKindHandler = { frame: (_hostId, f) => void frames.push(f) }
const HOST_SCOPES = ['spaces', 'operations']
const sentOps = () => wire.sent.filter((m) => !HOST_SCOPES.includes((m as { scope: string }).scope))

beforeEach(() => {
  wire.sent.length = 0
  wire.stopped = 0
  frames.length = 0
  stream = new HostStream('local', () => ({ chat: handler }))
  stream.start()
  wire.deliver({ t: 'ready', epoch: 'e1' })
  wire.sent.length = 0
})

afterEach(() => {
  stream.stop()
  vi.restoreAllMocks()
})

describe('HostStream', () => {
  it('sends sub on the first hold and unsub only on the last release', () => {
    const first = stream.hold('chat:a')
    const second = stream.hold('chat:a')
    first()
    expect(sentOps()).toEqual([{ op: 'sub', scope: 'chat:a' }])
    second()
    expect(sentOps()).toEqual([
      { op: 'sub', scope: 'chat:a' },
      { op: 'unsub', scope: 'chat:a' },
    ])
  })

  it('a release called twice counts once', () => {
    const first = stream.hold('chat:a')
    const second = stream.hold('chat:a')
    first()
    first()
    expect(stream.holding('chat:a')).toBe(true)
    second()
    expect(stream.holding('chat:a')).toBe(false)
  })

  it('resubscribe sends unsub then sub for a held scope and nothing for another', () => {
    stream.hold('chat:a')
    wire.sent.length = 0
    stream.resubscribe('chat:a')
    stream.resubscribe('chat:b')
    expect(sentOps()).toEqual([
      { op: 'unsub', scope: 'chat:a' },
      { op: 'sub', scope: 'chat:a' },
    ])
  })

  it('a synced frame tells the watchers, and a late watcher hears it at once', () => {
    stream.hold('chat:a')
    const early = vi.fn()
    const late = vi.fn()
    stream.watch('chat:a', { synced: early })
    wire.deliver({ t: 'synced', scope: 'chat:a' })
    stream.watch('chat:a', { synced: late })
    expect(early).toHaveBeenCalledTimes(1)
    expect(late).toHaveBeenCalledTimes(1)
  })

  it('a closed resync frame subscribes again and a refused one tells the watcher', () => {
    stream.hold('chat:a')
    const refused = vi.fn()
    stream.watch('chat:a', { refused })
    wire.sent.length = 0
    wire.deliver({ t: 'closed', scope: 'chat:a', reason: 'resync' })
    expect(sentOps()).toEqual([{ op: 'sub', scope: 'chat:a' }])

    const problem = { code: 'not_found', message: 'gone' }
    wire.deliver({ t: 'closed', scope: 'chat:a', reason: 'refused', problem })
    expect(refused).toHaveBeenCalledWith(problem)
    expect(stream.holding('chat:a')).toBe(false)
  })

  it('a snapshot lost to a drop is reported to the watcher as failed', () => {
    stream.hold('chat:a')
    const failed = vi.fn()
    stream.watch('chat:a', { failed })
    wire.drop()
    expect(failed).toHaveBeenCalledWith(1)
  })

  it('a drop before the scope was ever asked for is reported as failed too', () => {
    wire.drop()
    stream.hold('chat:a')
    const failed = vi.fn()
    stream.watch('chat:a', { failed })
    wire.drop()
    expect(failed).toHaveBeenCalledTimes(1)
  })

  it('a scope that is current has nothing to fail when the socket drops', () => {
    stream.hold('chat:a')
    const failed = vi.fn()
    stream.watch('chat:a', { failed })
    wire.deliver({ t: 'synced', scope: 'chat:a' })
    wire.drop()
    expect(failed).not.toHaveBeenCalled()
  })

  it('signals reach only the listener of that kind', () => {
    stream.hold('chat:a')
    const wanted = vi.fn()
    const other = vi.fn()
    stream.onSignal('chat:a', 'ping', wanted)
    stream.onSignal('chat:a', 'pong', other)
    wire.deliver({ t: 'signal', scope: 'chat:a', kind: 'ping', data: 7 })
    expect(wanted).toHaveBeenCalledWith(7, undefined)
    wire.deliver({ t: 'signal', scope: 'chat:a', kind: 'ping', id: 'git', data: 8 })
    expect(wanted).toHaveBeenLastCalledWith(8, 'git')
    expect(other).not.toHaveBeenCalled()
  })

  it('reports an entity kind it does not know and keeps the scope', () => {
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    stream.hold('chat:a')
    wire.deliver({ t: 'entity', scope: 'chat:a', kind: 'widget', id: 'x' })
    wire.deliver({ t: 'synced', scope: 'chat:a' })
    expect(logged).toHaveBeenCalledWith('Stream chat:a:', expect.anything())
    expect(stream.holding('chat:a')).toBe(true)
    expect(frames.at(-1)).toEqual({ t: 'synced', scope: 'chat:a' })
  })

  it('frames for a scope nobody holds are ignored', () => {
    wire.deliver({ t: 'synced', scope: 'chat:z' })
    expect(frames).toEqual([])
  })

  it.each([1, 2, 3])('stop called %i times lets go of the socket once', (calls) => {
    for (let i = 0; i < calls; i++) stream.stop()
    expect(wire.stopped).toBe(1)
  })
})

describe('the spaces a host lists', () => {
  const LOCAL = '/v1/stream'
  const REMOTE = 'crowbar://host-1/v1/stream'
  const space = (id: string, gone?: true) => ({
    t: 'entity',
    scope: 'spaces',
    kind: 'space',
    id,
    ...(gone ? { gone } : { data: { id, name: id, root: `/${id}`, order: 0 } }),
  })
  let stops: (() => void)[] = []

  beforeEach(() => {
    stream.stop()
    wire.sentTo = {}
    resetEntities()
    pairRemoteHost('host-1')
    stops = [startStream(), followSpaces()]
    wire.by[LOCAL]({ t: 'ready', epoch: 'e1' })
    wire.by[REMOTE]({ t: 'ready', epoch: 'h1' })
  })

  afterEach(() => {
    for (const stop of stops) stop()
    resetHostWorld()
  })

  it('holds spaces and operations, then one scope per space, per host, until it is gone', () => {
    const boot = [
      { op: 'sub', scope: 'spaces' },
      { op: 'sub', scope: 'operations' },
    ]
    expect(wire.sentTo[LOCAL]).toEqual(boot)
    expect(wire.sentTo[REMOTE]).toEqual(boot)

    wire.by[LOCAL](space('s1'))
    wire.by[LOCAL]({ t: 'synced', scope: 'spaces' })
    expect(wire.sentTo[LOCAL].slice(2)).toEqual([{ op: 'sub', scope: 'space:s1' }])
    expect(wire.sentTo[REMOTE]).toEqual(boot)

    wire.by[LOCAL](space('s1', true))
    expect(wire.sentTo[LOCAL].slice(3)).toEqual([{ op: 'unsub', scope: 'space:s1' }])
  })
})
