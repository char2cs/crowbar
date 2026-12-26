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
      message: message({ params: { threadId: 'ws-9', ...revealParams('src/a.ts') } }),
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

  it('reveals the path of an activation again each time, even for the same path', () => {
    const once = reduceSession(
      OPEN,
      message({ event: 'activate', params: { ...revealParams('a.ts') } }),
    )
    const twice = reduceSession(
      once,
      message({ event: 'activate', params: { ...revealParams('a.ts') } }),
    )

    expect(once.reveal).toEqual({ path: 'a.ts', nonce: 2 })
    expect(twice.reveal).toEqual({ path: 'a.ts', nonce: 3 })
    expect(twice.view).toBe('files')
  })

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
