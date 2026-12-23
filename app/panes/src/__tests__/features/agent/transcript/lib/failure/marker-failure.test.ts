import { describe, expect, it } from 'vitest'
import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'
import { markerFailure, stoppedByYou } from '@/features/agent/transcript/lib/failure/marker-failure'

const marker = (fields: Partial<MarkerItem>): MarkerItem =>
  ({ kind: 'marker', id: 'm', seq: 1, at: '', marker: 'warning', ...fields }) as MarkerItem

describe('stoppedByYou', () => {
  it.each([
    ['stopped', true],
    ['retracted', true],
    ['provider_idle', false],
    [undefined, false],
  ])('is %s: %s', (reason, stopped) => {
    expect(stoppedByYou(reason)).toBe(stopped)
  })
})

describe('markerFailure', () => {
  it.each([
    [
      'a turn that failed for want of a sign-in',
      marker({ marker: 'turn_failed', failureKind: 'auth' }),
      { provider: 'Provider A' },
      { tone: 'warn', way: 'sign-in', headline: 'Signed out of Provider A' },
    ],
    [
      'a turn that hit a usage limit',
      marker({ marker: 'turn_failed', failureKind: 'limit' }),
      {},
      { tone: 'limit', way: 'switch-model', headline: 'Usage limit reached' },
    ],
    [
      'a turn that failed with no reason given',
      marker({ marker: 'turn_failed' }),
      {},
      { tone: 'danger', way: 'retry' },
    ],
    [
      'a lost session',
      marker({ marker: 'session_lost' }),
      {},
      { tone: 'danger', way: 'new-conversation', headline: 'The session was lost' },
    ],
    [
      'a runner that could not start',
      marker({ marker: 'runner_exited', reason: 'spawn_failed', detail: 'no such file' }),
      { provider: 'provider a' },
      {
        tone: 'danger',
        way: 'none',
        headline: 'Provider a could not start',
        hint: 'no such file',
        tag: 'Stopped · Provider a could not start: no such file',
      },
    ],
    [
      'a runner that could not start for an unnamed provider',
      marker({ marker: 'runner_exited', reason: 'spawn_failed' }),
      {},
      { headline: 'The agent could not start', hint: 'Check that its CLI is installed.' },
    ],
    [
      'a turn cut short unexpectedly',
      marker({ marker: 'turn_interrupted', reason: 'provider_idle' }),
      {},
      { tone: 'warn', way: 'retry', tag: 'Interrupted unexpectedly' },
    ],
    [
      'a turn cut short',
      marker({ marker: 'turn_interrupted', reason: 'crash' }),
      {},
      { tone: 'warn', way: 'retry', tag: 'Interrupted' },
    ],
  ])('words %s', (_, item, context, expected) => {
    expect(markerFailure(item, context)).toMatchObject(expected)
  })

  it.each([
    ['a runner that exited on its own', marker({ marker: 'runner_exited', reason: 'done' })],
    ['a turn you stopped', marker({ marker: 'turn_interrupted', reason: 'stopped' })],
    ['a marker that is no failure', marker({ marker: 'warning' })],
  ])('says nothing of %s', (_, item) => {
    expect(markerFailure(item)).toBeUndefined()
  })
})
