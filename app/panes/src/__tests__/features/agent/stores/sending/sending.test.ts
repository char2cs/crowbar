import { describe, expect, it } from 'vitest'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import {
  deliveryPending,
  isOutcomeUnknown,
  isRecorded,
  isRetryable,
  joinsQueue,
  momentsOf,
  pendingPromptMemo,
  refusal,
  stillSending,
} from '@/features/agent/stores/sending/sending'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import type { SendFailure } from '@/features/agent/stores/sending/send-failure'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import { provider } from '@/__tests__/__fixtures__/chat/agent-chat'
import type { UserItem } from '@/features/agent/stores/item/dialogue/user-item'

const item = (requestId: string, extra: Partial<SendingItem> = {}): SendingItem => ({
  requestId,
  wsId: 'w1',
  text: `text of ${requestId}`,
  ...extra,
})

const NONE: PromptMoment[] = []
const TURN: PromptMoment[] = ['turn']
const ids = (items: SendingItem[]) => items.map((left) => left.requestId)

function running(): ChatFeed {
  const l = ledger()
  return applyRows(emptyFeed(), [l.prompt('r0', 'earlier'), l.start('turn-1', 'r0')])
}

function stopping(): ChatFeed {
  const feed = running()
  return { ...feed, facts: { ...feed.facts, stopping: 'turn-1' } }
}

describe('joinsQueue', () => {
  const streaming = () => ({ ...emptyFeed(), liveTail: ['m:turn-1:m1'] })
  const after = (rows: Parameters<typeof applyRows>[1]) => () => applyRows(emptyFeed(), rows)
  const compacting = after([ledger().row('marker', { kind: 'compaction_started' })])
  const pending = after([ledger().prompt('r0', 'held')])
  const asking = after([ledger().ask('a1')])
  const queued = after([ledger().queue('q', 'later')])

  it.each<{ name: string; feed: () => ChatFeed; moments: PromptMoment[]; waits: boolean }>([
    { name: 'nothing runs', feed: emptyFeed, moments: NONE, waits: false },
    { name: 'a turn runs', feed: running, moments: NONE, waits: true },
    { name: 'a turn runs that takes messages', feed: running, moments: TURN, waits: false },
    { name: 'that turn is being stopped', feed: stopping, moments: TURN, waits: true },
    { name: 'a reply streams', feed: streaming, moments: NONE, waits: true },
    { name: 'the chat compacts', feed: compacting, moments: TURN, waits: true },
    { name: 'it takes one then', feed: compacting, moments: ['compaction'], waits: false },
    { name: 'a prompt is pending', feed: pending, moments: NONE, waits: true },
    { name: 'the agent asks', feed: asking, moments: TURN, waits: true },
    { name: 'others wait already', feed: queued, moments: TURN, waits: true },
  ])('answers $waits while $name', ({ feed, moments, waits }) => {
    expect(joinsQueue(feed(), moments)).toBe(waits)
  })
})

describe('momentsOf', () => {
  it('reads when the provider takes a prompt, and nothing for one it does not list', () => {
    const listed = [provider('agent', 'Agent', { promptAcceptsDuring: TURN })]
    expect(momentsOf(listed, 'agent')).toEqual(TURN)
    expect(momentsOf(listed, 'other')).toEqual([])
    expect(momentsOf([], undefined)).toEqual([])
  })
})

describe('what a failure says about the message', () => {
  it.each<{ failure: SendFailure; recorded: boolean; unknown: boolean }>([
    { failure: { message: 'offline' }, recorded: false, unknown: true },
    { failure: { status: 502, message: 'bad gateway' }, recorded: false, unknown: true },
    { failure: { status: 400, message: 'no such model' }, recorded: false, unknown: false },
    {
      failure: { status: 503, code: 'agent_not_started', message: 'no' },
      recorded: true,
      unknown: false,
    },
  ])('reads $failure.message', ({ failure, recorded, unknown }) => {
    expect(isRecorded(failure)).toBe(recorded)
    expect(isOutcomeUnknown(failure)).toBe(unknown)
  })
})

