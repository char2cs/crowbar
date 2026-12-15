import { modal, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoRisk } from '@/removerepo/repo-risk'
import { useRemoveRepo } from '@/removerepo/use-remove-repo'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), modal: { close: vi.fn() } }))

const requestMock = vi.mocked(request)
const closeMock = vi.mocked(modal.close)

function risk(uncommittedFiles: number, unmergedCommits: number): RepoRisk {
  return { uncommittedFiles, unmergedCommits }
}

function serve(label: unknown, count: RepoRisk | Error): void {
  requestMock.mockImplementation(async (action) => {
    if (action === 'git.folder-label') return label
    if (count instanceof Error) throw count
    return count
  })
}

beforeEach(() => {
  requestMock.mockReset()
  closeMock.mockReset()
})

describe('useRemoveRepo', () => {
  it('reads the repository label on mount without counting the work at risk', async () => {
    serve('billing', risk(0, 0))

    const { result } = renderHook(() => useRemoveRepo('f'))

    await waitFor(() => expect(result.current.label).toBe('billing'))
    expect(result.current.step).toBe('confirm')
    expect(requestMock).toHaveBeenCalledTimes(1)
    expect(requestMock).toHaveBeenCalledWith('git.folder-label', { folder: 'f' })
  })

  it.each([
    [0, 0, 'clear'],
    [1, 0, 'risk'],
    [0, 2, 'risk'],
  ])('with %i files and %i commits the confirm ends %s', async (files, commits, outcome) => {
    serve('billing', risk(files, commits))
    const { result } = renderHook(() => useRemoveRepo('f'))

    await act(() => result.current.confirm())

    if (outcome === 'clear') {
      expect(closeMock).toHaveBeenCalledWith({ value: {} })
      return
    }
    expect(closeMock).not.toHaveBeenCalled()
    expect(result.current.step).toBe('risk')
  })

  it('fails the step when the label cannot be read', async () => {
    serve(7, risk(0, 0))

    const { result } = renderHook(() => useRemoveRepo('f'))

    await waitFor(() => expect(result.current.step).toBe('failed'))
    expect(result.current.label).toBeUndefined()
  })

  it('fails the step when the count is refused', async () => {
    serve('billing', new Error('denied'))
    const { result } = renderHook(() => useRemoveRepo('f'))

    await act(() => result.current.confirm())

    expect(result.current.step).toBe('failed')
    expect(closeMock).not.toHaveBeenCalled()
  })

  it('closes Delete anyway with discard consent and keep resume consent', () => {
    serve('billing', risk(1, 0))
    const { result } = renderHook(() => useRemoveRepo('f'))

    act(() => result.current.deleteAnyway())

    expect(closeMock).toHaveBeenCalledWith({
      value: {},
      consent: 'discard-work-at-risk',
      'resume-consent': 'keep-work-at-risk',
    })
  })
})
