import { request } from '@crowbar/pane-sdk'
import { renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { DiscardRisk } from '@/discard/risk/discard-risk'
import { useDiscardRisk } from '@/discard/use-discard-risk'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

const risk: DiscardRisk = {
  label: 'Fix',
  branch: 'feat/x',
  defaultBranch: false,
  uncommittedFiles: 1,
  unmergedCommits: 0,
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('useDiscardRisk', () => {
  it('loads the counts for the folder and the branch choice', async () => {
    requestMock.mockResolvedValue(risk)

    const { result } = renderHook(() => useDiscardRisk({ folder: 'f', dropBranch: true }))
    expect(result.current).toEqual({ status: 'loading' })

    await waitFor(() => expect(result.current).toEqual({ status: 'ready', risk }))
    expect(requestMock).toHaveBeenCalledWith('git.work-at-risk', { folder: 'f', dropBranch: true })
  })

  it.each([
    ['a refusal', () => requestMock.mockRejectedValue(new Error('denied'))],
    ['a malformed answer', () => requestMock.mockResolvedValue({ label: 'Fix' })],
  ])('reports %s as failed', async (_name, arrange) => {
    arrange()

    const { result } = renderHook(() => useDiscardRisk({ folder: 'f', dropBranch: false }))

    await waitFor(() => expect(result.current).toEqual({ status: 'failed' }))
  })

  it('ignores an answer that lands after the choice changed', async () => {
    let resolveStale: (value: DiscardRisk) => void = () => undefined
    const stale = new Promise<DiscardRisk>((resolve) => {
      resolveStale = resolve
    })
    requestMock.mockReturnValueOnce(stale)
    requestMock.mockResolvedValueOnce({ ...risk, unmergedCommits: 4 })

    const { result, rerender } = renderHook(
      ({ dropBranch }) => useDiscardRisk({ folder: 'f', dropBranch }),
      { initialProps: { dropBranch: false } },
    )
    rerender({ dropBranch: true })
    await waitFor(() => expect(result.current.status).toBe('ready'))
    resolveStale(risk)
    await stale

    expect(result.current).toEqual({ status: 'ready', risk: { ...risk, unmergedCommits: 4 } })
  })
})
