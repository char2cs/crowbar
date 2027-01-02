import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useOlderTurns } from '@/features/agent/hooks/use-older-turns'
import { loadOlder } from '@/features/agent/stores/feed/chat-feed'
import { chatStore } from '@/features/agent/stores/chat-store'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'

vi.mock('@/features/agent/stores/feed/chat-feed', () => ({ loadOlder: vi.fn() }))

const scroller = (scrollTop: number, scrollHeight = 4000) => {
  const el = document.createElement('div')
  Object.defineProperty(el, 'clientHeight', { value: 400 })
  Object.defineProperty(el, 'scrollHeight', { value: scrollHeight })
  el.scrollTop = scrollTop
  return { current: el }
}
const holding = (from: number) =>
  chatStore.setState({ feeds: { 'chat-1': { ...emptyFeed(), status: 'live', from, seq: 50 } } })

beforeEach(() => {
  vi.mocked(loadOlder).mockClear()
  vi.stubGlobal('onscrollend', null)
  holding(40)
})

describe('useOlderTurns', () => {
  it.each([
    ['when mounted at the bottom of a feed that can scroll', 40, 3600],
    ['when the feed holds the chat from its start', 0, 0],
  ])('loads nothing %s', (_name, from, scrollTop) => {
    holding(from)
    renderHook(() => useOlderTurns('chat-1', scroller(scrollTop), () => {}))
    expect(loadOlder).not.toHaveBeenCalled()
  })

  it('loads when the view comes to rest near the first loaded row, never mid-gesture', () => {
    const ref = scroller(5000)
    renderHook(() => useOlderTurns('chat-1', ref, () => {}))
    ref.current.scrollTop = 700
    ref.current.dispatchEvent(new Event('scroll'))
    expect(loadOlder).not.toHaveBeenCalled()
    ref.current.dispatchEvent(new Event('scrollend'))
    expect(loadOlder).toHaveBeenCalledTimes(1)
    expect(loadOlder).toHaveBeenCalledWith('chat-1')
  })

  it('still loads where the browser never tells that scrolling ended', () => {
    Reflect.deleteProperty(window, 'onscrollend')
    const ref = scroller(700)
    renderHook(() => useOlderTurns('chat-1', ref, () => {}))
    ref.current.dispatchEvent(new Event('scroll'))
    expect(loadOlder).toHaveBeenCalledTimes(1)
  })

  it('goes on loading while a page that landed leaves the reader near the top', () => {
    const ref = scroller(100)
    const { rerender } = renderHook(() => useOlderTurns('chat-1', ref, () => {}))
    expect(loadOlder).not.toHaveBeenCalled()
    holding(20)
    rerender()
    expect(loadOlder).toHaveBeenCalledTimes(1)
  })

  it('loads at mount while the loaded rows cannot fill the view', () => {
    const el = scroller(0, 300)
    renderHook(() => useOlderTurns('chat-1', el, () => {}))
    expect(loadOlder).toHaveBeenCalledTimes(1)
  })

  it('keeps the reader in place when older rows land above them', () => {
    const keepPlace = vi.fn()
    const { rerender } = renderHook(() => useOlderTurns('chat-1', scroller(5000), keepPlace))
    keepPlace.mockClear()
    holding(10)
    rerender()
    expect(keepPlace).toHaveBeenCalledTimes(1)
  })
})
