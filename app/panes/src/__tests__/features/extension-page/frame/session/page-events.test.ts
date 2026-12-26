import { beforeEach, describe, expect, it, vi } from 'vitest'
import { PageEvents } from '@/features/extension-page/frame/session/page-events'
import { gitOwner } from '@/__tests__/__fixtures__/extension-page/git-extension'

const stream = vi.hoisted(() => ({
  held: [] as string[],
  listeners: new Set<(data: unknown, id?: string) => void>(),
}))
vi.mock('@/core/stream/stream', () => ({
  holdScope: (hostId: string, scope: string) => {
    const hold = `${hostId} ${scope}`
    stream.held.push(hold)
    return () => stream.held.splice(stream.held.indexOf(hold), 1)
  },
  onSignal: (
    _hostId: string,
    _scope: string,
    _kind: string,
    cb: (data: unknown, id?: string) => void,
  ) => {
    stream.listeners.add(cb)
    return () => stream.listeners.delete(cb)
  },
}))

const emit = (name: string, owner: string) =>
  stream.listeners.forEach((hear) => hear({ name, payload: { n: 1 } }, owner))

beforeEach(() => {
  stream.held.length = 0
  stream.listeners.clear()
})

describe('PageEvents', () => {
  it('relays only its extension’s subscribed events and lets the stream go', () => {
    const post = vi.fn()
    const events = new PageEvents(gitOwner, post)
    events.subscribe(1, 'git.review-changed')
    events.subscribe(2, 'git.status-changed')
    expect(stream.held).toEqual(['local space:s1'])
    emit('git.review-changed', 'other')
    emit('git.else', 'git')
    emit('git.review-changed', 'git')
    expect(post.mock.calls).toEqual([
      [
        {
          kind: 'extension.event',
          extensionId: 'git',
          spaceId: 's1',
          name: 'git.review-changed',
          payload: { n: 1 },
        },
      ],
    ])
    events.unsubscribe(1)
    emit('git.review-changed', 'git')
    expect(post).toHaveBeenCalledTimes(1)
    events.unsubscribe(2)
    expect(stream.listeners.size).toBe(0)
    expect(stream.held).toEqual([])
  })
})
