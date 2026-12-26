import type { FileDiffMetadata } from '@pierre/diffs'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getReviewPatch } from '@/review/gitcall/review-window-api'
import type { PatchWindowInputs } from '@/review/window/plan/patch-window-inputs'
import type { PatchState } from '@/review/window/plan/patch-state'
import { ReviewPatchWindow } from '@/review/window/review-patch-window'
import { PATCH_LINE_CAP } from '@/review/window/plan/patch-window'

vi.mock('@/review/gitcall/review-window-api', () => ({ getReviewPatch: vi.fn() }))

const patchMock = vi.mocked(getReviewPatch)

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

const TOPS: Record<string, number> = { 'a.ts': 0, 'b.ts': 100 }

interface TestItem {
  id: string
  type: string
  collapsed?: boolean
  annotations?: unknown
}

function placeholder(lines: number): FileDiffMetadata {
  return { unifiedLineCount: lines, splitLineCount: lines } as FileDiffMetadata
}

function setup(overrides: Partial<PatchWindowInputs> = {}) {
  const items: Record<string, TestItem> = {
    'a.ts': { id: 'a.ts', type: 'diff' },
    'b.ts': { id: 'b.ts', type: 'diff' },
  }
  const viewer = {
    getScrollTop: () => 0,
    getHeight: () => 50,
    getTopForItem: (id: string) => TOPS[id],
    render: vi.fn(),
  }
  const handle = {
    getInstance: () => viewer,
    getItem: (id: string) => items[id],
    updateItem: vi.fn((item: TestItem) => Object.assign(items[item.id], item)),
    scrollTo: vi.fn(),
    getSelectedLines: vi.fn<() => { id: string } | null>(() => null),
    clearSelectedLines: vi.fn(),
  }
  const inputs: PatchWindowInputs = {
    scope: { wsId: 'ws-1' },
    active: true,
    placeholders: new Map([
      ['a.ts', placeholder(10)],
      ['b.ts', placeholder(10)],
    ]),
    paths: ['a.ts', 'b.ts'],
    lineCounts: { 'a.ts': 10, 'b.ts': 10 },
    viewedPaths: new Set(),
    annotationsByPath: new Map(),
    ...overrides,
  }
  const states: Record<string, PatchState>[] = []
  const patchWindow = new ReviewPatchWindow(inputs, (next) => states.push(next))
  patchWindow.handle = handle as never
  return { patchWindow, handle, viewer, states, inputs }
}

function lastState(states: Record<string, PatchState>[]): Record<string, PatchState> | undefined {
  return states.at(-1)
}

beforeEach(() => {
  patchMock.mockReset()
  patchMock.mockResolvedValue({ patch: PATCH, truncated: false, whole: false })
})

