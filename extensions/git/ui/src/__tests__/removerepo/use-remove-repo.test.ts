import { events, modal, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoRisk } from '@/removerepo/repo-risk'
import { useRemoveRepo } from '@/removerepo/use-remove-repo'

vi.mock('@crowbar/pane-sdk', () => ({
  request: vi.fn(),
  modal: { close: vi.fn() },
  events: { on: vi.fn() },
}))

const requestMock = vi.mocked(request)
const closeMock = vi.mocked(modal.close)

function risk(uncommittedFiles: number, unmergedCommits: number): RepoRisk {
  return { uncommittedFiles, unmergedCommits, branches: [], threads: 0 }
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
  vi.mocked(events.on).mockReturnValue(() => {})
})

describe('useRemoveRepo', () => {
  it('reads the repository label on mount without counting the work at risk', async () => {
    serve('billing', risk(0, 0))

    const { result } = renderHook(() => useRemoveRepo())

    await waitFor(() => expect(result.current.label).toBe('billing'))
    expect(result.current.step).toBe('confirm')
    expect(requestMock).toHaveBeenCalledTimes(1)
    expect(requestMock).toHaveBeenCalledWith('git.folder-label', {})
  })

  it.each([
    [0, 0, 'clear'],
    [1, 0, 'risk'],
    [0, 2, 'risk'],
  ])('with %i files and %i commits the confirm ends %s', async (files, commits, outcome) => {
    serve('billing', risk(files, commits))
    const { result } = renderHook(() => useRemoveRepo())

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

    const { result } = renderHook(() => useRemoveRepo())

    await waitFor(() => expect(result.current.step).toBe('failed'))
    expect(result.current.label).toBeUndefined()
  })

  it.each([
    ['its name could not be read', 7, 'confirm'],
    ['its work could not be counted', 'billing', 'confirm'],
  ])('when %s, reads the name again once the computer is back', async (_name, label, step) => {
    let back = () => {}
    vi.mocked(events.on).mockImplementation((_event, handler) => {
      back = () => handler(null)
      return () => {}
    })
    serve(label, new Error('down'))
    const { result } = renderHook(() => useRemoveRepo())
    await waitFor(() => expect(requestMock).toHaveBeenCalled())
    await act(() => result.current.confirm())
    expect(result.current.step).toBe('failed')

    serve('billing', risk(1, 0))
    await act(async () => back())
    await waitFor(() => expect(result.current.label).toBe('billing'))
    expect(result.current.step).toBe(step)
  })

  it('keeps showing the work at risk when the computer comes back', async () => {
    let back = () => {}
    vi.mocked(events.on).mockImplementation((_event, handler) => {
      back = () => handler(null)
      return () => {}
    })
    serve('billing', risk(1, 0))
    const { result } = renderHook(() => useRemoveRepo())
    await act(() => result.current.confirm())

    await act(async () => back())
    expect(result.current.step).toBe('risk')
  })

  it('fails the step when the count is refused', async () => {
    serve('billing', new Error('denied'))
    const { result } = renderHook(() => useRemoveRepo())

    await act(() => result.current.confirm())

    expect(result.current.step).toBe('failed')
    expect(closeMock).not.toHaveBeenCalled()
  })

  it('closes Delete anyway with discard consent and keep resume consent', () => {
    serve('billing', risk(1, 0))
    const { result } = renderHook(() => useRemoveRepo())

    act(() => result.current.deleteAnyway())

    expect(closeMock).toHaveBeenCalledWith({
      value: {},
      consent: 'discard-work-at-risk',
      'resume-consent': 'keep-work-at-risk',
    })
  })
})
