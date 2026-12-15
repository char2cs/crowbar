import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useTranscriptScroll } from '@/features/agent/transcript/hooks/use-transcript-scroll'
import { useTranscriptVirtualizer } from '@/features/agent/transcript/hooks/use-transcript-virtualizer'

describe('useTranscriptVirtualizer', () => {
  it('counts the rows it is given and keys them by id', () => {
    const { result } = renderHook(() => {
      const scroll = useTranscriptScroll({ loadingHistory: false, arriving: false })
      return useTranscriptVirtualizer({ rows: ['a', 'b', 'c'], itemOf: () => undefined, scroll })
    })
    expect(result.current.options.count).toBe(3)
    expect(result.current.options.getItemKey(1)).toBe('b')
    expect(result.current.options.getItemKey(9)).toBe(9)
  })
})
