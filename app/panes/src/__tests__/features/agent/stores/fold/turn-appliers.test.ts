import { describe, expect, it } from 'vitest'
import { applyRow, emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

describe('turn appliers', () => {
  it.each(['done', 'interrupted'] as const)(
    'settles every text of a turn when the turn ends %s',
    (status) => {
      const l = ledger()
      const feed = applyRows(emptyFeed(), [
        l.text('turn-1', 'm1', 0, 'Hel'),
        l.end('turn-1', status),
      ])
      expect(feed.items.get('m:turn-1:m1')).toMatchObject({ text: 'Hel', settled: true })
    },
  )

  it('reads a tool still running when its turn was interrupted as interrupted', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.start('turn-1'),
      l.tool('turn-1', 'done', 'pre'),
      l.tool('turn-1', 'done', 'post'),
      l.tool('turn-1', 'open', 'pre'),
      l.end('turn-1', 'interrupted'),
    ])
    expect((feed.items.get('t:done') as ToolItem).status).toBe('ok')
    expect((feed.items.get('t:open') as ToolItem).status).toBe('interrupted')
    expect(feed.facts.running).toBeNull()
    expect(feed.order.at(-1)).toBe('k:5')
    expect(feed.items.get('k:5')).toMatchObject({ kind: 'marker', marker: 'turn_interrupted' })
  })

  it('draws a pill marker for a switch and tracks compaction as a fact', () => {
    const l = ledger()
    let feed = applyRow(emptyFeed(), l.row('marker', { kind: 'compaction_started' }))
    expect(feed.facts.compacting).toBe(true)
    expect(feed.order).toEqual([])
    feed = applyRows(feed, [
      l.row('marker', { kind: 'compaction_ended' }),
      l.row('marker', { kind: 'model_changed', detail: 'big' }),
    ])
    expect(feed.facts.compacting).toBe(false)
    expect(feed.order).toEqual(['k:2', 'k:3'])
  })

  it('draws /compact and the compaction it ran as one divider carrying the command', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', '/compact'),
      l.start('turn-1', 'r1'),
      l.end('turn-1'),
      l.row('marker', { kind: 'compaction_ended' }),
    ])
    expect(feed.order).toHaveLength(1)
    expect(feed.items.get(feed.order[0]!)).toMatchObject({
      kind: 'marker',
      marker: 'compaction_ended',
      command: '/compact',
    })
  })

  it("names the model each turn ran on: its CLI's launch model, then any change", () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.runner('r1', 'model-a'),
      l.start('turn-1', 'r1'),
      l.end('turn-1'),
      l.row('marker', { kind: 'model_changed', detail: 'model-b' }),
      l.start('turn-2'),
      l.end('turn-2'),
      l.runner('r2'),
      l.start('turn-3'),
    ])
    expect(feed.facts.models).toEqual({ 'turn-1': 'model-a', 'turn-2': 'model-b' })
  })
})
