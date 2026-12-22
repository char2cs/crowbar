import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { HostStream } from '@/core/stream/host-stream'
import type { Frame } from '@/core/stream/frame/frame'
import type { ScopeKindHandler } from '@/core/stream/scope/scope-kind-handler'

const wire = vi.hoisted(() => {
  const state = {
    sent: [] as unknown[],
    deliver: (_raw: unknown) => {},
    drop: () => {},
    stopped: 0,
  }
  const stop = () => {
    state.stopped++
  }
  const subscribe = (_endpoint: string, cb: (raw: unknown) => void) => {
    state.deliver = cb
    return stop
  }
  const send = (_endpoint: string, data: unknown) => void state.sent.push(data)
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
const HOST_SCOPES = ['projects', 'operations']
const sentOps = () => wire.sent.filter((m) => !HOST_SCOPES.includes((m as { scope: string }).scope))

beforeEach(() => {
  wire.sent.length = 0
  wire.stopped = 0
  frames.length = 0
  stream = new HostStream('local', new Map([['chat', handler]]))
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

  it('signals reach only the listener of that kind', () => {
    stream.hold('chat:a')
    const wanted = vi.fn()
    const other = vi.fn()
    stream.onSignal('chat:a', 'ping', wanted)
    stream.onSignal('chat:a', 'pong', other)
    wire.deliver({ t: 'signal', scope: 'chat:a', kind: 'ping', data: 7 })
    expect(wanted).toHaveBeenCalledWith(7)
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
