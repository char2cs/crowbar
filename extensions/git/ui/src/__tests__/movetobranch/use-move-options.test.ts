import { request } from '@crowbar/pane-sdk'
import { renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useMoveOptions } from '@/movetobranch/use-move-options'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)
const options = { inRepository: true, repositories: [], changedFiles: 2 }

beforeEach(() => {
  requestMock.mockReset()
})

describe('useMoveOptions', () => {
  it('reads the options of the thread once', async () => {
    requestMock.mockResolvedValue(options)

    const { result } = renderHook(() => useMoveOptions())

    expect(result.current).toEqual({ status: 'loading' })
    await waitFor(() => expect(result.current).toEqual({ status: 'ready', options }))
    expect(requestMock).toHaveBeenCalledExactlyOnceWith('git.move-to-branch-options', {})
  })

  it.each([
    ['a refused read', () => Promise.reject(new Error('denied'))],
    ['an answer it cannot read', () => Promise.resolve({ inRepository: true })],
  ])('fails on %s', async (_, answer) => {
    requestMock.mockImplementation(answer)

    const { result } = renderHook(() => useMoveOptions())

    await waitFor(() => expect(result.current).toEqual({ status: 'failed' }))
  })
})
