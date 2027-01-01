import { events } from '@crowbar/pane-sdk'
import { act, renderHook } from '@testing-library/react'
import { createRef } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { FakeViewer, ITEM_HEIGHT } from '@/__tests__/__fixtures__/fake-viewer'
import { listed } from '@/__tests__/__fixtures__/listed'
import type { ReviewCodeViewHandle } from '@/review/code/review-code-view-handle'
import { PieceList } from '@/review/piece/piece-list'
import { piecesOf } from '@/review/piece/pieces-of'
import { ScrollMemory } from '@/review/scroll/scroll-memory'
import { loadPiece } from '@/review/window/load/load-piece'
import { useReviewPatchWindow } from '@/review/window/use-review-patch-window'

vi.mock('@crowbar/pane-sdk', () => ({ events: { on: vi.fn() } }))
vi.mock('@/review/window/load/load-piece', () => ({ loadPiece: vi.fn() }))

const loadMock = vi.mocked(loadPiece)
const onMock = vi.mocked(events.on)

const TEXT = 'diff --git a/a b/a\n--- a/a\n+++ b/a\n@@ -1,2 +1,2 @@\n one\n-two\n+TWO\n'

const FILES = [listed('a.ts'), listed('b.ts')]

const LIST = new PieceList(FILES.flatMap((file) => piecesOf({ file, viewed: false })))

async function setup({ commit, scrollMemory = new ScrollMemory() }: SetupOptions = {}) {
  const viewer = new FakeViewer()
  const surfaceRef = createRef<ReviewCodeViewHandle>()
  const options = {
    scope: { wsId: 'ws-1', commit },
    active: true,
    list: LIST,
    complete: true,
    annotationsByPath: new Map(),
    scrollMemory,
    surfaceRef,
    onMeasured: vi.fn(),
  }
  const hook = renderHook(() => {
    const patchWindow = useReviewPatchWindow(options)
    patchWindow.handleRef(viewer.handle() as never)
    return patchWindow
  })
  await act(async () => undefined)
  return { viewer, surfaceRef, hook }
}

interface SetupOptions {
  commit?: string
  scrollMemory?: ScrollMemory
}

function announce(threadIds: string[]) {
  const heard = onMock.mock.calls.filter(([name]) => name === 'git.status-changed')
  return act(async () => heard.forEach(([, handler]) => handler({ folderId: 'f', threadIds })))
}

beforeEach(() => {
  loadMock.mockReset()
  loadMock.mockResolvedValue({ text: TEXT, whole: false })
  onMock.mockReset()
  onMock.mockReturnValue(vi.fn())
})

describe('useReviewPatchWindow', () => {
  it('gives the files to the viewer and loads the diffs on screen', async () => {
    const { viewer } = await setup()
    expect(viewer.ids()).toEqual(['a.ts', 'b.ts'])
    expect(viewer.diffOf('a.ts').additionLines).toHaveLength(2)
  })

  it('loads the shown diffs again when its own branch changes, not another', async () => {
    await setup()
    await announce(['ws-2'])
    expect(loadMock).toHaveBeenCalledTimes(2)

    await announce(['ws-1'])

    expect(loadMock).toHaveBeenCalledTimes(4)
  })

  it('follows no branch while one commit is shown, only its computer', async () => {
    await setup({ commit: 'abc' })
    expect(onMock.mock.calls.map(([name]) => name)).toEqual(['computer.back'])
  })

  it.each([undefined, 'abc'])(
    'loads what failed when the computer is back (commit %s)',
    async (commit) => {
      loadMock.mockRejectedValue(new Error('offline'))
      const { hook } = await setup({ commit })
      expect(hook.result.current.patchStates).toEqual({ 'a.ts': 'failed', 'b.ts': 'failed' })

      loadMock.mockResolvedValue({ text: TEXT, whole: false })
      const heard = onMock.mock.calls.filter(([name]) => name === 'computer.back')
      await act(async () => heard.forEach(([, handler]) => handler(null)))

      expect(hook.result.current.patchStates).toEqual({})
    },
  )

  it('opens where the same review was left', async () => {
    const scrollMemory = new ScrollMemory()
    const first = await setup({ scrollMemory })
    first.viewer.scrollTop = ITEM_HEIGHT + 30
    await act(async () => first.hook.result.current.scrolled())
    first.hook.unmount()

    const again = await setup({ scrollMemory })
    const other = await setup({ scrollMemory, commit: 'abc' })

    expect(again.viewer.scrollTop).toBe(ITEM_HEIGHT + 30)
    expect(other.viewer.scrollTop).toBe(0)
  })

  it.each([
    {
      name: 'file',
      reveal: (surface: ReviewCodeViewHandle) => surface.revealFile('b.ts'),
      target: { type: 'item', id: 'b.ts' },
    },
    {
      name: 'line',
      reveal: (surface: ReviewCodeViewHandle) => surface.revealLine('b.ts', 2, 'new'),
      target: { type: 'line', id: 'b.ts', lineNumber: 2 },
    },
  ])('lets the page reveal a $name', async ({ reveal, target }) => {
    const { viewer, surfaceRef } = await setup()
    if (surfaceRef.current) reveal(surfaceRef.current)
    expect(viewer.scrollTo).toHaveBeenCalledWith(expect.objectContaining(target))
  })

  it('reports the diffs that cannot be loaded and loads them again when asked', async () => {
    loadMock.mockRejectedValueOnce(new Error('git'))
    const { hook } = await setup()
    expect(hook.result.current.patchStates).toEqual({ 'a.ts': 'failed' })

    await act(async () => hook.result.current.retry('a.ts'))

    expect(hook.result.current.patchStates).toEqual({})
  })
})
