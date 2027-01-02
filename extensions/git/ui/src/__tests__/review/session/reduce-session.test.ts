import { describe, expect, it } from 'vitest'
import type { LifecycleMessage } from '@/review/session/lifecycle-message'
import { INITIAL_SESSION, reduceSession } from '@/review/session/reduce-session'
import type { ReviewSession } from '@/review/session/review-session'
import { revealParams } from '@/review/session/reveal-params'

function message(overrides: Partial<LifecycleMessage>): LifecycleMessage {
  return { paneId: 'p1', event: 'mount', params: {}, state: undefined, ...overrides }
}

const OPEN: ReviewSession = {
  wsId: 'ws-1',
  view: 'files',
  diffStyle: 'unified',
  active: true,
  reveal: { path: 'a.ts', nonce: 1 },
}

describe('reduceSession', () => {
  it('starts on the conversation of an unknown workspace', () => {
    expect(INITIAL_SESSION).toEqual({
      wsId: null,
      view: 'conversation',
      diffStyle: 'split',
      active: true,
    })
  })

  it.each([
    {
      name: 'takes the workspace from the page params',
      message: message({ params: { threadId: 'ws-9' } }),
      expected: { ...INITIAL_SESSION, wsId: 'ws-9' },
    },
    {
      name: 'restores the saved view and layout',
      message: message({
        params: { threadId: 'ws-9' },
        state: { view: 'files', diffStyle: 'unified' },
      }),
      expected: { ...INITIAL_SESSION, wsId: 'ws-9', view: 'files', diffStyle: 'unified' },
    },
    {
      name: 'ignores saved values it does not know',
      message: message({ state: { view: 'nope', diffStyle: 3 } }),
      expected: INITIAL_SESSION,
    },
    {
      name: 'opens the files view on the path of the params',
      message: message({ params: { threadId: 'ws-9', ...revealParams('src/a.ts', 1) } }),
      expected: {
        ...INITIAL_SESSION,
        wsId: 'ws-9',
        view: 'files',
        reveal: { path: 'src/a.ts', nonce: 1 },
      },
    },
  ])('on mount it $name', ({ message: input, expected }) => {
    expect(reduceSession(INITIAL_SESSION, input)).toEqual(expected)
  })

  it.each(['activate', 'deactivate'] as const)(
    'turns an open conversation to each file that is asked for, told by %s',
    (event) => {
      const conversation: ReviewSession = { ...OPEN, view: 'conversation' }
      const again = message({ event, params: { ...revealParams('a.ts', 2) } })

      const asked = reduceSession(conversation, again)

      expect(asked).toMatchObject({ view: 'files', reveal: { path: 'a.ts', nonce: 2 } })
    },
  )

  it.each(['activate', 'deactivate'] as const)(
    'stays where the person went when %s only repeats an old wish',
    (event) => {
      const conversation: ReviewSession = { ...OPEN, view: 'conversation' }
      const repeated = message({ event, params: { ...revealParams('a.ts', 1) } })

      const told = reduceSession(conversation, repeated)

      expect(told).toMatchObject({ view: 'conversation', reveal: OPEN.reveal })
    },
  )

  it.each([
    { event: 'deactivate', active: false },
    { event: 'park', active: false },
    { event: 'activate', active: true },
  ] as const)('on $event the review is active: $active', ({ event, active }) => {
    const parked = { ...OPEN, active: !active }

    expect(reduceSession(parked, message({ event })).active).toBe(active)
  })

  it('keeps the view when activated without a path and ignores destroy', () => {
    const conversation: ReviewSession = { ...OPEN, view: 'conversation' }

    expect(reduceSession(conversation, message({ event: 'activate' })).view).toBe('conversation')
    expect(reduceSession(conversation, message({ event: 'destroy' }))).toBe(conversation)
  })
})
