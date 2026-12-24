import { request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useMergeCard } from '@/changes/merge/card/use-merge-card'
import type { MergeBox } from '@/changes/merge/card/merge-box'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

const BOX: MergeBox = {
  parent: 'main',
  merged: false,
  strategy: 'merge',
  blocked: null,
  uncommitted: ['a.ts', 'b.ts'],
  work: 'idle',
  working: null,
  error: null,
}

function mount(overrides: Partial<MergeBox> = {}) {
  const refresh = vi.fn()
  const hook = renderHook(() =>
    useMergeCard({ folderId: 'f1', box: { ...BOX, ...overrides }, refresh }),
  )
  return { ...hook, refresh }
}

beforeEach(() => {
  requestMock.mockReset()
  requestMock.mockResolvedValue(null)
})

describe('useMergeCard', () => {
  it('commits the ticked files with the message, then starts a fresh draft', async () => {
    const { result, refresh } = mount()
    act(() => {
      result.current.setMessage('  fix  ')
      result.current.togglePath('b.ts')
    })

    act(() => result.current.commit())

    expect(requestMock).toHaveBeenCalledWith('git.commit', {
      workspace: 'f1',
      message: 'fix',
      paths: ['a.ts'],
      skipped: ['b.ts'],
    })
    await waitFor(() => expect(refresh).toHaveBeenCalled())
    expect(result.current.message).toBe('')
    expect(result.current.paths).toEqual(['a.ts', 'b.ts'])
  })

  it('keeps the message and the ticks of a commit that failed', async () => {
    requestMock.mockRejectedValue(new Error('hook refused'))
    const { result, refresh } = mount()
    act(() => {
      result.current.setMessage('fix')
      result.current.togglePath('b.ts')
    })

    act(() => result.current.commit())

    await waitFor(() => expect(refresh).toHaveBeenCalled())
    expect(result.current.message).toBe('fix')
    expect(result.current.paths).toEqual(['a.ts'])
  })

  it.each([
    ['no message', { work: 'idle' as const }, '   '],
    ['a commit already running', { work: 'committing' as const }, 'fix'],
    ['nothing to commit', { uncommitted: [] }, 'fix'],
  ])('does not commit with %s', (_name, overrides, message) => {
    const { result } = mount(overrides)
    act(() => result.current.setMessage(message))
    act(() => result.current.commit())
    expect(requestMock).not.toHaveBeenCalled()
  })

  it.each([
    [false, []],
    [true, [{ text: 'Conflicts with main — resolve them first.', tone: 'muted' }]],
  ])('merges, and with conflicts pending %s notes %j', async (conflictsPending, notes) => {
    requestMock.mockResolvedValue({ conflictsPending })
    const { result, refresh } = mount()

    act(() => result.current.merge())
    expect(result.current.box.work).toBe('merging')

    await waitFor(() => expect(refresh).toHaveBeenCalled())
    expect(requestMock).toHaveBeenCalledWith('git.merge', { workspace: 'f1' })
    expect(result.current.box.work).toBe('idle')
    expect(result.current.notes).toEqual(notes)
  })

  it('shows a refused merge as an error note', async () => {
    requestMock.mockRejectedValue(new Error('parent is locked'))
    const { result } = mount()

    act(() => result.current.merge())

    await waitFor(() =>
      expect(result.current.notes).toEqual([{ text: 'parent is locked', tone: 'negative' }]),
    )
  })

  it('shows the chosen strategy at once and stores it', async () => {
    const { result, refresh } = mount()

    act(() => result.current.chooseStrategy('squash'))

    expect(result.current.box.strategy).toBe('squash')
    expect(requestMock).toHaveBeenCalledWith('git.set-merge-strategy', {
      workspace: 'f1',
      strategy: 'squash',
    })
    await waitFor(() => expect(refresh).toHaveBeenCalled())
  })

  it('goes back to the stored strategy when storing it fails', async () => {
    requestMock.mockRejectedValue(new Error('refused'))
    const { result } = mount()

    act(() => result.current.chooseStrategy('rebase'))

    await waitFor(() => expect(result.current.box.strategy).toBe('merge'))
    expect(result.current.notes).toEqual([{ text: 'refused', tone: 'negative' }])
  })
})
