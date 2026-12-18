import { renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const marks = vi.hoisted(() => ({ markStart: vi.fn(() => () => {}), markEnd: vi.fn() }))
vi.mock('@/lib/perf/instrumentation', () => marks)

const { useChatOpenMark } = await import('@/features/agent/chat/state/use-chat-open-mark')

beforeEach(() => vi.useFakeTimers())
afterEach(() => {
  vi.useRealTimers()
  vi.clearAllMocks()
})

describe('useChatOpenMark', () => {
  it('starts the open measurement as the chat mounts', () => {
    renderHook(() => useChatOpenMark(undefined))
    expect(marks.markStart).toHaveBeenCalledWith('chat.open')
  })

  it.each([undefined, 'connecting'])('keeps measuring while the feed is %s', (status) => {
    renderHook(() => useChatOpenMark(status))
    vi.advanceTimersByTime(100)
    expect(marks.markEnd).not.toHaveBeenCalled()
  })

  it.each(['ready', 'error'])('ends the measurement a frame after the feed is %s', (status) => {
    renderHook(() => useChatOpenMark(status))
    vi.advanceTimersByTime(100)
    expect(marks.markEnd).toHaveBeenCalledWith('chat.open')
  })

  it('drops the pending frame when the chat goes before it paints', () => {
    const { unmount } = renderHook(() => useChatOpenMark('ready'))
    unmount()
    vi.advanceTimersByTime(100)
    expect(marks.markEnd).not.toHaveBeenCalled()
  })
})
