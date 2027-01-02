import { describe, expect, it } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

type Rows = (l: ReturnType<typeof ledger>) => LedgerRow[]

const factsAfter = (rows: Rows) => applyRows(emptyFeed(), rows(ledger())).facts
const queuedAfter = (rows: Rows) => factsAfter(rows).queue.map((message) => message.requestId)

describe('the queue of a thread', () => {
  it.each<{ name: string; rows: Rows; left: string[] }>([
    {
      name: 'keeps the order they were queued in',
      rows: (l) => [l.queue('a', 'one'), l.queue('b', 'two')],
      left: ['a', 'b'],
    },
    {
      name: 'holds a repeated one once',
      rows: (l) => [l.queue('a', 'one'), l.queue('a', 'one')],
      left: ['a'],
    },
    {
      name: 'puts one that failed to start back in front',
      rows: (l) => [l.queue('b', 'two'), l.queue('a2', 'one', { first: true, retryOf: 'a' })],
      left: ['a2', 'b'],
    },
    {
      name: 'lets go of the one that was sent',
      rows: (l) => [l.queue('a', 'one'), l.queue('b', 'two'), l.prompt('a', 'one')],
      left: ['b'],
    },
    {
      name: 'lets go of the one that was taken out, on this device or another',
      rows: (l) => [l.queue('a', 'one'), l.queue('b', 'two'), l.settle('a', false, 'retracted')],
      left: ['b'],
    },
  ])('$name', ({ rows, left }) => {
    expect(queuedAfter(rows)).toEqual(left)
  })

  it('remembers one taken out as retracted and draws no row for it', () => {
    const l = ledger()
    const rows = [l.queue('a', 'one'), l.settle('a', false, 'retracted')]
    const feed = applyRows(emptyFeed(), rows)
    expect(feed.facts.prompts.a).toEqual({ state: 'retracted' })
    expect(feed.order).toEqual([])
  })
})

describe('a held queue', () => {
  const failedFirst: Rows = (l) => [
    l.prompt('a', 'one'),
    l.queue('b', 'two'),
    l.settle('a', false, 'not_started'),
  ]
  const restart = { reason: 'daemon_restart', requestId: undefined, detail: undefined }

  it.each<{ name: string; rows: Rows; hold: object | null }>([
    {
      name: 'waits after a restart of the daemon',
      rows: (l) => [l.queue('a', 'one'), l.hold('daemon_restart')],
      hold: restart,
    },
    {
      name: 'has nothing to hold when nothing waits',
      rows: (l) => [l.hold('daemon_restart')],
      hold: null,
    },
    {
      name: 'goes on once released',
      rows: (l) => [l.queue('a', 'one'), l.hold('daemon_restart'), l.release()],
      hold: null,
    },
    {
      name: 'ends when the last one is taken out',
      rows: (l) => [
        l.queue('a', 'one'),
        l.hold('daemon_restart'),
        l.settle('a', false, 'retracted'),
      ],
      hold: null,
    },
    {
      name: 'waits behind a message that failed',
      rows: failedFirst,
      hold: { requestId: 'a', reason: 'not_started' },
    },
    {
      name: 'goes on when the failed message is sent again',
      rows: (l) => [...failedFirst(l), l.prompt('a2', 'one', 'a')],
      hold: null,
    },
    {
      name: 'does not stop for a prompt the person stopped',
      rows: (l) => [l.prompt('a', 'one'), l.queue('b', 'two'), l.settle('a', false, 'retracted')],
      hold: null,
    },
  ])('$name', ({ rows, hold }) => {
    expect(factsAfter(rows).hold).toEqual(hold)
  })
})
