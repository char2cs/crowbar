import { request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { useMergeCard } from '@/changes/merge/card/use-merge-card'
import type { MergeBox } from '@/changes/merge/card/merge-box'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: () => () => {} } }))

const requestMock = vi.mocked(request)

const FILES = [listed('a.ts'), listed('b.ts')]

function serve(answer: () => Promise<unknown>, page: object = { files: FILES, next: null }) {
  requestMock.mockImplementation((action) =>
    action === 'git.diff' ? Promise.resolve(page) : answer(),
  )
}

function refuse(reason: string) {
  serve(() => Promise.reject(new Error(reason)))
}

const BOX: MergeBox = {
  parent: 'main',
  merged: false,
  strategy: 'merge',
  blocked: null,
  uncommitted: 2,
  work: 'idle',
  working: null,
  error: null,
}

async function mount(overrides: Partial<MergeBox> = {}) {
  const refresh = vi.fn()
  const hook = renderHook(() =>
    useMergeCard({ folderId: 'f1', box: { ...BOX, ...overrides }, refresh }),
  )
  await act(async () => undefined)
  return { ...hook, refresh }
}

beforeEach(() => {
  requestMock.mockReset()
  serve(async () => null)
})

describe('useMergeCard', () => {
  it('commits the ticked files with the message, then starts a fresh draft', async () => {
    const { result, refresh } = await mount()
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
    expect(result.current.ticked).toBe(2)
  })

  it('keeps the message and the ticks of a commit that failed', async () => {
    refuse('hook refused')
    const { result, refresh } = await mount()
    act(() => {
      result.current.setMessage('fix')
      result.current.togglePath('b.ts')
    })

    act(() => result.current.commit())

    await waitFor(() => expect(refresh).toHaveBeenCalled())
    expect(result.current.message).toBe('fix')
    expect(result.current.ticked).toBe(1)
  })

  it.each([
    ['no message', { work: 'idle' as const }, '   '],
    ['a commit already running', { work: 'committing' as const }, 'fix'],
    ['nothing to commit', { uncommitted: 0 }, 'fix'],
  ])('does not commit with %s', async (_name, overrides, message) => {
    const { result } = await mount(overrides)
    act(() => result.current.setMessage(message))
    act(() => result.current.commit())
    expect(requestMock).not.toHaveBeenCalledWith('git.commit', expect.anything())
  })

  it('does not commit before all uncommitted files are known', async () => {
    const more = { files: FILES, next: { path: 'c.ts', untracked: false } }
    requestMock.mockResolvedValueOnce(more).mockReturnValue(new Promise(() => undefined))
    const { result } = await mount()
    expect(result.current.uncommitted.files).toHaveLength(2)
    expect(result.current.ticked).toBeNull()

    act(() => result.current.setMessage('fix'))
    act(() => result.current.commit())

    expect(requestMock).not.toHaveBeenCalledWith('git.commit', expect.anything())
  })

  it.each([false, true])(
    'merges, and with conflicts pending %s notes nothing',
    async (conflictsPending) => {
      serve(async () => ({ conflictsPending }))
      const { result, refresh } = await mount()

      act(() => result.current.merge())
      expect(result.current.box.work).toBe('merging')

      await waitFor(() => expect(refresh).toHaveBeenCalled())
      expect(requestMock).toHaveBeenCalledWith('git.merge', { workspace: 'f1' })
      expect(result.current.box.work).toBe('idle')
      expect(result.current.notes).toEqual([])
    },
  )

  it('shows a refused merge as an error note', async () => {
    refuse('parent is locked')
    const { result } = await mount()

    act(() => result.current.merge())

    await waitFor(() =>
      expect(result.current.notes).toEqual([{ text: 'parent is locked', tone: 'negative' }]),
    )
  })

  it('shows the chosen strategy at once and stores it', async () => {
    const { result, refresh } = await mount()

    act(() => result.current.chooseStrategy('squash'))

    expect(result.current.box.strategy).toBe('squash')
    expect(requestMock).toHaveBeenCalledWith('git.set-merge-strategy', {
      workspace: 'f1',
      strategy: 'squash',
    })
    await waitFor(() => expect(refresh).toHaveBeenCalled())
  })

  it('goes back to the stored strategy when storing it fails', async () => {
    refuse('refused')
    const { result } = await mount()

    act(() => result.current.chooseStrategy('rebase'))

    await waitFor(() => expect(result.current.box.strategy).toBe('merge'))
    expect(result.current.notes).toEqual([{ text: 'refused', tone: 'negative' }])
  })
})
