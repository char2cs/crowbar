import { describe, expect, it } from 'vitest'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

describe('tool rounds', () => {
  it.each([
    ['a whole message above the tool round it closes', true, 'above'],
    ['a message streamed after a finished round below it', false, 'below'],
  ])('places %s', (_name, final, side) => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'go'),
      l.start('turn-1', 'r1'),
      l.tool('turn-1', 'a', 'pre'),
      l.tool('turn-1', 'a', 'post'),
      l.text('turn-1', 'm1', 0, 'said', final),
    ])
    const message = feed.order.indexOf('m:turn-1:m1')
    const round = feed.order.indexOf('t:a')
    expect(message < round).toBe(side === 'above')
  })

  it('forgets the round when the turn ends', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'go'),
      l.start('turn-1', 'r1'),
      l.tool('turn-1', 'a', 'pre'),
      l.text('turn-1', 'm1', 0, 'done', true),
      l.end('turn-1'),
    ])
    expect(feed.facts.calls['turn-1']).toBeUndefined()
  })
})
