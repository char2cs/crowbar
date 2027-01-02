import { describe, expect, it } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { applyLive, applyRow, emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import {
  applyRows,
  delta,
  ledger,
  recordedRows,
} from '@/__tests__/__fixtures__/transcript/ledger-rows'

const feedAt = (seq: number): ChatFeed => ({ ...emptyFeed(), seq })
const shown = (f: ChatFeed) => [...f.order, ...f.liveTail]

describe('prompt delivery', () => {
  it.each([
    ['runner_exited', { state: 'refused', reason: 'runner_exited' }],
    ['retracted', { state: 'retracted' }],
  ])('reads a prompt settled unconsumed for %s as %j', (reason, fact) => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [l.prompt('r1', 'a'), l.settle('r1', false, reason)])
    expect(feed.facts.prompts.r1).toEqual(fact)
  })

  it('shows a prompt whose lost session was replaced once, where the fresh session takes it up', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'a'),
      l.row('session_lost', { provider: 'provider-a', sessionId: 's1', reason: 'refused' }),
      l.settle('r1', false, 'session_lost'),
      l.row('runner_exited', { runnerId: 'runner-1', reason: 'resume_failed', exitCode: 0 }),
      l.prompt('r1', 'a'),
      l.row('marker', { kind: 'from_record' }),
      l.start('turn-1', 'r1'),
    ])
    expect(feed.facts.prompts.r1).toEqual({ state: 'delivered', turnId: 'turn-1' })
    expect(feed.order.map((id) => feed.items.get(id))).toMatchObject([
      { kind: 'user', requestId: 'r1' },
      { kind: 'marker', marker: 'from_record' },
    ])
  })

  it('drops a prompt retracted before delivery from the order', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [l.prompt('r1', 'a'), l.settle('r1', false, 'retracted')])
    expect(feed.facts.prompts.r1).toEqual({ state: 'retracted' })
    expect(feed.order).toEqual([])
  })

  it('reads a turn retracted before any output as its prompt retracted, leaving no row', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'a'),
      l.start('turn-1', 'r1'),
      l.retract('turn-1'),
    ])
    expect(feed.facts.prompts.r1).toEqual({ state: 'retracted' })
    expect(feed.facts.running).toBeNull()
    expect(feed.order).toEqual([])
  })

  it('keeps a retracted turn that had output, under its divider', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'a'),
      l.start('turn-1', 'r1'),
      l.text('turn-1', 'm1', 0, 'partial'),
      l.retract('turn-1'),
    ])
    expect(feed.facts.prompts.r1).toEqual({ state: 'retracted', turnId: 'turn-1' })
    expect(feed.order).toEqual(['p:r1', 'm:turn-1:m1', 'k:4'])
  })

  it('draws a stopped turn once, under the reply its provider flushed after the stop', () => {
    const rows = recordedRows('feed-codex-pre-unix.txt', 52, 58)
    const prompt = rows[0] as LedgerRow<'user_message'>
    const turn = prompt.turnId!
    const feed = applyRows(feedAt(prompt.seq - 1), rows)

    const reply = feed.order.find((id) => feed.items.get(id)?.kind === 'text')
    const thought = feed.order.find((id) => feed.items.get(id)?.kind === 'reasoning')
    expect(feed.order).toEqual([`p:${prompt.body.requestId}`, thought, reply, 'k:54'])
    expect(feed.items.get(reply!)?.turnId).toBe(turn)
  })

  it('folds a reply that streamed before its rows into the item a replay folds', () => {
    const l = ledger()
    const head = [l.prompt('r1', 'a'), l.start('turn-1', 'r1')]
    const rows = [l.text('turn-1', 'm1', 0, 'one\ntwo', true), l.end('turn-1')]
    const replayed = applyRows(emptyFeed(), [...head, ...rows])
    const streamed = applyRows(applyLive(applyRows(emptyFeed(), head), delta('m1', 1, 'one')), rows)
    expect(streamed.items.get('m:turn-1:m1')).toEqual(replayed.items.get('m:turn-1:m1'))
  })

  it('streams a stopped turn above its marker at every moment (recorded Stop)', () => {
    const rows = recordedRows('feed-codex-pre-unix.txt', 52, 58)
    const prompt = rows[0] as LedgerRow<'user_message'>
    const reply = rows[4] as LedgerRow<'assistant_text'>
    const text = `m:${prompt.turnId}:${reply.body.messageId}`
    let feed = applyRows(feedAt(prompt.seq - 1), rows.slice(0, 2))
    feed = applyLive(feed, delta(reply.body.messageId, 1, '1. Apple', { turnId: prompt.turnId! }))
    const thought = `r:${prompt.turnId}:${reply.body.messageId}`
    for (const row of rows.slice(2)) {
      feed = applyRow(feed, row)
      const reasoned = row.seq >= 57 ? [thought] : []
      expect(shown(feed)).toEqual([`p:${prompt.body.requestId}`, ...reasoned, text, 'k:54'])
      const item = feed.items.get(text) as TextItem
      if (item.settled) expect(item.text).toMatch(/^1\. Apple/)
    }
  })

  it('brings a retracted prompt back above whatever output follows its retract', () => {
    for (const late of ['text', 'tool'] as const) {
      const l = ledger()
      const feed = applyRows(emptyFeed(), [
        l.prompt('r1', 'a'),
        l.start('turn-1', 'r1'),
        l.retract('turn-1'),
        late === 'text' ? l.text('turn-1', 'm1', -1, 'partial') : l.tool('turn-1', 'tool-1', 'pre'),
        l.end('turn-1', 'interrupted'),
      ])
      expect(feed.order).toEqual(['p:r1', late === 'text' ? 'm:turn-1:m1' : 't:tool-1', 'k:3'])
      expect(feed.facts.prompts.r1).toEqual({ state: 'delivered', turnId: 'turn-1' })
    }
  })

  it('brings a retracted prompt back when its turn streams after the retract', () => {
    const l = ledger()
    const traceless = applyRows(emptyFeed(), [
      l.prompt('r1', 'a'),
      l.start('turn-1', 'r1'),
      l.retract('turn-1'),
    ])
    expect(traceless.order).toEqual([])
    const feed = applyLive(traceless, delta('m1', 1, 'late'))
    expect(shown(feed)).toEqual(['p:r1', 'm:turn-1:m1', 'k:3'])
  })

  it('never folds a turn that streamed text traceless', () => {
    const l = ledger()
    const streaming = applyLive(
      applyRows(emptyFeed(), [l.prompt('r1', 'a'), l.start('turn-1', 'r1')]),
      delta('m1', 1, 'Work'),
    )
    const ended = applyRow(streaming, l.retract('turn-1'))
    expect(shown(ended)).toEqual(['p:r1', 'm:turn-1:m1', 'k:3'])
    const flushed = applyRow(ended, l.text('turn-1', 'm1', -1, 'Work'))
    expect(shown(flushed)).toEqual(['p:r1', 'm:turn-1:m1', 'k:3'])
  })

  it('delivers a prompt recorded into the running turn by its own row', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'a'),
      l.start('turn-1', 'r1'),
      l.sentInto('r2', 'b', 'turn-1'),
    ])
    expect(feed.facts.prompts.r2).toEqual({ state: 'delivered', turnId: 'turn-1' })
  })

  it('reads a prompt sent during a turn below what that turn still says, as it was delivered', () => {
    const l = ledger()
    const sent = { requestId: 'r2', text: 'and?', origin: 'crowbar' as const }
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'look at this'),
      l.start('turn-1', 'r1'),
      l.row('user_message', { ...sent, delivery: 'type' }, { turnId: 'turn-2' }),
      l.tool('turn-1', 'read', 'pre'),
      l.tool('turn-1', 'read', 'post'),
      l.text('turn-1', 'm1', 0, 'You asked nothing yet.', true),
      l.end('turn-1'),
      l.start('turn-2', 'r2'),
      l.text('turn-2', 'm2', 0, 'A circle.', true),
    ])
    expect(feed.order).toEqual(['p:r1', 't:read', 'm:turn-1:m1', 'p:r2', 'm:turn-2:m2'])
  })

  it('keeps a prompt sent mid-turn below that turn, and its reply under it', () => {
    const l = ledger()
    const waiting = applyRows(emptyFeed(), [
      l.prompt('r1', 'a'),
      l.start('turn-1', 'r1'),
      l.tool('turn-1', 'tool-1', 'pre'),
      l.sentInto('r2', 'b', 'turn-2'),
      l.tool('turn-1', 'tool-1', 'post'),
      l.tool('turn-1', 'tool-2', 'pre'),
      l.text('turn-1', 'm1', 0, 'DONE-A', true),
    ])
    expect(waiting.facts.prompts.r2).toMatchObject({ state: 'pending' })
    const parked = ['p:r1', 't:tool-1', 'm:turn-1:m1', 't:tool-2', 'p:r2']
    expect(waiting.order).toEqual(parked)
    const taken = applyRows(waiting, [
      l.end('turn-1'),
      l.start('turn-2', 'r2'),
      l.text('turn-2', 'm2', 0, 'BANANA', true),
    ])
    expect(taken.order).toEqual([...parked, 'm:turn-2:m2'])
  })

  it('keeps a prompt the running turn took where it was sent, settled, with the turn going on', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'count to ten'),
      l.start('turn-1', 'r1'),
      l.text('turn-1', 'm1', 0, '1, 2, 3', true),
      l.sentInto('r2', 'then say hi', 'turn-2'),
      l.settle('r2', true, 'joined_turn'),
      l.text('turn-1', 'm2', 0, 'hi', true),
    ])
    expect(feed.facts.prompts.r2).toEqual({ state: 'settled' })
    expect(feed.facts.running?.turnId).toBe('turn-1')
    expect(feed.order).toEqual(['p:r1', 'm:turn-1:m1', 'p:r2', 'm:turn-1:m2'])
  })
})

