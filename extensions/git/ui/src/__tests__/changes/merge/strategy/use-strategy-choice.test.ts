import { request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useStrategyChoice } from '@/changes/merge/strategy/use-strategy-choice'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

function mount(stored: 'merge' | 'squash' | 'rebase' = 'merge') {
  const refresh = vi.fn()
  const fail = vi.fn()
  const hook = renderHook(
    ({ current }) => useStrategyChoice({ folderId: 'f1', stored: current, refresh, fail }),
    { initialProps: { current: stored } },
  )
  return { ...hook, refresh, fail }
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('useStrategyChoice', () => {
  it.each(['squash', 'rebase'] as const)(
    'shows %s at once, stores it and refreshes',
    async (strategy) => {
      requestMock.mockResolvedValue(null)
      const { result, refresh } = mount()

      act(() => result.current.choose(strategy))

      expect(result.current.strategy).toBe(strategy)
      expect(requestMock).toHaveBeenCalledWith('git.set-merge-strategy', {
        workspace: 'f1',
        strategy,
      })
      await waitFor(() => expect(refresh).toHaveBeenCalled())
    },
  )

  it('goes back to the stored strategy and reports the failure when storing is refused', async () => {
    const refusal = new Error('refused')
    requestMock.mockRejectedValue(refusal)
    const { result, fail } = mount()

    act(() => result.current.choose('rebase'))

    await waitFor(() => expect(fail).toHaveBeenCalledWith(refusal))
    expect(result.current.strategy).toBe('merge')
  })

  it('follows the stored strategy once it changed elsewhere', () => {
    requestMock.mockResolvedValue(null)
    const { result, rerender } = mount()
    act(() => result.current.choose('squash'))

    rerender({ current: 'rebase' })

    expect(result.current.strategy).toBe('rebase')
  })
})
