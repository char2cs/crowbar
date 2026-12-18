import { request } from '@crowbar/pane-sdk'
import { renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useViewedToggle } from '@/changes/viewed/use-viewed-toggle'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

const MARKS = [{ path: 'a.ts', signature: 'M||1|0' }]

beforeEach(() => {
  requestMock.mockReset()
})

describe('useViewedToggle', () => {
  it.each([
    ['mark', { mark: MARKS }, { 'b.ts': 's', 'a.ts': 'M||1|0' }],
    ['unmark', { clear: ['a.ts'] }, { 'b.ts': 's' }],
  ] as const)(
    '%s shows the change at once and keeps what the server stores',
    async (name, edit, shown) => {
      const replaceViewed = vi.fn()
      requestMock.mockResolvedValue({ stored: true })
      const feed = { viewed: { 'a.ts': 'old', 'b.ts': 's' }, replaceViewed }
      const { result } = renderHook(() => useViewedToggle('f1', feed))

      result.current[name](MARKS)

      expect(replaceViewed).toHaveBeenNthCalledWith(1, shown)
      expect(requestMock).toHaveBeenCalledWith('git.viewed', { workspace: 'f1', ...edit })
      await waitFor(() => expect(replaceViewed).toHaveBeenLastCalledWith({ stored: true }))
    },
  )

  it('puts the marks back when the server refuses', async () => {
    const replaceViewed = vi.fn()
    requestMock.mockRejectedValue(new Error('refused'))
    const feed = { viewed: { 'b.ts': 's' }, replaceViewed }
    const { result } = renderHook(() => useViewedToggle('f1', feed))

    result.current.mark(MARKS)

    await waitFor(() => expect(replaceViewed).toHaveBeenLastCalledWith({ 'b.ts': 's' }))
    expect(replaceViewed).toHaveBeenCalledTimes(2)
  })
})