describe('divider', () => {
  it('draws one switch divider for switches back and forth with nothing said between', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.row('marker', { kind: 'provider_switched', detail: 'provider-b' }),
      l.row('marker', { kind: 'model_changed', detail: 'big' }),
      l.row('marker', { kind: 'provider_switched', detail: 'provider-a' }),
      l.row('marker', { kind: 'provider_switched', detail: 'provider-b' }),
    ])
    expect(feed.order).toEqual(['k:1'])
    expect(feed.items.get('k:1')).toMatchObject({
      parts: [
        { marker: 'provider_switched', detail: 'provider-b' },
        { marker: 'model_changed', detail: 'big' },
      ],
    })
  })

  it('draws a switch of provider, model and effort as one divider above the prompt it carries', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.row('user_message', {
        requestId: 'r1',
        text: 'go',
        origin: 'crowbar',
        delivery: 'restart',
      }),
      l.row('marker', { kind: 'effort_changed', detail: 'low' }),
      l.row('marker', { kind: 'provider_switched', detail: 'provider-a' }),
      l.row('marker', { kind: 'model_changed', detail: 'model-a' }),
      l.start('turn-1', 'r1'),
      l.end('turn-1'),
      l.row('marker', { kind: 'model_changed', detail: 'model-b' }),
    ])
    const kinds = feed.order.map((id) => feed.items.get(id)?.kind)
    expect(kinds).toEqual(['marker', 'user', 'marker'])
    expect(feed.items.get(feed.order[0]!)).toMatchObject({
      parts: [
        { marker: 'provider_switched', detail: 'provider-a' },
        { marker: 'model_changed', detail: 'model-a' },
        { marker: 'effort_changed', detail: 'low' },
      ],
    })
    expect(feed.items.get(feed.order[2]!)).toMatchObject({
      marker: 'model_changed',
      detail: 'model-b',
    })
  })

  it('queues a prompt typed into the live CLI without a launch, then delivers it with its turn', () => {
    const l = ledger()
    const queued = applyRows(emptyFeed(), [
      l.delivered('r1', 'go', 'type'),
      l.row('marker', { kind: 'model_changed', detail: 'model-a' }),
    ])
    expect(queued.facts.prompts.r1).toEqual({ state: 'pending', seq: 1 })
    expect(queued.order.map((id) => queued.items.get(id)?.kind)).toEqual(['user', 'marker'])

    const taken = applyRows(queued, [l.start('turn-1', 'r1')])
    expect(taken.facts.prompts.r1).toEqual({ state: 'delivered', turnId: 'turn-1' })
  })

  it('shows what the CLI warned its user about as a notice in the transcript', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.row('marker', { kind: 'warning', detail: 'Code Mode is unavailable' }),
    ])
    expect(feed.order).toEqual(['k:1'])
    expect(feed.items.get('k:1')).toMatchObject({
      kind: 'marker',
      marker: 'warning',
      detail: 'Code Mode is unavailable',
    })
  })

  it('draws a warning the chat already shows once, though each new connection repeats it', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.row('marker', { kind: 'warning', detail: 'no bubblewrap' }),
      l.start('turn-1'),
      l.end('turn-1'),
      l.row('marker', { kind: 'warning', detail: 'no bubblewrap' }),
      l.row('marker', { kind: 'warning', detail: 'resumed on another model' }),
    ])
    const warnings = feed.order.filter((id) => feed.items.get(id)?.kind === 'marker')
    expect(warnings.map((id) => (feed.items.get(id) as { detail?: string }).detail)).toEqual([
      'no bubblewrap',
      'resumed on another model',
    ])
  })

  it('draws a repeated warning once though each repeat names a fresh request id', () => {
    const l = ledger()
    const fallback = (ray: string, req: string) =>
      l.row('marker', {
        kind: 'warning',
        detail: `Falling back to HTTPS. 401 Unauthorized, cf-ray: ${ray}-SCL, request id: ${req}`,
      })
    const feed = applyRows(emptyFeed(), [
      fallback('a5678e78ccede79c', 'req_29b2bd5a9f54455d'),
      fallback('a5678329cf05b4df', 'req_00ff11ee22dd33cc'),
    ])
    expect(feed.order.filter((id) => feed.items.get(id)?.kind === 'marker')).toHaveLength(1)
  })

  it('draws a lost session that was continued from the record as the continuation alone', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.row('session_lost', {
        provider: 'provider-a',
        sessionId: 's1',
        reason: 'could not resume',
      }),
      l.row('marker', { kind: 'from_record' }),
    ])
    expect(feed.order.map((id) => feed.items.get(id))).toMatchObject([
      { kind: 'marker', marker: 'from_record' },
    ])
  })
})
