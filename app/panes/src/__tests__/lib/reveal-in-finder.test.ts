import { afterEach, describe, expect, it, vi } from 'vitest'

import { revealItemInFinder } from '@/lib/reveal-in-finder'

const TIMEOUT_MS = 3_000

afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('revealItemInFinder', () => {
  it('resolves when the invoke settles before the timeout', async () => {
    const invoke = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
    await expect(revealItemInFinder('/tmp')).resolves.toBeUndefined()
    expect(invoke).toHaveBeenCalledWith('reveal_in_finder', { path: '/tmp' })
  })

  it('propagates a rejection from the invoke unchanged', async () => {
    const invoke = vi.fn().mockRejectedValue(new Error('reveal_in_finder failed'))
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
    await expect(revealItemInFinder('/tmp')).rejects.toThrow('reveal_in_finder failed')
    expect(invoke).toHaveBeenCalledWith('reveal_in_finder', { path: '/tmp' })
  })

  it('rejects with a timeout error when the invoke never settles', async () => {
    vi.useFakeTimers()
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke: vi.fn(() => new Promise(() => {})) })

    const assertion = expect(revealItemInFinder('/tmp')).rejects.toThrow(
      'reveal_in_finder timed out',
    )
    await vi.advanceTimersByTimeAsync(TIMEOUT_MS)
    await assertion
  })

  it('is a no-op outside Tauri', async () => {
    await expect(revealItemInFinder('/tmp')).resolves.toBeUndefined()
  })

  it('posts a shell.reveal frame inside the shell and never invokes Tauri', async () => {
    const post = vi.fn()
    const invoke = vi.fn()
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
    vi.stubGlobal('crowbar', { post, onmessage: null })
    await revealItemInFinder('/tmp/a')
    expect(JSON.parse(post.mock.calls[0][0])).toEqual({
      sdk: 1,
      kind: 'shell.reveal',
      path: '/tmp/a',
    })
    expect(invoke).not.toHaveBeenCalled()
  })
})
