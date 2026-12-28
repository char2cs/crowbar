import { describe, expect, it } from 'vitest'
import { applyRows, delta, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { applyDelta } from '@/features/agent/stores/fold/fold-live'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import {
  deliveryPending,
  followingASend,
  momentsOf,
  pendingPromptMemo,
  newestRetractable,
  nextToSend,
  onCarriedShown,
  onRowsApplied,
  onSendFailed,
  onSending,
  onSent,
  refusal,
  retryFailed,
  retryRow,
  SESSION_LOST_TEXT,
} from '@/features/agent/stores/outbox/outbox'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import { provider } from '@/__tests__/__fixtures__/chat/agent-chat'
import type { UserItem } from '@/features/agent/stores/item/dialogue/user-item'

const item = (requestId: string, extra: Partial<OutboxItem> = {}): OutboxItem => ({
  requestId,
  wsId: 'w1',
  text: `text of ${requestId}`,
  state: 'queued',
  ...extra,
})

const NONE: PromptMoment[] = []
const TURN: PromptMoment[] = ['turn']

const idle = () => emptyFeed().facts

function running(requestId = 'r0') {
  const l = ledger()
  return applyRows(emptyFeed(), [l.prompt(requestId, 'earlier'), l.start('turn-1', requestId)])
}

describe('nextToSend', () => {
  it('sends the head only when no turn runs and no prompt is pending', () => {
    const items = [item('a'), item('b')]
    expect(nextToSend(items, emptyFeed(), NONE)?.requestId).toBe('a')
    expect(nextToSend(items, running(), NONE)).toBeUndefined()

    const l = ledger()
    const pending = applyRows(emptyFeed(), [l.prompt('r0', 'held')])
    expect(nextToSend(items, pending, NONE)).toBeUndefined()
    expect(nextToSend(onSending(items, 'a'), emptyFeed(), NONE)).toBeUndefined()
  })

  it.each([
    [
      'the chat compacts',
      () => applyRows(emptyFeed(), [ledger().row('marker', { kind: 'compaction_started' })]),
    ],
    ['a reply streams ahead of its rows', () => ({ ...emptyFeed(), liveTail: ['m:turn-1:m1'] })],
  ])('holds the head while %s', (_name, busyFeed) => {
    expect(nextToSend([item('a')], busyFeed(), NONE)).toBeUndefined()
  })

  it('hands a prompt over while a reply streams ahead of its rows, to a CLI that takes one then', () => {
    const streaming = { ...emptyFeed(), liveTail: ['m:turn-1:m1'] }
    expect(nextToSend([item('a')], streaming, TURN)?.requestId).toBe('a')
  })

  it('hands a prompt over at once while a turn runs, to a CLI that takes one then', () => {
    expect(nextToSend([item('a')], running(), TURN)?.requestId).toBe('a')
  })

  it('hands a prompt over at once while the chat compacts, to a CLI that takes one then', () => {
    const l = ledger()
    const compacting = applyRows(emptyFeed(), [l.row('marker', { kind: 'compaction_started' })])
    expect(nextToSend([item('a')], compacting, ['compaction'])?.requestId).toBe('a')
    expect(nextToSend([item('a')], compacting, TURN)).toBeUndefined()
  })

  it('hands the next prompt over while the CLI holds the last, to a CLI that takes them', () => {
    const l = ledger()
    const handed = applyRows(emptyFeed(), [
      l.prompt('r0', 'earlier'),
      l.start('turn-1', 'r0'),
      l.sentInto('s1', 'then this', 'turn-s1'),
    ])
    expect(nextToSend([item('a')], handed, TURN)?.requestId).toBe('a')
    expect(nextToSend([item('a')], handed, NONE)).toBeUndefined()
  })

  it.each([
    { name: 'the daemon answered the POST', acked: true, moments: TURN, next: 'b' },
    { name: 'the POST is in flight', acked: false, moments: TURN, next: undefined },
    { name: 'the CLI takes none mid-turn', acked: true, moments: NONE, next: undefined },
  ])('goes past a prompt whose row is not back when $name', ({ acked, moments, next }) => {
    const items = [item('a', { state: 'sending', acked }), item('b')]
    expect(nextToSend(items, running(), moments)?.requestId).toBe(next)
  })

  it('never hands a prompt to the turn Stop was pressed on: the prompt is the next turn', () => {
    const feed = running()
    const stopping = { ...feed, facts: { ...feed.facts, stopping: 'turn-1' } }
    expect(nextToSend([item('a')], stopping, TURN)).toBeUndefined()
  })

  it('never sends a prompt Esc is taking back', () => {
    expect(nextToSend([item('a', { retractOnAck: true })], emptyFeed(), NONE)).toBeUndefined()
  })

  it('sends past a head the daemon refused, but never past one it may hold', () => {
    const refused = onSendFailed([item('a'), item('b')], 'a', { status: 422, message: 'no' })
    expect(nextToSend(refused, emptyFeed(), NONE)?.requestId).toBe('b')
    for (const failure of [
      { message: 'offline' },
      { status: 502, message: 'bad gateway' },
      { status: 409, code: 'request_outcome_uncertain' as const, message: 'unsure' },
    ]) {
      const held = onSendFailed([item('a'), item('b')], 'a', failure)
      expect(nextToSend(held, emptyFeed(), NONE)).toBeUndefined()
    }
  })

  it('sends the next prompt on the turn_ended row', () => {
    const l = ledger()
    const rows = [l.prompt('r0', 'earlier'), l.start('turn-1', 'r0')]
    const busy = applyRows(emptyFeed(), rows)
    expect(nextToSend([item('a')], busy, NONE)).toBeUndefined()
    const done = applyRows(busy, [l.end('turn-1')])
    expect(nextToSend([item('a')], done, NONE)?.requestId).toBe('a')
  })
})

describe('followingASend', () => {
  const posting = item('a', { state: 'sending' })
  const feed = running()
  const stopping = { ...feed, facts: { ...feed.facts, stopping: 'turn-1' } }
  const follow = [posting, item('b'), item('c')]

  it.each([
    { name: 'behind a POST', items: follow, at: feed, moments: TURN, ids: ['b', 'c'] },
    { name: 'to a CLI that takes none', items: follow, at: feed, moments: NONE, ids: [] },
    { name: 'while the turn stops', items: follow, at: stopping, moments: TURN, ids: [] },
    { name: 'with no POST', items: [item('b')], at: feed, moments: TURN, ids: [] },
    {
      name: 'up to the one Esc takes back',
      items: [posting, item('b'), item('c', { retractOnAck: true })],
      at: feed,
      moments: TURN,
      ids: ['b'],
    },
  ])('$name', ({ items, at, moments, ids }) => {
    expect(followingASend(items, at, moments)).toEqual(ids)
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

describe('send outcomes', () => {
  it('keeps a prompt queued when the send answers busy', () => {
    const items = onSendFailed(onSending([item('a')], 'a'), 'a', {
      status: 409,
      code: 'chat_busy',
      message: 'busy: conflict',
    })
    expect(items[0]).toMatchObject({ state: 'queued', requestId: 'a' })
    expect(items[0]?.error).toBeUndefined()
  })

  it('marks a prompt failed with the service reason on any other error', () => {
    const items = onSendFailed([item('a')], 'a', {
      status: 400,
      code: 'invalid_argument',
      message: 'model is not in the catalogue',
    })
    expect(items[0]).toMatchObject({ state: 'failed', error: 'model is not in the catalogue' })
  })

  it('a send refused with session_lost says the session was lost, never that the provider may have it', () => {
    const items = onSendFailed([item('a')], 'a', {
      status: 409,
      code: 'session_lost',
      message: 'prompt: session lost: conflict',
    })
    expect(items[0]?.error).toBe(SESSION_LOST_TEXT)
    expect(items[0]?.error).not.toMatch(/may already have/i)
    expect(retryFailed(items, 'a', 'fresh')[0]).toMatchObject({
      requestId: 'fresh',
      state: 'queued',
    })
  })

  it('Retry after request_id_conflict uses a fresh request id', () => {
    for (const code of ['request_id_conflict', 'request_outcome_uncertain'] as const) {
      const items = onSendFailed([item('a')], 'a', { status: 409, code, message: 'refused' })
      expect(retryFailed(items, 'a', 'fresh')[0]?.requestId).toBe('fresh')
    }
  })

  it('retries a send that failed on a network error under the same request id', () => {
    const offline = onSendFailed([item('a')], 'a', { message: 'Failed to fetch' })
    expect(retryFailed(offline, 'a', 'fresh')[0]).toMatchObject({ requestId: 'a', state: 'queued' })
    const crashed = onSendFailed([item('a')], 'a', { status: 502, message: 'bad gateway' })
    expect(retryFailed(crashed, 'a', 'fresh')[0]?.requestId).toBe('a')
  })

  it('Retry on a settled or refused prompt row sends the text under a fresh request id', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.prompt('r1', 'one'),
      l.settle('r1'),
      l.prompt('r2', 'two'),
      l.settle('r2', false, 'session_lost'),
      l.prompt('r3', 'three'),
    ])
    const fresh = item('fresh')
    for (const id of ['p:r1', 'p:r2']) {
      const row = feed.items.get(id) as UserItem
      expect(retryRow([], feed.facts, row, fresh)).toEqual([{ ...fresh, retryOf: row.requestId }])
    }
    expect(retryRow([], feed.facts, feed.items.get('p:r3') as UserItem, fresh)).toEqual([])
  })

  it('Retry on the prompt of a failed turn sends it again, never while that turn runs', () => {
    const l = ledger()
    const started = applyRows(emptyFeed(), [l.prompt('r1', 'one'), l.start('turn-1', 'r1')])
    const row = started.items.get('p:r1') as UserItem
    const fresh = item('fresh')
    expect(retryRow([], started.facts, row, fresh)).toEqual([])
    const failed = applyRows(started, [
      l.row('turn_failed', { reason: 'turn_failed' }, { turnId: 'turn-1' }),
    ])
    expect(retryRow([], failed.facts, row, fresh)).toEqual([{ ...fresh, retryOf: 'r1' }])
  })
})

describe('onRowsApplied', () => {
  it('hands the prompt to the rows once its user_message lands', () => {
    const items = onSent(onSending([item('a'), item('b')], 'a'), 'a')
    const l = ledger()
    const before = applyRows(emptyFeed(), [l.start('turn-0'), l.end('turn-0')])
    expect(onRowsApplied(items, before.facts)).toBe(items)
    const landed = applyRows(before, [l.prompt('a', 'text of a')])
    expect(onRowsApplied(items, landed.facts).map((left) => left.requestId)).toEqual(['b'])
  })
})

describe('onCarriedShown', () => {
  it('keeps a carried prompt until a prompt row lands in the feed', () => {
    const items = [{ ...item('a'), carried: true as const }, item('b')]
    const l = ledger()
    const started = applyRows(emptyFeed(), [l.start('turn-0')])
    expect(onCarriedShown(items, started)).toBe(items)
    const landed = applyRows(started, [l.prompt('r9', 'text of a')])
    expect(onCarriedShown(items, landed).map((left) => left.requestId)).toEqual(['b'])
  })
})

describe('newestRetractable', () => {
  it('cannot take back a prompt the daemon carries', () => {
    const carried = [{ ...onSending([item('a')], 'a')[0]!, carried: true as const }]
    expect(newestRetractable(carried, emptyFeed())).toBeNull()
  })

  it('takes back the newest unsent prompt before anything the daemon holds', () => {
    const items = [onSent(onSending([item('a')], 'a'), 'a')[0]!, item('b')]
    expect(newestRetractable(items, emptyFeed())).toEqual({ kind: 'unsent', item: items[1] })
  })

  it('waits for an in-flight send, and retracts one the daemon acknowledged', () => {
    const sending = onSending([item('a')], 'a')
    expect(newestRetractable(sending, emptyFeed())?.kind).toBe('in_flight')
    expect(newestRetractable(onSent(sending, 'a'), emptyFeed())).toEqual({
      kind: 'held',
      requestId: 'a',
      text: 'text of a',
    })
  })

  it('retracts a pending prompt, or a delivered one whose turn has said nothing', () => {
    const l = ledger()
    const pending = applyRows(emptyFeed(), [l.prompt('r1', 'one')])
    expect(newestRetractable([], pending)).toMatchObject({ kind: 'held', requestId: 'r1' })
    const delivered = applyRows(pending, [l.start('turn-1', 'r1')])
    expect(newestRetractable([], delivered)).toEqual({
      kind: 'held',
      requestId: 'r1',
      text: 'one',
    })
    const spoke = applyRows(delivered, [l.text('turn-1', 'm1', 0, 'Working on it')])
    expect(newestRetractable([], spoke)).toEqual({ kind: 'stop' })
    expect(newestRetractable([], applyRows(spoke, [l.end('turn-1')]))).toBeNull()
  })

  it('stops a turn whose reply is streaming ahead of its rows', () => {
    const l = ledger()
    const delivered = applyRows(emptyFeed(), [l.prompt('r1', 'one'), l.start('turn-1', 'r1')])
    expect(newestRetractable([], applyDelta(delivered, delta('m1', 1, 'Work')))).toEqual({
      kind: 'stop',
    })
  })
})

describe('deliveryPending', () => {
  it('is true from the send until a turn takes the prompt', () => {
    const l = ledger()
    const pending = applyRows(emptyFeed(), [l.prompt('r1', 'one')])
    const memo = pendingPromptMemo()
    expect(deliveryPending(onSending([item('a')], 'a'), idle(), memo)).toBe(true)
    expect(deliveryPending([], pending.facts, memo)).toBe(true)
    const taken = applyRows(pending, [l.start('t', 'r1')]).facts
    expect(deliveryPending([item('a')], taken, memo)).toBe(false)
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
