import { describe, expect, it } from 'vitest'
import { applyRow, emptyFeed, FeedFold } from '@/features/agent/stores/fold/feed-fold'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

type Ledger = ReturnType<typeof ledger>

describe('applyRow', () => {
  it('orders items by the seq of their first row and never re-sorts', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'hi'),
      l.start('turn-1'),
      l.text('turn-1', 'm1', 0, 'Hel'),
      l.tool('turn-1', 'tool-1', 'pre'),
      l.text('turn-1', 'm1', 1, 'lo', true),
      l.tool('turn-1', 'tool-1', 'post'),
    ])
    expect(feed.order).toEqual(['p:r1', 'm:turn-1:m1', 't:tool-1'])
    expect(feed.items.get('m:turn-1:m1')?.seq).toBe(3)
  })

  it('reads a message reported whole after its calls above them, a closing reply below', () => {
    const l = ledger()
    const tools = (id: string) => [l.tool('turn-1', id, 'pre'), l.tool('turn-1', id, 'post')]
    const whole = (id: string) => l.text('turn-1', id, 0, id, true)
    const feed = applyRows(emptyFeed(), [
      l.start('turn-1'),
      ...tools('s0'),
      l.tool('turn-1', 's1', 'pre'),
      whole('A'),
      l.tool('turn-1', 's1', 'post'),
      ...tools('f'),
      whole('B'),
      ...tools('z'),
      whole('C'),
      l.end('turn-1'),
      l.start('turn-2'),
      l.tool('turn-2', 'g', 'pre'),
      l.tool('turn-2', 'g', 'post'),
      l.text('turn-2', 'D', 0, 'D', true),
      ...[l.tool('turn-2', 'h', 'pre'), l.tool('turn-2', 'h', 'post'), l.end('turn-2')],
    ])
    const turn1 = ['t:s0', 'm:turn-1:A', 't:s1', 'm:turn-1:B', 't:f', 't:z', 'm:turn-1:C']
    expect(feed.order).toEqual([...turn1, 'm:turn-2:D', 't:g', 't:h'])
    const m = ledger()
    const streamed = applyRows(emptyFeed(), [
      ...[m.tool('turn-3', 'a', 'pre'), m.tool('turn-3', 'a', 'post')],
      m.text('turn-3', 'chunked', 0, 'first part'),
      ...[m.tool('turn-4', 'b', 'pre'), m.tool('turn-4', 'b', 'post')],
      m.text('turn-4', 'complete', -1, 'reported complete'),
    ])
    expect(streamed.order).toEqual(['t:a', 'm:turn-3:chunked', 't:b', 'm:turn-4:complete'])
  })

  it('keeps the p:<requestId> id from user_message through settle', () => {
    const l = ledger()
    let feed = applyRow(emptyFeed(), l.prompt('r1', 'hi'))
    expect(feed.facts.prompts.r1).toEqual({ state: 'pending', seq: 1 })
    feed = applyRow(feed, l.start('turn-1', 'r1'))
    expect(feed.facts.prompts.r1).toEqual({ state: 'delivered', turnId: 'turn-1' })
    feed = applyRow(feed, l.settle('r1'))
    expect(feed.facts.prompts.r1).toEqual({ state: 'settled' })
    expect(feed.order).toEqual(['p:r1'])
    expect(feed.facts.running?.turnId).toBe('turn-1')
  })

  it('applies a row once when it arrives in replay and live', () => {
    const l = ledger()
    const rows = [l.prompt('r1', 'hi'), l.text('turn-1', 'm1', 0, 'Hel')]
    const once = applyRows(emptyFeed(), rows)
    const twice = applyRows(once, rows)
    expect(twice).toBe(once)
    expect(twice.order).toEqual(['p:r1', 'm:turn-1:m1'])
  })

  it('keeps the identity of untouched items, order and facts', () => {
    const l = ledger()
    const before = applyRows(emptyFeed(), [
      l.prompt('r1', 'hi'),
      l.start('turn-1', 'r1'),
      l.text('turn-1', 'm1', 0, 'a'),
    ])
    const after = applyRow(before, l.text('turn-1', 'm1', 1, 'b'))
    expect(after.items.get('p:r1')).toBe(before.items.get('p:r1'))
    expect(after.items.get('m:turn-1:m1')).not.toBe(before.items.get('m:turn-1:m1'))
    expect(after.order).toBe(before.order)
    expect(after.facts).toBe(before.facts)
    expect(after.scoped).toBe(before.scoped)
  })

  it('keeps a subagent scope out of the order, under its card', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.row('subagent', { phase: 'start', type: 'explore' }, { turnId: 'turn-1', scope: 'sub-1' }),
      { ...l.tool('turn-1', 'inner', 'pre', 'Grep'), scope: 'sub-1' },
    ])
    expect(feed.order).toEqual(['s:sub-1'])
    expect(feed.scoped['sub-1']).toEqual(['t:inner'])
    expect(feed.facts.liveSubagents).toEqual(['s:sub-1'])
  })

  it('opens an ask as a pending choice and resolves it', () => {
    const l = ledger()
    let feed = applyRow(emptyFeed(), l.ask('q1'))
    expect(feed.facts.openAsks).toEqual(['a:q1'])
    expect((feed.items.get('a:q1') as AskItem).choice).toMatchObject({
      id: 'q1',
      pending: true,
      answerable: true,
    })
    feed = applyRow(feed, l.answer('q1', 'y'))
    expect(feed.facts.openAsks).toEqual([])
    expect((feed.items.get('a:q1') as AskItem).choice).toMatchObject({
      pending: false,
      answeredOptionIds: ['y'],
    })
  })

  it.each([
    {
      title: 'reads a message that lands while its calls run above them, as it was said',
      rows: (l: Ledger) => [
        l.prompt('r1', 'go'),
        l.start('turn-1', 'r1'),
        l.tool('turn-1', 'step-1', 'pre'),
        l.tool('turn-1', 'step-1', 'post'),
        l.tool('turn-1', 'step-2', 'pre'),
        l.tool('turn-1', 'step-3', 'pre'),
        l.text('turn-1', 'm1', 0, 'Step 1 done, so steps 2 and 3 now.', true),
        l.tool('turn-1', 'step-2', 'post'),
        l.tool('turn-1', 'step-3', 'post'),
        l.text('turn-1', 'm2', 0, 'Done.', true),
      ],
      order: ['p:r1', 't:step-1', 'm:turn-1:m1', 't:step-2', 't:step-3', 'm:turn-1:m2'],
    },
    {
      title: 'reads a launch switch above the prompt that caused it',
      rows: (l: Ledger) => [
        l.prompt('r0', 'earlier'),
        l.start('turn-0', 'r0'),
        l.end('turn-0'),
        l.delivered('r1', 'on', 'restart'),
        l.row('marker', { kind: 'provider_switched', detail: 'p2' }),
        l.row('marker', { kind: 'model_changed', detail: 'big' }),
        l.start('turn-1', 'r1'),
        l.row('marker', { kind: 'compaction_ended' }),
      ],
      order: ['p:r0', 'k:5', 'p:r1', 'k:8'],
    },
    {
      title: 'leaves a queued prompt above a selection change made while it waits',
      rows: (l: Ledger) => [
        l.prompt('r0', 'earlier'),
        l.start('turn-0', 'r0'),
        l.delivered('r1', 'queued', 'api'),
        l.row('marker', { kind: 'model_changed', detail: 'big' }),
      ],
      order: ['p:r0', 'p:r1', 'k:4'],
    },
  ])('$title', ({ rows, order }) => {
    expect(applyRows(emptyFeed(), rows(ledger())).order).toEqual(order)
  })
})