describe('ReviewPatchWindow', () => {
  it('fetches the patches around the viewport and swaps them in for the placeholders', async () => {
    const { patchWindow, handle } = setup()

    patchWindow.runWindow()

    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalledTimes(2))
    expect(patchMock.mock.calls.map(([, path]) => path).sort()).toEqual(['a.ts', 'b.ts'])
    expect(handle.updateItem.mock.calls[0][0]).toMatchObject({ type: 'diff', collapsed: false })
  })

  it.each([
    { name: 'inactive', overrides: { active: false } },
    { name: 'without paths', overrides: { paths: [] } },
    { name: 'all viewed', overrides: { viewedPaths: new Set(['a.ts', 'b.ts']) } },
  ])('fetches nothing while $name', async ({ overrides }) => {
    const { patchWindow } = setup(overrides)

    patchWindow.runWindow()
    await Promise.resolve()

    expect(patchMock).not.toHaveBeenCalled()
  })

  it.each([
    { name: 'a failing fetch', result: () => Promise.reject(new Error('x')), state: 'failed' },
    {
      name: 'a truncated patch',
      result: () => Promise.resolve({ patch: PATCH, truncated: true, whole: false }),
      state: 'truncated',
    },
    {
      name: 'an unreadable patch',
      result: () => Promise.resolve({ patch: 'garbage', truncated: false, whole: false }),
      state: 'failed',
    },
  ])('marks the file for $name as $state', async ({ result, state }) => {
    patchMock.mockImplementation(result)
    const { patchWindow, states } = setup()

    patchWindow.runWindow()

    await vi.waitFor(() => expect(lastState(states)).toEqual({ 'a.ts': state, 'b.ts': state }))
  })

  it('asks for a capped patch and lifts the cap only to show all of a file', async () => {
    const { patchWindow } = setup()

    patchWindow.runWindow()
    await vi.waitFor(() => expect(patchMock).toHaveBeenCalledTimes(2))
    patchWindow.expandTruncated('a.ts')

    expect(patchMock.mock.calls.map(([, , maxLines]) => maxLines)).toEqual([
      PATCH_LINE_CAP,
      PATCH_LINE_CAP,
      0,
    ])
  })

  it('asks for a renamed file under both of its names', async () => {
    const renamed = { ...placeholder(10), prevName: 'was.ts' }
    const { patchWindow } = setup({ placeholders: new Map([['a.ts', renamed]]), paths: ['a.ts'] })

    patchWindow.runWindow()

    await vi.waitFor(() => expect(patchMock).toHaveBeenCalled())
    expect(patchMock.mock.calls[0][3]).toBe('was.ts')
  })

  it('names a diff after the file, not after the quoted name git writes in the patch', async () => {
    patchMock.mockResolvedValue({
      patch: PATCH.replaceAll('a/a.ts', '"a/caf\\303\\251"').replaceAll(
        'b/a.ts',
        '"b/caf\\303\\251"',
      ),
      truncated: false,
      whole: false,
    })
    const { patchWindow, handle } = setup()

    patchWindow.runWindow()

    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalledTimes(2))
    expect(handle.updateItem.mock.calls[0][0]).toMatchObject({ fileDiff: { name: 'a.ts' } })
  })

  it('keeps showing all of a file when the file is read again', async () => {
    const { patchWindow } = setup({ paths: ['a.ts'] })
    patchWindow.expandTruncated('a.ts')
    await vi.waitFor(() => expect(patchMock).toHaveBeenCalledTimes(1))
    await Promise.resolve()

    patchWindow.refreshReady()

    await vi.waitFor(() => expect(patchMock).toHaveBeenCalledTimes(2))
    expect(patchMock.mock.calls[1][2]).toBe(0)
  })

  it('drops a line selection before it replaces the diff that holds it', async () => {
    const { patchWindow, handle } = setup({ paths: ['a.ts'] })
    handle.getSelectedLines.mockReturnValue({ id: 'a.ts' })

    patchWindow.runWindow()

    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalled())
    expect(handle.clearSelectedLines.mock.invocationCallOrder[0]).toBeLessThan(
      handle.updateItem.mock.invocationCallOrder[0],
    )
  })

  it('leaves a line selection in another file alone', async () => {
    const { patchWindow, handle } = setup({ paths: ['a.ts'] })
    handle.getSelectedLines.mockReturnValue({ id: 'b.ts' })

    patchWindow.runWindow()

    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalled())
    expect(handle.clearSelectedLines).not.toHaveBeenCalled()
  })

  it.each([
    { name: 'a patch holding the whole file leaves nothing to reveal', whole: true },
    { name: 'a patch holding part of the file can reveal more', whole: false },
  ])('$name', async ({ whole }) => {
    patchMock.mockResolvedValue({ patch: PATCH, truncated: false, whole })
    const { patchWindow, handle } = setup()

    patchWindow.runWindow()

    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalledTimes(2))
    expect(handle.updateItem.mock.calls[0][0]).toMatchObject({
      fileDiff: { isPartial: !whole },
    })
  })

  it('retries a failed file and expands a truncated one without a line limit', async () => {
    const { patchWindow, states } = setup()

    patchWindow.retry('a.ts')
    expect(lastState(states)).toEqual({ 'a.ts': 'loading' })
    await vi.waitFor(() => expect(lastState(states)).toEqual({}))
    patchWindow.expandTruncated('b.ts')

    await vi.waitFor(() =>
      expect(patchMock).toHaveBeenLastCalledWith({ wsId: 'ws-1' }, 'b.ts', 0, undefined),
    )
  })

  it('forgets the states of a previous review when reset', () => {
    const { patchWindow, states } = setup()
    patchWindow.retry('a.ts')

    patchWindow.reset()

    expect(lastState(states)).toEqual({})
  })

  it('never shows a diff of the previous review again after a reset', async () => {
    const { patchWindow, handle, inputs } = setup()
    patchWindow.runWindow()
    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalledTimes(2))
    patchWindow.reset()
    inputs.placeholders = new Map([['a.ts', placeholder(7)]])
    patchMock.mockReturnValue(new Promise(() => {}))
    handle.updateItem.mockClear()

    patchWindow.retry('a.ts')

    expect(handle.updateItem.mock.calls[0][0]).toMatchObject({
      fileDiff: { unifiedLineCount: 7 },
    })
  })

  it('collapses the files that became viewed and expands the ones that no longer are', () => {
    const { patchWindow, handle, inputs } = setup({ viewedPaths: new Set(['a.ts']) })
    patchWindow.syncCollapsed()
    patchWindow.inputs = { ...inputs, viewedPaths: new Set(['b.ts']) }

    patchWindow.syncCollapsed()

    expect(handle.updateItem.mock.calls.map(([item]) => [item.id, item.collapsed])).toEqual([
      ['a.ts', true],
      ['a.ts', false],
      ['b.ts', true],
    ])
  })

  it('updates the annotations of a file only when they changed', () => {
    const thread = { id: 't1' } as never
    const annotations = [{ side: 'additions' as const, lineNumber: 1, metadata: thread }]
    const { patchWindow, handle, inputs } = setup()

    patchWindow.inputs = { ...inputs, annotationsByPath: new Map([['a.ts', annotations]]) }
    patchWindow.syncAnnotations()
    patchWindow.syncAnnotations()

    expect(handle.updateItem).toHaveBeenCalledTimes(1)
    expect(handle.updateItem.mock.calls[0][0]).toMatchObject({ id: 'a.ts', annotations })
  })

  it('scrolls to a line after loading its file, and only to the file when it is viewed', async () => {
    const loaded = setup()
    const viewed = setup({ viewedPaths: new Set(['a.ts']) })

    await loaded.patchWindow.revealLine('a.ts', 2, 'new')
    await viewed.patchWindow.revealLine('a.ts', 2, 'new')

    expect(loaded.handle.scrollTo).toHaveBeenCalledWith({
      type: 'line',
      id: 'a.ts',
      lineNumber: 2,
      side: 'additions',
      align: 'center',
    })
    expect(viewed.handle.scrollTo).toHaveBeenCalledWith({
      type: 'item',
      id: 'a.ts',
      align: 'start',
    })
    expect(patchMock).toHaveBeenCalledTimes(1)
  })

  it('refreshes only the files it holds a finished patch for', async () => {
    const { patchWindow, handle } = setup()
    patchWindow.runWindow()
    await vi.waitFor(() => expect(handle.updateItem).toHaveBeenCalledTimes(2))
    patchMock.mockClear()

    patchWindow.refreshReady()

    await vi.waitFor(() => expect(patchMock).toHaveBeenCalledTimes(2))
  })
})
