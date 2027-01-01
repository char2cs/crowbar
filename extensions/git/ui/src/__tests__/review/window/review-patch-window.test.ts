import { act } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import { FakeViewer, ITEM_HEIGHT } from '@/__tests__/__fixtures__/fake-viewer'
import { listed } from '@/__tests__/__fixtures__/listed'
import type { ListedFile } from '@/listing/listed-file'
import type { FilePart } from '@/listing/shape/file-part'
import { PieceList } from '@/review/piece/piece-list'
import { piecesOf } from '@/review/piece/pieces-of'
import { loadPiece } from '@/review/window/load/load-piece'
import type { PatchWindowInputs } from '@/review/window/plan/patch-window-inputs'
import { MOST_FED } from '@/review/window/plan/feed-range'
import { ReviewPatchWindow } from '@/review/window/review-patch-window'
import type { ScrollPlace } from '@/review/scroll/scroll-place'

vi.mock('@/review/window/load/load-piece', () => ({ loadPiece: vi.fn() }))

const loadMock = vi.mocked(loadPiece)

const HEAD = 'diff --git a/a b/a\n--- a/a\n+++ b/a\n'

const PATCH = { text: `${HEAD}@@ -1,2 +1,2 @@\n one\n-two\n+TWO\n`, whole: false }

const HUNKS = [{ oldStart: 1, oldLines: 9, newStart: 1, newLines: 9 }]

function part(at: number): FilePart {
  const start = at * 100 + 1
  return {
    offset: at,
    lines: 1,
    oldStart: start,
    newStart: start,
    context: 9,
    added: 1,
    removed: 1,
  }
}

function listOf(files: readonly ListedFile[], viewed: readonly string[] = []) {
  return new PieceList(
    files.flatMap((file) => piecesOf({ file, viewed: viewed.includes(file.path) })),
  )
}

function manyFiles(count: number): ListedFile[] {
  return Array.from({ length: count }, (_, at) => listed(`f${at}`))
}

const TWO = [listed('a.ts', { hunks: HUNKS }), listed('b.ts', { hunks: HUNKS })]

const LONG = listed('long.json', { parts: Array.from({ length: 30 }, (_, at) => part(at)) })

function setup(over: Partial<PatchWindowInputs> = {}, left?: ScrollPlace) {
  const viewer = new FakeViewer()
  const events = { onStates: vi.fn(), onMeasured: vi.fn(), onPlace: vi.fn() }
  const patchWindow = new ReviewPatchWindow(events, left)
  patchWindow.handle = viewer.handle() as never
  const inputs: PatchWindowInputs = {
    scope: { wsId: 'w' },
    active: true,
    list: listOf(TWO),
    complete: true,
    annotationsByPath: new Map(),
    ...over,
  }
  const update = (next: Partial<PatchWindowInputs> = {}) =>
    act(async () => patchWindow.update(Object.assign(inputs, next)))
  return { viewer, events, patchWindow, update }
}

function asked(): string[] {
  return loadMock.mock.calls.map(([, piece]) => piece.id)
}

beforeEach(() => {
  loadMock.mockReset()
  loadMock.mockResolvedValue(PATCH)
})

