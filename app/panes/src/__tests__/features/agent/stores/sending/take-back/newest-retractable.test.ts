import { describe, expect, it } from 'vitest'
import { applyRows, delta, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { applyDelta } from '@/features/agent/stores/fold/fold-live'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import { newestRetractable } from '@/features/agent/stores/sending/take-back/newest-retractable'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'

const item = (requestId: string, extra: Partial<SendingItem> = {}): SendingItem => ({
  requestId,
  wsId: 'w1',
  text: `text of ${requestId}`,
  ...extra,
})

const held = (requestId: string, text: string) => ({ kind: 'held', requestId, text })

describe('newestRetractable', () => {
  const l = ledger()
  const queued = applyRows(emptyFeed(), [l.queue('q1', 'one'), l.queue('q2', 'two')])
  const sent = item('b')

  it.each([
    {
      name: 'cannot take back a prompt the daemon carries',
      items: [item('a', { carried: true })],
      feed: emptyFeed(),
      target: null,
    },
    {
      name: 'waits for a send the daemon has not answered',
      items: [item('a', { acked: true }), sent],
      feed: queued,
      target: { kind: 'in_flight', item: sent },
    },
    {
      name: 'takes back one the daemon acknowledged',
      items: [item('a', { acked: true })],
      feed: emptyFeed(),
      target: held('a', 'text of a'),
    },
    {
      name: 'takes the newest queued one before the turn that runs',
      items: [],
      feed: applyRows(queued, [l.start('turn-0')]),
      target: held('q2', 'two'),
    },
  ])('$name', ({ items, feed, target }) => {
    expect(newestRetractable(items, feed)).toEqual(target)
  })

  it('retracts a pending prompt, or a delivered one whose turn has said nothing', () => {
    const l = ledger()
    const pending = applyRows(emptyFeed(), [l.prompt('r1', 'one')])
    expect(newestRetractable([], pending)).toEqual(held('r1', 'one'))
    const delivered = applyRows(pending, [l.start('turn-1', 'r1')])
    expect(newestRetractable([], delivered)).toEqual(held('r1', 'one'))
    const spoke = applyRows(delivered, [l.text('turn-1', 'm1', 0, 'Working on it')])
    expect(newestRetractable([], spoke)).toEqual({ kind: 'stop' })
    expect(newestRetractable([], applyRows(spoke, [l.end('turn-1')]))).toBeNull()
    expect(newestRetractable([], applyDelta(delivered, delta('m1', 1, 'Work')))).toEqual({
      kind: 'stop',
    })
  })
})
