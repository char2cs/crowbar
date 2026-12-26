import { afterEach, describe, expect, it, vi } from 'vitest'

import { revealItemInFinder } from '@/lib/native/reveal-in-finder'

const TIMEOUT_MS = 3_000
const NEVER_SETTLES = new Promise(() => {})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

const INVOKED = [['reveal_in_finder', { path: '/tmp/a' }]]
const SHELL_FRAMES = [{ sdk: 1, kind: 'shell.reveal', path: '/tmp/a' }]

function settle(): Promise<unknown> {
  return revealItemInFinder('/tmp/a').then(
    () => undefined,
    (error: unknown) => error,
  )
}

describe('revealItemInFinder', () => {
  it.each([
    {
      name: 'resolves when the invoke settles before the timeout',
      invoke: vi.fn().mockResolvedValue(undefined),
      outcome: undefined,
    },
    {
      name: 'propagates a rejection from the invoke unchanged',
      invoke: vi.fn().mockRejectedValue(new Error('reveal_in_finder failed')),
      outcome: new Error('reveal_in_finder failed'),
    },
  ])('$name', async ({ invoke, outcome }) => {
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke })

    expect(await settle()).toEqual(outcome)
    expect(invoke.mock.calls).toEqual(INVOKED)
  })

  it('rejects with a timeout error when the invoke never settles', async () => {
    const invoke = vi.fn(() => NEVER_SETTLES)
    vi.useFakeTimers()
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke })

    const settled = settle()
    await vi.advanceTimersByTimeAsync(TIMEOUT_MS)

    expect(await settled).toEqual(new Error('reveal_in_finder timed out'))
    expect(invoke.mock.calls).toEqual(INVOKED)
  })

  it('is a no-op outside Tauri', async () => {
    expect(await settle()).toBeUndefined()
  })

  it('posts a shell.reveal frame inside the shell and never invokes Tauri', async () => {
    const post = vi.fn()
    const invoke = vi.fn()
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
    vi.stubGlobal('crowbar', { post, onmessage: null })

    expect(await settle()).toBeUndefined()
    expect(invoke).not.toHaveBeenCalled()
    expect(post.mock.calls.map(([frame]) => JSON.parse(frame))).toEqual(SHELL_FRAMES)
  })
})