describe('ReviewPatchWindow', () => {
  it('shows every file at once and swaps in the diffs near the screen as they load', async () => {
    const { viewer, patchWindow, update } = setup({ list: listOf(manyFiles(50)) })
    loadMock.mockReturnValueOnce(new Promise(() => undefined))

    await update()

    expect(viewer.items).toHaveLength(50)
    expect(asked()).toEqual(['f0', 'f1', 'f2', 'f3', 'f4', 'f5', 'f6'])
    expect(viewer.diffOf('f0').additionLines).toEqual([])
    expect(viewer.diffOf('f1').additionLines).toEqual(['one\n', 'TWO\n'])
    patchWindow.dispose()
  })

  it.each([
    { name: 'inactive', over: { active: false } },
    { name: 'without files', over: { list: listOf([]) } },
    { name: 'all viewed', over: { list: listOf(TWO, ['a.ts', 'b.ts']) } },
  ])('loads nothing while $name', async ({ over }) => {
    const { update } = setup(over)
    await update()
    expect(loadMock).not.toHaveBeenCalled()
  })

  it('loads what comes near the screen and lets go of what is far from it', async () => {
    const { viewer, patchWindow, update } = setup({ list: listOf(manyFiles(100)) })
    await update()
    viewer.scrollTop = 60 * ITEM_HEIGHT

    await act(async () => patchWindow.scrolled())

    expect(viewer.diffOf('f60').additionLines).toHaveLength(2)
    expect(viewer.diffOf('f0').additionLines).toEqual([])
  })

  it('loads a few diffs at a time, always the ones nearest to the screen by then', async () => {
    const { viewer, patchWindow, update } = setup({ list: listOf(manyFiles(200)) })
    const first = deferred<typeof PATCH>()
    loadMock.mockReturnValueOnce(first.promise)
    loadMock.mockReturnValue(new Promise(() => undefined))
    await update()
    for (const row of [30, 60, 90, 120]) {
      viewer.scrollTop = row * ITEM_HEIGHT
      patchWindow.scrolled()
    }
    expect(asked()).toEqual(['f0', 'f1', 'f2', 'f3'])

    await act(async () => first.resolve(PATCH))

    expect(asked().slice(4)).toEqual(['f120'])
  })

  it('says which diffs are waited for, also those that four unanswered requests hold up', async () => {
    const { viewer, events, patchWindow, update } = setup({ list: listOf(manyFiles(100)) })
    const silent = Array.from({ length: 4 }, () => deferred<typeof PATCH>())
    silent.forEach(({ promise }) => loadMock.mockReturnValueOnce(promise))
    await update()
    const waiting = ['f0', 'f1', 'f2', 'f3', 'f4', 'f5', 'f6']
    expect(asked()).toHaveLength(4)
    expect(events.onStates).toHaveBeenLastCalledWith(
      Object.fromEntries(waiting.map((id) => [id, 'loading'])),
    )

    await act(async () => silent[0].reject(new Error('no answer')))

    expect(asked().slice(4)).toEqual(['f4', 'f5', 'f6'])
    expect(events.onStates).toHaveBeenLastCalledWith({
      f0: 'failed',
      f1: 'loading',
      f2: 'loading',
      f3: 'loading',
    })
    await act(async () => patchWindow.retry('f0'))
    expect(viewer.diffOf('f0').additionLines).toHaveLength(2)
  })

  it('no longer says so of a diff that is not wanted any more before its turn came', async () => {
    const { viewer, events, patchWindow, update } = setup({ list: listOf(manyFiles(100)) })
    loadMock.mockReturnValue(new Promise(() => undefined))
    await update()
    viewer.scrollTop = 15 * ITEM_HEIGHT

    await act(async () => patchWindow.scrolled())

    const [states] = events.onStates.mock.lastCall ?? []
    expect(states).toMatchObject({ f0: 'loading', f3: 'loading', f15: 'loading' })
    expect(states).not.toHaveProperty('f4')
  })

  it('loads nothing more once it is disposed', async () => {
    const { patchWindow, update } = setup({ list: listOf(manyFiles(50)) })
    const first = deferred<typeof PATCH>()
    loadMock.mockReturnValue(first.promise)
    await update()

    patchWindow.dispose()
    await act(async () => first.resolve(PATCH))

    expect(asked()).toHaveLength(4)
  })

  it('gives the viewer a bounded part of a very long list and moves it with the screen', async () => {
    const { viewer, patchWindow, update } = setup({ list: listOf(manyFiles(10_000)) })
    await update()
    expect(viewer.ids()).toHaveLength(MOST_FED)
    viewer.scrollTop = 3_800 * ITEM_HEIGHT

    await act(async () => patchWindow.scrolled())

    expect(viewer.ids()).toHaveLength(MOST_FED)
    expect(viewer.ids()[0]).toBe('f1800')
    expect(viewer.scrollTop).toBe(2_000 * ITEM_HEIGHT)
  })

  it('remembers the file at the top of the screen and how far into it the screen is', async () => {
    const { viewer, events, patchWindow, update } = setup({ list: listOf(manyFiles(50)) })
    await update()
    viewer.scrollTop = 3 * ITEM_HEIGHT + 40

    await act(async () => patchWindow.scrolled())

    expect(events.onPlace).toHaveBeenLastCalledWith({ id: 'f3', offset: -40 })
  })

  it.each([
    { name: 'comes back to where it was left', id: 'f5000', jumps: 1 },
    { name: 'starts at the top when that file is gone', id: 'gone', jumps: 0 },
  ])('$name', async ({ id, jumps }) => {
    const left = { id, offset: -40 }
    const { viewer, update } = setup({ list: listOf(manyFiles(10_000)) }, left)
    await update()
    await update()
    expect(viewer.scrollTo).toHaveBeenCalledTimes(jumps)
    expect(viewer.scrollTop).toBe(jumps * (2_000 * ITEM_HEIGHT + 40))
  })

  it('keeps showing the same files when others appear above them', async () => {
    const files = manyFiles(10_000)
    const { viewer, update } = setup({ list: listOf(files) }, { id: 'f5000', offset: 0 })
    await update()
    expect(viewer.ids()[0]).toBe('f3000')

    await update({ list: listOf([listed('a'), listed('b'), ...files]) })

    expect(viewer.ids()[0]).toBe('f3000')
    expect(viewer.scrollTop).toBe(2_000 * ITEM_HEIGHT)
  })

  it('leaves the items alone that did not change', async () => {
    const { viewer, update } = setup()
    await update()
    const before = viewer.items

    await update({ list: listOf(TWO.map((file) => ({ ...file }))) })

    expect(viewer.items.map((item, at) => item === before[at])).toEqual([true, true])
  })

  it('collapses the files that became viewed and opens the ones that no longer are', async () => {
    const { viewer, update } = setup({ list: listOf(TWO, ['a.ts']) })
    await update()
    expect(viewer.items.map((item) => item.collapsed)).toEqual([true, false])

    await update({ list: listOf(TWO, ['b.ts']) })

    expect(viewer.items.map((item) => item.collapsed)).toEqual([false, true])
    expect(asked()).toEqual(['b.ts', 'a.ts'])
  })

  it('shows a comment on the part of the file that holds its line', async () => {
    const { viewer, update } = setup({ list: listOf([LONG]) })
    await update()
    const metadata = { id: 't', filePath: 'long.json', lineNumber: 250, side: 'new' } as never
    const comment = { side: 'additions' as const, lineNumber: 250, metadata }

    await update({ annotationsByPath: new Map([['long.json', [comment]]]) })

    const held = viewer.items.filter((item) => item.annotations?.length)
    expect(held.map((item) => item.id)).toEqual([LONG.path + '\u00003'])
    const before = viewer.items
    await update({ annotationsByPath: new Map([['long.json', [{ ...comment }]]]) })
    expect(viewer.items.every((item, at) => item === before[at])).toBe(true)
  })

  it('says that a diff could not be loaded and loads it again when asked', async () => {
    loadMock.mockRejectedValueOnce(new Error('git'))
    const { viewer, events, patchWindow, update } = setup({ list: listOf([TWO[0]]) })
    await update()
    expect(events.onStates).toHaveBeenLastCalledWith({ 'a.ts': 'failed' })

    await act(async () => {
      patchWindow.retry('a.ts')
      expect(events.onStates).toHaveBeenLastCalledWith({ 'a.ts': 'loading' })
    })

    expect(events.onStates).toHaveBeenLastCalledWith({})
    expect(viewer.diffOf('a.ts').additionLines).toHaveLength(2)
  })

  it('hands over the measure of a file that turned out to be long', async () => {
    loadMock.mockResolvedValueOnce({ measured: LONG })
    const { events, update } = setup({ list: listOf([listed('long.json')]) })
    await update()
    expect(events.onMeasured).toHaveBeenCalledWith(LONG)
    expect(loadMock).toHaveBeenCalledTimes(1)

    await update({ list: listOf([LONG]) })

    expect(asked().slice(1)).toContain('long.json')
  })

  it('reads the shown diffs again when the branch changed', async () => {
    const { patchWindow, update } = setup()
    await update()

    await act(async () => patchWindow.refresh())

    expect(asked()).toEqual(['a.ts', 'b.ts', 'a.ts', 'b.ts'])
  })

  it.each([
    { name: 'drops a line selection with the diff that held it', selected: 'a.ts', cleared: 1 },
    { name: 'leaves a line selection in another file alone', selected: 'z.ts', cleared: 0 },
  ])('$name', async ({ selected, cleared }) => {
    const { viewer, update } = setup({ list: listOf([TWO[0]]) })
    viewer.getSelectedLines.mockReturnValue({ id: selected })
    await update()
    expect(viewer.clearSelectedLines).toHaveBeenCalledTimes(cleared)
  })
})

