import { afterEach, describe, expect, it, vi } from 'vitest'

import { revealItemInFinder } from '@/lib/reveal-in-finder'

const TIMEOUT_MS = 3_000
const NEVER_SETTLES = new Promise(() => {})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('revealItemInFinder', () => {
  it.each([
    {
      name: 'resolves when the invoke settles before the timeout',
      invoke: vi.fn().mockResolvedValue(undefined),
      shell: false,
      fakeTimers: false,
      outcome: undefined,
      invoked: true,
    },
    {
      name: 'propagates a rejection from the invoke unchanged',
      invoke: vi.fn().mockRejectedValue(new Error('reveal_in_finder failed')),
      shell: false,
      fakeTimers: false,
      outcome: new Error('reveal_in_finder failed'),
      invoked: true,
    },
    {
      name: 'rejects with a timeout error when the invoke never settles',
      invoke: vi.fn(() => NEVER_SETTLES),
      shell: false,
      fakeTimers: true,
      outcome: new Error('reveal_in_finder timed out'),
      invoked: true,
    },
    {
      name: 'is a no-op outside Tauri',
      invoke: null,
      shell: false,
      fakeTimers: false,
      outcome: undefined,
      invoked: false,
    },
    {
      name: 'posts a shell.reveal frame inside the shell and never invokes Tauri',
      invoke: vi.fn(),
      shell: true,
      fakeTimers: false,
      outcome: undefined,
      invoked: false,
    },
  ])('$name', async ({ invoke, shell, fakeTimers, outcome, invoked }) => {
    const post = vi.fn()
    if (fakeTimers) vi.useFakeTimers()
    if (invoke) vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
    if (shell) vi.stubGlobal('crowbar', { post, onmessage: null })

    const settled = revealItemInFinder('/tmp/a').then(
      () => undefined,
      (error: unknown) => error,
    )
    if (fakeTimers) await vi.advanceTimersByTimeAsync(TIMEOUT_MS)

    expect(await settled).toEqual(outcome)
    expect(invoke?.mock.calls.length ?? 0).toBe(invoked ? 1 : 0)
    if (invoked) expect(invoke).toHaveBeenCalledWith('reveal_in_finder', { path: '/tmp/a' })
    expect(post.mock.calls.map(([frame]) => JSON.parse(frame))).toEqual(
      shell ? [{ sdk: 1, kind: 'shell.reveal', path: '/tmp/a' }] : [],
    )
  })
})
