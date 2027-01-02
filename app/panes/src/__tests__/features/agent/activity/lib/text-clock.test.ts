import { renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { formatClock, formatTimer, useTextClock } from '@/features/agent/activity/lib/text-clock'

afterEach(() => vi.useRealTimers())

function mount(since: string) {
  const el = document.createElement('span')
  const ref = renderHook(() => useTextClock(since)).result.current
  const stop = ref(el)
  return { el, stop: () => stop?.() }
}

describe('formatClock', () => {
  it.each([
    [58, '58s'],
    [102, '1m 42s'],
    [363, '6m 03s'],
    [3900, '1h 05m'],
    [-5, '0s'],
  ])('writes %i seconds as %s', (seconds, written) => {
    expect(formatClock(seconds)).toBe(written)
  })
})

describe('formatTimer', () => {
  it.each([
    [8, '0:08'],
    [102, '1:42'],
    [3905, '1:05:05'],
    [-5, '0:00'],
  ])('writes %i seconds as %s', (seconds, written) => {
    expect(formatTimer(seconds)).toBe(written)
  })
})

describe('text clock', () => {
  it('writes elapsed time into each element without a React render', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-10-01T12:00:05Z'))
    const a = mount('2026-10-01T12:00:00Z')
    const b = mount('2026-10-01T11:59:00Z')
    expect([a.el.textContent, b.el.textContent]).toEqual(['5s', '1m 05s'])
    vi.advanceTimersByTime(2000)
    expect([a.el.textContent, b.el.textContent]).toEqual(['7s', '1m 07s'])
    a.stop()
    vi.advanceTimersByTime(1000)
    expect([a.el.textContent, b.el.textContent]).toEqual(['7s', '1m 08s'])
    b.stop()
  })

  it('stops its interval when the last element unregisters', () => {
    vi.useFakeTimers()
    const clocks = [mount('2026-10-01T12:00:00Z'), mount('2026-10-01T12:00:00Z')]
    expect(vi.getTimerCount()).toBe(1)
    clocks[0]!.stop()
    expect(vi.getTimerCount()).toBe(1)
    clocks[1]!.stop()
    expect(vi.getTimerCount()).toBe(0)
  })

  it('runs no clock without a start time', () => {
    vi.useFakeTimers()
    const el = document.createElement('span')
    const ref = renderHook(() => useTextClock(undefined)).result.current
    expect(ref(el)).toBeUndefined()
    expect(vi.getTimerCount()).toBe(0)
  })
})