describe('a jump in the review', () => {
  const line = { number: 2_950, side: 'new' } as const

  it('goes to a file', async () => {
    const { viewer, patchWindow, update } = setup()
    await update()
    patchWindow.reveal({ path: 'b.ts' })
    expect(viewer.scrollTo.mock.calls).toEqual([[{ type: 'item', id: 'b.ts', align: 'start' }]])
  })

  it('goes straight to a line that is loaded', async () => {
    const { viewer, patchWindow, update } = setup()
    await update()
    patchWindow.reveal({ path: 'a.ts', line: { number: 2, side: 'old' } })
    expect(viewer.scrollTo.mock.calls).toEqual([
      [{ type: 'line', id: 'a.ts', lineNumber: 2, side: 'deletions', align: 'center' }],
    ])
  })

  it('goes once to a file whose diff is already waited for, and leaves the reader alone then', async () => {
    const { viewer, patchWindow, update } = setup()
    loadMock.mockReturnValue(new Promise(() => undefined))
    await update()

    patchWindow.reveal({ path: 'b.ts', line: { number: 2, side: 'new' } })
    await update()

    expect(viewer.scrollTo.mock.calls).toEqual([[{ type: 'item', id: 'b.ts', align: 'start' }]])
  })

  it('goes to the part with the line first, and to the line once that part is loaded', async () => {
    const { viewer, events, patchWindow, update } = setup({ list: listOf([LONG]) })
    await update()
    loadMock.mockClear()

    await act(async () => {
      patchWindow.reveal({ path: 'long.json', line })
      expect(events.onStates).toHaveBeenLastCalledWith(
        expect.objectContaining({ 'long.json\u000030': 'loading' }),
      )
    })

    const id = 'long.json\u000030'
    expect(asked()[0]).toBe(id)
    expect(viewer.scrollTo.mock.calls).toEqual([
      [{ type: 'item', id, align: 'start' }],
      [{ type: 'line', id, lineNumber: 2_950, side: 'additions', align: 'center' }],
    ])
  })

  it('holds while the viewer has not drawn anything yet', async () => {
    const { viewer, patchWindow, update } = setup({ active: false, list: listOf(manyFiles(100)) })
    viewer.scrollTo.mockImplementation(() => undefined)
    await update()
    patchWindow.reveal({ path: 'f60', line: { number: 2, side: 'new' } })

    await update({ active: true })

    expect(viewer.scrollTo).toHaveBeenLastCalledWith(
      expect.objectContaining({ type: 'line', id: 'f60' }),
    )
    expect(viewer.diffOf('f60').additionLines).toHaveLength(2)
    expect(asked()).not.toContain('f0')
  })

  it('goes to a viewed file without loading it', async () => {
    const { viewer, patchWindow, update } = setup({ list: listOf([LONG], ['long.json']) })
    await update()
    await act(async () => patchWindow.reveal({ path: 'long.json', line }))
    expect(viewer.scrollTo.mock.calls).toEqual([
      [{ type: 'item', id: 'long.json', align: 'start' }],
    ])
    expect(loadMock).not.toHaveBeenCalled()
  })

  it('brings a file into the viewer that is far down a very long list', async () => {
    const { viewer, patchWindow, update } = setup({ list: listOf(manyFiles(10_000)) })
    await update()
    await act(async () => patchWindow.reveal({ path: 'f9000' }))
    expect(viewer.getItem('f9000')).toBeDefined()
    expect(viewer.scrollTo).toHaveBeenLastCalledWith({ type: 'item', id: 'f9000', align: 'start' })
  })

  it('waits for a file while the list is still loading', async () => {
    const { viewer, patchWindow, update } = setup({ complete: false })
    await update()
    patchWindow.reveal({ path: 'long.json' })
    expect(viewer.scrollTo).not.toHaveBeenCalled()

    await update({ list: listOf([...TWO, LONG]) })

    expect(viewer.scrollTo).toHaveBeenCalledTimes(1)
    await update({ list: listOf([...TWO, LONG]) })
    expect(viewer.scrollTo).toHaveBeenCalledTimes(1)
  })

  it('is forgotten when the file is not in the finished list', async () => {
    const { viewer, patchWindow, update } = setup()
    await update()
    patchWindow.reveal({ path: 'long.json' })
    await update({ list: listOf([...TWO, LONG]) })
    expect(viewer.scrollTo).not.toHaveBeenCalled()
  })

  it('stays at the file when its diff cannot be loaded', async () => {
    const { viewer, patchWindow, update } = setup({ list: listOf([LONG]) })
    await update()
    loadMock.mockRejectedValueOnce(new Error('git'))
    await act(async () => patchWindow.reveal({ path: 'long.json', line }))
    await update()
    expect(viewer.scrollTo).toHaveBeenCalledTimes(1)
  })

  it('loads a diff again that could not be loaded before', async () => {
    loadMock.mockRejectedValueOnce(new Error('git'))
    const { viewer, patchWindow, update } = setup()
    await update()
    await act(async () => patchWindow.reveal({ path: 'a.ts', line: { number: 2, side: 'new' } }))
    expect(viewer.scrollTo).toHaveBeenLastCalledWith(
      expect.objectContaining({ type: 'line', id: 'a.ts' }),
    )
  })

  it('only follows the last request', async () => {
    const { viewer, patchWindow, update } = setup({ list: listOf([LONG, ...TWO]) })
    await update()
    await act(async () => {
      patchWindow.reveal({ path: 'long.json', line })
      patchWindow.reveal({ path: 'b.ts' })
    })
    expect(viewer.scrollTo).toHaveBeenLastCalledWith({ type: 'item', id: 'b.ts', align: 'start' })
  })
})
