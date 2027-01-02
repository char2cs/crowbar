import { describe, expect, it } from 'vitest'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import type { PromptOutcome } from '@/features/agent/api/prompt/prompt-outcome'
import {
  endingOf,
  outcomeInFeed,
} from '@/features/agent/stores/sending/unanswered/ending/ending-of'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'

const plain: UnansweredSend = { requestId: 'r1', wsId: 'w1', text: 'hi' }
const edited: UnansweredSend = { ...plain, takeBack: { id: 't1', isKept: true } }
const removed: UnansweredSend = { ...plain, takeBack: { id: 't1', isKept: false } }
const busy = { busy: true as const }
const ours: PromptOutcome = { state: 'retracted', takeBack: 't1' }

describe('endingOf', () => {
  it.each<[string, UnansweredSend, PromptOutcome, string]>([
    ['a message that waits', plain, { state: 'waiting' }, 'closes'],
    ['a message taken back elsewhere', plain, { state: 'retracted' }, 'closes'],
    ['a message that never came', plain, { state: 'unknown' }, 'gives back'],
    ['one that may still be on its way', { ...plain, ...busy }, { state: 'unknown' }, 'stays'],
    ['a retry that never came', { ...plain, retryOf: 'r0' }, { state: 'unknown' }, 'closes'],
    ['our own take-back', edited, ours, 'gives back'],
    ['our own removal', removed, ours, 'closes'],
    ['a take-back that lost', edited, { state: 'retracted', takeBack: 't2' }, 'closes'],
    ['a take-back that came too late', edited, { state: 'consumed' }, 'closes'],
    ['a take-back that never came', edited, { state: 'pending' }, 'closes'],
    ['a take-back still asked for', { ...edited, ...busy }, { state: 'pending' }, 'hides'],
    ['a take-back of what never came', edited, { state: 'unknown' }, 'gives back'],
    ['a removal of what never came', removed, { state: 'unknown' }, 'closes'],
  ])('%s', (_name, send, outcome, ending) => {
    expect(endingOf(send, outcome)).toBe(ending)
  })
})

describe('outcomeInFeed', () => {
  const { facts } = emptyFeed()
  it.each([
    { name: 'says nothing of an id it does not show', shown: facts, state: undefined },
    {
      name: 'knows what waits',
      shown: { ...facts, queue: [{ requestId: 'r1', text: 'hi' }] },
      state: 'waiting',
    },
    {
      name: 'goes by the id and never by the words',
      shown: { ...facts, queue: [{ requestId: 'r2', text: 'hi' }] },
      state: undefined,
    },
  ])('$name', ({ shown, state }) => {
    expect(outcomeInFeed(plain, shown)?.state).toBe(state)
  })
})
