import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useViewedMarks } from '@/viewed/feed/use-viewed-marks'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)
const onMock = vi.mocked(events.on)

const A = { path: 'a.ts', signature: 'M||3|1' }
const B = { path: 'b.ts', signature: 'M||1|0' }

function page(marks: Record<string, string>, next: string | null = null) {
  return { workspace: 'owner', marks, next }
}

function announce(payload: object) {
  act(() =>
    onMock.mock.calls
      .filter(([name]) => name === 'git.review-changed')
      .forEach(([, handler]) => handler(payload)),
  )
}

function follow() {
  const { result } = renderHook(() => useViewedMarks('w'))
  return { result, shown: () => Object.fromEntries(result.current.marks) }
}

async function loaded(marks: Record<string, string>) {
  requestMock.mockResolvedValueOnce(page(marks))
  const view = follow()
  await waitFor(() => expect(view.shown()).toEqual(marks))
  await act(async () => undefined)
  return view
}

beforeEach(() => {
  requestMock.mockReset()
  requestMock.mockResolvedValue(null)
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useViewedMarks', () => {
  it('reads the marks again when the computer is back', async () => {
    requestMock.mockRejectedValueOnce(new Error('offline'))
    const { result, shown } = follow()
    await waitFor(() => expect(result.current.failed).toBe(true))

    requestMock.mockResolvedValueOnce(page({ 'a.ts': 'a' }))
    act(() => onMock.mock.calls.find(([name]) => name === 'computer.back')?.[1](null))

    await waitFor(() => expect(shown()).toEqual({ 'a.ts': 'a' }))
    expect(result.current.failed).toBe(false)
  })

  it('reads all marks, page by page', async () => {
    requestMock.mockResolvedValueOnce(page({ 'a.ts': 'a' }, 'b.ts'))
    requestMock.mockResolvedValueOnce(page({ 'b.ts': 'b' }))

    const { shown } = follow()

    await waitFor(() => expect(shown()).toEqual({ 'a.ts': 'a', 'b.ts': 'b' }))
    expect(requestMock.mock.calls).toEqual([
      ['git.viewed', { workspace: 'w' }],
      ['git.viewed', { workspace: 'w', from: 'b.ts' }],
    ])
  })

  it.each([
    {
      name: 'marking',
      viewed: true,
      expected: { 'a.ts': A.signature, 'b.ts': B.signature },
      sent: { mark: [A, B] },
    },
    { name: 'clearing', viewed: false, expected: {}, sent: { clear: ['a.ts', 'b.ts'] } },
  ])('shows $name at once and sends only the change', async ({ viewed, expected, sent }) => {
    const { result, shown } = await loaded({ 'a.ts': 'old' })

    act(() => result.current.change({ marks: [A, B], viewed }))

    expect(shown()).toEqual(expected)
    expect(requestMock).toHaveBeenLastCalledWith('git.viewed', { workspace: 'w', ...sent })
  })

  it('follows changes made elsewhere on the same branch only', async () => {
    const { shown } = await loaded({ 'b.ts': 'b' })

    announce({ workspace: 'other', cleared: ['b.ts'] })
    expect(shown()).toEqual({ 'b.ts': 'b' })
    announce({ workspace: 'owner', marked: { 'a.ts': 'a' }, cleared: ['b.ts'] })

    expect(shown()).toEqual({ 'a.ts': 'a' })
    expect(requestMock).toHaveBeenCalledTimes(1)
  })

  it('says when the marks could not be read, and reads them on request', async () => {
    requestMock.mockRejectedValueOnce(new Error('git'))
    const { result, shown } = follow()
    await waitFor(() => expect(result.current.failed).toBe(true))

    requestMock.mockResolvedValueOnce(page({ 'a.ts': 'a' }))
    act(() => result.current.refresh())

    await waitFor(() => expect(result.current.failed).toBe(false))
    expect(shown()).toEqual({ 'a.ts': 'a' })
  })
})
