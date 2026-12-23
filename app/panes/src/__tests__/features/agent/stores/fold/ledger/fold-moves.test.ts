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
})
