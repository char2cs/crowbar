import { describe, expect, it, vi } from 'vitest'
import { StateFeed } from '@/sdk/slot/feed/state-feed'

type Step = (feed: StateFeed<number>, listener: (value: number) => void) => unknown

const listen: Step = (feed, listener) => feed.subscribe(listener)
const leave: Step = (feed, listener) => feed.subscribe(listener)()
const set =
  (value: number): Step =>
  (feed) =>
    feed.set(value)

describe('StateFeed', () => {
  it.each([
    ['nothing before anything is set', [listen], [], undefined],
    ['each value set', [listen, set(1), set(2)], [1, 2], 2],
    ['a late listener the value held', [set(1), listen, set(2)], [1, 2], 2],
    ['a listener that left nothing more', [leave, set(1)], [], 1],
  ])('tells %s', (_name, steps, told, held) => {
    const feed = new StateFeed<number>()
    const heard = vi.fn()
    steps.forEach((step) => step(feed, heard))
    expect(heard.mock.calls.map(([value]) => value)).toEqual(told)
    expect(feed.current()).toBe(held)
  })
})