describe('isRetryable', () => {
  const l = ledger()
  const settled = applyRows(emptyFeed(), [
    l.prompt('done', 'one'),
    l.settle('done'),
    l.prompt('refused', 'two'),
    l.settle('refused', false, 'session_lost'),
    l.prompt('pending', 'three'),
  ])
  const run = ledger()
  const started = applyRows(emptyFeed(), [run.prompt('ran', 'one'), run.start('turn-1', 'ran')])
  const failed = applyRows(started, [
    run.row('turn_failed', { reason: 'turn_failed' }, { turnId: 'turn-1' }),
  ])
  const requeued = applyRows(settled, [l.queue('again', 'two', { retryOf: 'refused' })])
  const retrying = [item('x', { retryOf: 'refused' })]

  it.each([
    { name: 'a settled prompt', feed: settled, id: 'done', items: [], can: true },
    { name: 'a refused prompt', feed: settled, id: 'refused', items: [], can: true },
    { name: 'a pending prompt', feed: settled, id: 'pending', items: [], can: false },
    { name: 'one on its way again', feed: settled, id: 'refused', items: retrying, can: false },
    { name: 'one queued again', feed: requeued, id: 'refused', items: [], can: false },
    { name: 'one whose turn runs', feed: started, id: 'ran', items: [], can: false },
    { name: 'one whose turn failed', feed: failed, id: 'ran', items: [], can: true },
  ])('$name: $can', ({ feed, id, items, can }) => {
    expect(isRetryable(feed, items, feed.items.get(`p:${id}`) as UserItem)).toBe(can)
  })
})

describe('stillSending', () => {
  const l = ledger()
  const started = applyRows(emptyFeed(), [l.start('turn-0'), l.end('turn-0')])
  const sent = applyRows(started, [l.prompt('a', 'text of a')])
  const queued = applyRows(started, [ledger('c1', 3).queue('a', 'text of a')])
  const other = applyRows(started, [ledger('c1', 3).prompt('r9', 'text of c')])

  it.each<{ name: string; items: SendingItem[]; feed: ChatFeed | undefined; left: string[] }>([
    { name: 'its row lands', items: [item('a'), item('b')], feed: sent, left: ['b'] },
    { name: 'it waits in the queue', items: [item('a'), item('b')], feed: queued, left: ['b'] },
    { name: 'any prompt lands', items: [item('c', { carried: true })], feed: other, left: [] },
    {
      name: 'it was taken, no feed',
      items: [item('a', { acked: true })],
      feed: undefined,
      left: [],
    },
  ])('lets a message go once $name', ({ items, feed, left }) => {
    expect(ids(stillSending(items, feed))).toEqual(left)
  })

  it('keeps the same list while nothing landed', () => {
    const items = [item('a'), item('c', { carried: true })]
    expect(stillSending(items, started)).toBe(items)
    expect(stillSending(items, undefined)).toBe(items)
  })
})

describe('deliveryPending', () => {
  it('is true from the send until a turn takes the prompt', () => {
    const l = ledger()
    const pending = applyRows(emptyFeed(), [l.prompt('r1', 'one')])
    const memo = pendingPromptMemo()
    expect(deliveryPending([item('a')], emptyFeed().facts, memo)).toBe(true)
    expect(deliveryPending([], pending.facts, memo)).toBe(true)
    const taken = applyRows(pending, [l.start('t', 'r1')]).facts
    expect(deliveryPending([], taken, memo)).toBe(false)
  })

  it('reads the prompts once until one of them changes', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [l.prompt('r1', 'one'), l.start('t', 'r1')])
    let reads = 0
    const prompts = new Proxy(feed.facts.prompts, {
      ownKeys: (target) => (reads++, Reflect.ownKeys(target)),
    })
    const facts = { ...feed.facts, prompts }
    const memo = pendingPromptMemo()
    for (let i = 0; i < 3; i++) expect(deliveryPending([], facts, memo)).toBe(false)
    expect(reads).toBe(1)
  })
})

describe('refusal', () => {
  it('refuses an empty box silently, and a photo still uploading or an oversized prompt aloud', () => {
    expect(refusal('')).toBe('')
    expect(refusal('see ![shot.png](blob:local-id)')).toMatch(/finish uploading/)
    expect(refusal('x'.repeat(64 * 1024 + 1))).toMatch(/too large/)
    expect(refusal('see ![shot.png](chats/c1/attachments/shot.png)')).toBeNull()
  })
})
