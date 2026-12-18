import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { useMergeRun } from '@/changes/merge/run/use-merge-run'

function deferred() {
  let resolve: () => void = () => {}
  const promise = new Promise<void>((done) => {
    resolve = done
  })
  return { promise, resolve }
}

describe('useMergeRun', () => {
  it('shows the work while it runs, then refreshes', async () => {
    const refresh = vi.fn()
    const { result } = renderHook(() => useMergeRun(refresh))
    const work = deferred()

    let done: Promise<void> = Promise.resolve()
    act(() => {
      done = result.current.run('merging', work.promise)
    })
    expect(result.current.running).toBe('merging')

    await act(async () => {
      work.resolve()
      await done
    })
    expect(result.current.running).toBeNull()
    expect(refresh).toHaveBeenCalledTimes(1)
  })

  it.each([
    ['an error', new Error('refused'), 'refused'],
    ['a text', 'plain', 'plain'],
  ])('keeps the failure of %s and still refreshes', async (_name, thrown, text) => {
    const refresh = vi.fn()
    const { result } = renderHook(() => useMergeRun(refresh))

    await act(() => result.current.run('committing', Promise.reject(thrown)))

    expect(result.current.failure).toBe(text)
    expect(result.current.running).toBeNull()
    expect(refresh).toHaveBeenCalledTimes(1)
  })

  it('forgets an earlier failure when the next work starts', async () => {
    const { result } = renderHook(() => useMergeRun(vi.fn()))
    await act(() => result.current.run('merging', Promise.reject(new Error('first'))))
    await act(() => result.current.run('merging', Promise.resolve()))
    expect(result.current.failure).toBeNull()
  })

  it('notes conflicts until they are cleared', () => {
    const { result } = renderHook(() => useMergeRun(vi.fn()))
    act(() => result.current.noteConflicts())
    expect(result.current.conflicts).toBe(true)
    act(() => result.current.clearConflicts())
    expect(result.current.conflicts).toBe(false)
  })
})
