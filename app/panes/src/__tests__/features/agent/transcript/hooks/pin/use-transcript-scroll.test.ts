import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useTranscriptScroll } from '@/features/agent/transcript/hooks/pin/use-transcript-scroll'

describe('useTranscriptScroll', () => {
  it('hands out the anchor of the list with observers for the virtualizer', () => {
    const { result } = renderHook(() =>
      useTranscriptScroll({ loadingHistory: false, arriving: false }),
    )
    expect(result.current.anchor.scrollRef.current).toBeNull()
    expect(typeof result.current.observeElementRect).toBe('function')
    expect(typeof result.current.observeOffset).toBe('function')
  })

  it('keeps the same observers across renders', () => {
    const view = renderHook(() => useTranscriptScroll({ loadingHistory: false, arriving: false }))
    const first = view.result.current
    view.rerender()
    expect(view.result.current.observeElementRect).toBe(first.observeElementRect)
    expect(view.result.current.observeOffset).toBe(first.observeOffset)
  })
})
