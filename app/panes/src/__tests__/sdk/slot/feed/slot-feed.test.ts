import { describe, expect, it, vi } from 'vitest'
import { SlotFeed } from '@/sdk/slot/feed/slot-feed'

describe('SlotFeed', () => {
  it('holds the latest value and tells each subscriber until it unsubscribes', () => {
    const feed = new SlotFeed<string[]>([])
    const first = vi.fn()
    const second = vi.fn()
    const stop = feed.subscribe(first)
    feed.subscribe(second)
    feed.set(['a'])
    stop()
    feed.set(['b'])
    expect(feed.current()).toEqual(['b'])
    expect(first.mock.calls).toEqual([[['a']]])
    expect(second.mock.calls).toEqual([[['a']], [['b']]])
  })
})
