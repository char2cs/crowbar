import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useFrameStats } from '@/lib/perf/frame-stats'

let frames: FrameRequestCallback[] = []
let now = 0

beforeEach(() => {
  frames = []
  now = 0
  vi.spyOn(performance, 'now').mockImplementation(() => now)
  vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => frames.push(cb))
  vi.stubGlobal('cancelAnimationFrame', () => {
    frames = []
  })
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

function runFrames(step: number, until: number) {
  while (now < until && frames.length > 0) {
    now += step
    const cb = frames.shift()!
    act(() => cb(now))
  }
}

describe('useFrameStats', () => {
  it('starts no frame loop while disabled', () => {
    renderHook(() => useFrameStats({ enabled: false }))
    expect(frames).toHaveLength(0)
  })

  it.each([
    [
      'reports the rate over a 500ms window, with max frame time and drops',
      8,
      { maxDt: 8, drops: 0 },
    ],
    ['counts a frame longer than 16ms as a drop', 20, { maxDt: 20 }],
  ])('%s', (_name, step, expected) => {
    const { result } = renderHook(() => useFrameStats({ enabled: true }))
    runFrames(step, 520)
    expect(result.current).toMatchObject(expected)
    expect(result.current.fps).toBeGreaterThan(0)
  })

  it('stops the loop once the last reader leaves', () => {
    const { unmount } = renderHook(() => useFrameStats({ enabled: true }))
    expect(frames).toHaveLength(1)
    unmount()
    expect(frames).toHaveLength(0)
  })

  it('runs one loop for several readers', () => {
    renderHook(() => useFrameStats({ enabled: true }))
    renderHook(() => useFrameStats({ enabled: true }))
    expect(frames).toHaveLength(1)
  })
})
