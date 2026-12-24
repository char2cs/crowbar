import { describe, expect, it } from 'vitest'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

const move = { requestId: 'm1', from: 'a', to: 'b' }

describe('move rows', () => {
  it('shows a move as one marker, placed at the end of the feed', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [l.row('move', move as never)])
    expect(feed.order).toEqual(['m:m1'])
    expect(feed.items.get('m:m1')).toMatchObject({ kind: 'marker', marker: 'move', move })
  })

  it('merges a later row for the same move over what was asked', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.row('move', move as never),
      l.row('move', { ...move, to: 'c' } as never),
    ])
    expect(feed.order).toEqual(['m:m1'])
    expect(feed.items.get('m:m1')).toMatchObject({ move: { from: 'a', to: 'c' } })
  })

  it.each([{ scope: 's1' }, { scope: 's2' }])(
    'leaves a move inside subagent scope %j out of the transcript',
    (extra) => {
      const l = ledger()
      const feed = applyRows(emptyFeed(), [l.row('move', move as never, extra)])
      expect(feed.order).toEqual([])
    },
  )

  const asked = { phase: 'requested' as const, requestId: 'm1', to: 'b' }
  const moved = { ...asked, phase: 'done' as const, toDir: '/b' }
  const drawn = (feed: ReturnType<typeof applyRows>) => feed.order.includes('m:m1')

  it.each(['applying', 'done', 'failed'])(
    'never draws a %s move that names where it goes and nowhere it came from',
    (phase) => {
      const l = ledger()
      const rows = [l.start('t1'), l.end('t1'), l.row('move', { ...moved, phase } as never)]
      expect(drawn(applyRows(emptyFeed(), rows))).toBe(false)
    },
  )

  it('takes back nothing it never drew as a new thread’s first move lands', () => {
    const l = ledger()
    const waiting = applyRows(emptyFeed(), [l.prompt('r1', 'hello'), l.row('move', asked)])
    expect(drawn(waiting)).toBe(false)

    const done = applyRows(waiting, [l.row('move', moved), l.start('t1', 'r1')])

    expect(drawn(done)).toBe(false)
  })

  it('keeps the line of a thread that worked before, asked and done', () => {
    const l = ledger()
    const waiting = applyRows(emptyFeed(), [l.start('t1'), l.end('t1'), l.row('move', asked)])
    expect(drawn(waiting)).toBe(true)

    const done = applyRows(waiting, [l.row('move', { ...moved, fromDir: '/a' })])

    expect(drawn(done)).toBe(true)
  })

  it('draws an asked-for move when the rows before it are on an earlier page', () => {
    const l = ledger('chat-1', 40)
    const feed = { ...emptyFeed(), seq: 39, from: 39 }
    expect(drawn(applyRows(feed, [l.row('move', asked)]))).toBe(true)
  })
})
