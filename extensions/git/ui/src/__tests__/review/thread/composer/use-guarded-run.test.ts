import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { useGuardedRun } from '@/review/thread/composer/use-guarded-run'

function deferred() {
  let resolve: () => void = () => undefined
  const promise = new Promise<void>((done) => {
    resolve = done
  })
  return { promise, resolve }
}

describe('useGuardedRun', () => {
  it('is busy while the task runs and ignores a second run until it settles', async () => {
    const gate = deferred()
    const task = vi.fn(() => gate.promise)
    const { result } = renderHook(() => useGuardedRun())

    let first: Promise<void> = Promise.resolve()
    act(() => {
      first = result.current.run(task)
    })
    expect(result.current.busy).toBe(true)
    await act(() => result.current.run(task))
    expect(task).toHaveBeenCalledTimes(1)

    await act(async () => {
      gate.resolve()
      await first
    })
    expect(result.current.busy).toBe(false)
  })

  it('is idle again after a failing task', async () => {
    const { result } = renderHook(() => useGuardedRun())

    await act(async () => {
      await result.current.run(() => Promise.reject(new Error('nope'))).catch(() => undefined)
    })

    expect(result.current.busy).toBe(false)
  })
})