describe('FeedFold', () => {
  it('copies the item map, the order and the turn records once per replay', () => {
    const l = ledger()
    const fold = new FeedFold(emptyFeed())
    const turn = (i: number) => [
      l.prompt(`r${i}`, `prompt ${i}`),
      l.start(`turn-${i}`, `r${i}`),
      l.tool(`turn-${i}`, `tool-${i}`, 'pre'),
      l.text(`turn-${i}`, `m${i}`, 0, `reply ${i}`, true),
      l.row('turn_ended', { status: 'done', effort: 'high' }, { turnId: `turn-${i}` }),
    ]
    for (const row of turn(0)) fold.apply(row)
    const first = fold.finish()
    const { prompts, efforts, output } = first.facts
    for (let i = 1; i < 50; i++) for (const row of turn(i)) fold.apply(row)
    const last = fold.finish()
    expect(last.order).toHaveLength(150)
    expect(last.items).toBe(first.items)
    expect(last.order).toBe(first.order)
    expect(last.facts.prompts).toBe(prompts)
    expect(last.facts.efforts).toBe(efforts)
    expect(last.facts.output).toBe(output)
  })

  it('settles only the turn that ended', () => {
    const l = ledger()
    const fold = new FeedFold(emptyFeed())
    for (const row of [
      l.start('turn-a'),
      l.text('turn-a', 'ma', 0, 'from a'),
      l.tool('turn-a', 'tool-a', 'pre'),
      l.start('turn-b'),
      l.text('turn-b', 'mb', 0, 'from b'),
      l.tool('turn-b', 'tool-b', 'pre'),
      l.end('turn-a'),
    ])
      fold.apply(row)
    const { items } = fold.finish()
    expect((items.get('m:turn-a:ma') as TextItem).settled).toBe(true)
    expect((items.get('t:tool-a') as ToolItem).status).toBe('abandoned')
    expect((items.get('m:turn-b:mb') as TextItem).settled).toBe(false)
    expect((items.get('t:tool-b') as ToolItem).status).toBe('running')
  })
})
