import { events } from '@crowbar/pane-sdk'
import { act, renderHook } from '@testing-library/react'
import { createRef, type Ref } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getReviewPatch } from '@/review/gitcall/review-window-api'
import type { ReviewCodeViewHandle } from '@/review/code/review-code-view-handle'
import { useReviewPatchWindow } from '@/review/window/use-review-patch-window'

vi.mock('@crowbar/pane-sdk', () => ({ events: { on: vi.fn() } }))
vi.mock('@/review/gitcall/review-window-api', () => ({ getReviewPatch: vi.fn() }))

const patchMock = vi.mocked(getReviewPatch)
const onMock = vi.mocked(events.on)

const PATCH = [
  'diff --git a/a.ts b/a.ts',
  '--- a/a.ts',
  '+++ b/a.ts',
  '@@ -1,2 +1,2 @@',
  ' one',
  '-two',
  '+TWO',
  '',
].join('\n')

const FAKE_ITEM = {
  id: 'a.ts',
  type: 'diff',
  fileDiff: { unifiedLineCount: 5, splitLineCount: 5 },
}

function fakeHandle() {
  const viewer = {
    getScrollTop: () => 0,
    getHeight: () => 50,
    getTopForItem: () => 0,
    render: vi.fn(),
  }
  return {
    getInstance: () => viewer,
    getItem: () => FAKE_ITEM,
    updateItem: vi.fn(),
    scrollTo: vi.fn(),
    getSelectedLines: () => null,
  }
}

function options(commit?: string, surfaceRef?: Ref<ReviewCodeViewHandle>) {
  return {
    scope: { wsId: 'ws-1', commit },
    active: true,
    placeholders: new Map([['a.ts', { unifiedLineCount: 5, splitLineCount: 5 } as never]]),
    paths: ['a.ts'],
    lineCounts: { 'a.ts': 5 },
    viewedPaths: new Set<string>(),
    annotationsByPath: new Map(),
    signature: 'sig',
    items: [] as unknown[],
    surfaceRef,
  }
}

beforeEach(() => {
  patchMock.mockReset()
  patchMock.mockResolvedValue({ patch: PATCH, truncated: false, whole: false })
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useReviewPatchWindow', () => {
  it('loads the patches around the viewport once the viewer is attached', async () => {
    const handle = fakeHandle()
    const { result } = renderHook(() => useReviewPatchWindow(options()))

    act(() => result.current.handleRef(handle as never))
    act(() => result.current.runWindow())

    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalled())
    expect(patchMock).toHaveBeenCalledWith(
      { wsId: 'ws-1', commit: undefined },
      'a.ts',
      20000,
      undefined,
    )
  })

  it('reloads finished patches when git announces a review change on the branch', async () => {
    const handle = fakeHandle()
    const { result } = renderHook(() => useReviewPatchWindow(options()))
    act(() => result.current.handleRef(handle as never))
    act(() => result.current.runWindow())
    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalled())
    patchMock.mockClear()

    const [, announce] = onMock.mock.calls[0]
    act(() => announce({}))

    await vi.waitFor(() => expect(patchMock).toHaveBeenCalledTimes(1))
  })

  it('reloads finished patches when its own branch changes, not another', async () => {
    const handle = fakeHandle()
    const { result } = renderHook(() => useReviewPatchWindow(options()))
    act(() => result.current.handleRef(handle as never))
    act(() => result.current.runWindow())
    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalled())
    patchMock.mockClear()

    const announce = (threadIds: string[]) =>
      act(() =>
        onMock.mock.calls
          .filter(([name]) => name === 'git.status-changed')
          .forEach(([, handler]) => handler({ folderKey: 'k', folderId: 'f', threadIds })),
      )

    announce(['ws-2'])
    expect(patchMock).not.toHaveBeenCalled()
    announce(['ws-1'])

    await vi.waitFor(() => expect(patchMock).toHaveBeenCalledTimes(1))
  })

  it('does not follow review changes while one commit is shown', () => {
    renderHook(() => useReviewPatchWindow(options('abc')))

    expect(onMock).not.toHaveBeenCalled()
  })

  it.each([
    {
      name: 'file',
      reveal: (surface: ReviewCodeViewHandle) => surface.revealFile('a.ts'),
      target: { type: 'item', id: 'a.ts' },
    },
    {
      name: 'thread line',
      reveal: (surface: ReviewCodeViewHandle) => surface.revealLine('a.ts', 2, 'new'),
      target: { type: 'line', lineNumber: 2 },
    },
  ])('lets the parent reveal a $name through the surface handle', async ({ reveal, target }) => {
    const handle = fakeHandle()
    const surfaceRef = createRef<ReviewCodeViewHandle>()
    const { result } = renderHook(() => useReviewPatchWindow(options(undefined, surfaceRef)))
    act(() => result.current.handleRef(handle as never))

    const surface = surfaceRef.current
    expect(surface).not.toBeNull()
    await act(async () => reveal(surface!))

    await vi.waitFor(() => expect(handle.scrollTo).toHaveBeenCalledTimes(1))
    expect(handle.scrollTo.mock.calls[0][0]).toMatchObject(target)
  })

  it('reports files whose patch cannot be loaded', async () => {
    patchMock.mockRejectedValue(new Error('x'))
    const handle = fakeHandle()
    const { result } = renderHook(() => useReviewPatchWindow(options()))
    act(() => result.current.handleRef(handle as never))

    act(() => result.current.runWindow())

    await vi.waitFor(() => expect(result.current.patchStates).toEqual({ 'a.ts': 'failed' }))
  })
})
