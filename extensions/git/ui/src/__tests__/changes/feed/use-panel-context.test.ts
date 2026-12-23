import { panel } from '@crowbar/pane-sdk'
import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { usePanelContext } from '@/changes/feed/use-panel-context'

vi.mock('@crowbar/pane-sdk', () => ({
  panel: { context: vi.fn(), onContextChange: vi.fn() },
}))

const contextMock = vi.mocked(panel.context)
const onChangeMock = vi.mocked(panel.onContextChange)

beforeEach(() => {
  contextMock.mockReset()
  onChangeMock.mockReset()
})

describe('usePanelContext', () => {
  it('starts from the panel context and follows every change until unmounted', () => {
    const stop = vi.fn()
    let push: (ctx: { threadId?: string; folderId?: string }) => void = () => {}
    contextMock.mockReturnValue({ folderId: 'f1' })
    onChangeMock.mockImplementation((handler) => {
      push = handler
      return stop
    })

    const { result, unmount } = renderHook(() => usePanelContext())
    expect(result.current).toEqual({ folderId: 'f1' })

    act(() => push({ threadId: 't2', folderId: 'f2' }))
    expect(result.current).toEqual({ threadId: 't2', folderId: 'f2' })

    unmount()
    expect(stop).toHaveBeenCalled()
  })

  it('keeps a context that arrived between the first render and the subscription', () => {
    contextMock.mockReturnValueOnce({})
    contextMock.mockReturnValue({ folderId: 'f1' })
    onChangeMock.mockReturnValue(vi.fn())

    const { result } = renderHook(() => usePanelContext())

    expect(result.current).toEqual({ folderId: 'f1' })
  })
})
