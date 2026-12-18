import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { useLineRequest } from '@/review/scroll/use-line-request'
import type { ReviewThread } from '@/review/thread/model/review-thread'

const THREAD: ReviewThread = {
  id: 't1',
  filePath: 'src/a.ts',
  lineNumber: 9,
  startLine: 9,
  endLine: 9,
  side: 'old',
  messages: [],
  isResolved: false,
}

describe('useLineRequest', () => {
  it('opens the files view on the thread line with a fresh nonce each time', () => {
    const onViewChange = vi.fn()
    const { result } = renderHook(() => useLineRequest(onViewChange))

    act(() => result.current.jumpToLine(THREAD))
    act(() => result.current.jumpToLine(THREAD))

    expect(result.current.lineRequest).toEqual({
      path: 'src/a.ts',
      lineNumber: 9,
      side: 'old',
      nonce: 2,
    })
    expect(onViewChange).toHaveBeenCalledWith('files')
  })

  it('forgets the request when going back to the conversation', () => {
    const onViewChange = vi.fn()
    const { result } = renderHook(() => useLineRequest(onViewChange))
    act(() => result.current.jumpToLine(THREAD))

    act(() => result.current.setView('conversation'))

    expect(result.current.lineRequest).toBeUndefined()
    expect(onViewChange).toHaveBeenLastCalledWith('conversation')
  })
})
