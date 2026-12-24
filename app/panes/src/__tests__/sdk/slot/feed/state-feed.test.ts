import { describe, expect, it, vi } from 'vitest'
import { StateFeed } from '@/sdk/slot/feed/state-feed'

describe('StateFeed', () => {
  it('holds nothing until something is set', () => {
    const feed = new StateFeed<number>()
    const heard = vi.fn()
    feed.subscribe(heard)
    expect(feed.current()).toBeUndefined()
    expect(heard).not.toHaveBeenCalled()
  })

  it('tells every listener each value, and a late one the value it holds', () => {
    const feed = new StateFeed<number>()
    const early = vi.fn()
    const late = vi.fn()
    feed.subscribe(early)
    feed.set(1)
    feed.subscribe(late)
    feed.set(2)
    expect(early.mock.calls).toEqual([[1], [2]])
    expect(late.mock.calls).toEqual([[1], [2]])
    expect(feed.current()).toBe(2)
  })

  it('tells a listener that left nothing more', () => {
    const feed = new StateFeed<number>()
    const heard = vi.fn()
    feed.subscribe(heard)()
    feed.set(1)
    expect(heard).not.toHaveBeenCalled()
  })
})
