import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import type { ListedFile } from '@/listing/listed-file'
import { getListedFile } from '@/listing/listing-api'
import { useReviewPieces } from '@/review/surface/use-review-pieces'
import { markOf } from '@/viewed/file-signature'
import { useViewedMarks } from '@/viewed/feed/use-viewed-marks'

vi.mock('@/viewed/feed/use-viewed-marks', () => ({ useViewedMarks: vi.fn() }))
vi.mock('@/listing/listing-api', () => ({ getListedFile: vi.fn() }))

const measureMock = vi.mocked(getListedFile)

const PART = { offset: 0, lines: 9, oldStart: 1, newStart: 1, context: 1, added: 1, removed: 1 }

const TEXT = listed('a.ts', { additions: 1, deletions: 1 })
const NEW = listed('new.json', { status: 'untracked', additions: 0, deletions: 0 })
const FILES = [TEXT, listed('logo.png', { isBinary: true }), NEW]

function measured(parts: number): ListedFile {
  const cut = Array.from({ length: parts }, (_, at) => ({ ...PART, offset: at * 9 }))
  return listed('new.json', { status: 'untracked', additions: 99, parts: cut })
}

function setup(viewed: readonly ListedFile[] = []) {
  const marks = new Map(viewed.map(markOf).map(({ path, signature }) => [path, signature]))
  const change = vi.fn()
  vi.mocked(useViewedMarks).mockReturnValue({ marks, failed: false, change, refresh: vi.fn() })
  const scope = { wsId: 'w' }
  const initialProps: { files: readonly ListedFile[] } = { files: FILES }
  const hook = renderHook(({ files }) => useReviewPieces(scope, files), { initialProps })
  const shown = () => hook.result.current.list.pieces.map(({ id, viewed: is }) => [id, is])
  const relist = (files: readonly ListedFile[]) => act(async () => hook.rerender({ files }))
  return { hook, change, shown, relist }
}

beforeEach(() => {
  measureMock.mockReset()
})

describe('useReviewPieces', () => {
  it('has the text files as pieces and lists the binary ones separately', () => {
    const { hook, shown } = setup([TEXT])
    expect(shown()).toEqual([
      ['a.ts', true],
      ['new.json', false],
    ])
    expect(hook.result.current.binaries.map((file) => file.path)).toEqual(['logo.png'])
  })

  it('takes a file as viewed only while it is unchanged', () => {
    const { shown } = setup([{ ...TEXT, additions: 9 }])
    expect(shown()[0]).toEqual(['a.ts', false])
  })

  it.each([
    { name: 'an unviewed file', marked: [], viewed: true },
    { name: 'a viewed file', marked: [TEXT], viewed: false },
  ])('turns the mark of $name around', ({ marked, viewed }) => {
    const { hook, change } = setup(marked)
    const [piece] = hook.result.current.list.pieces
    hook.result.current.toggleViewed(piece)
    expect(change.mock.calls).toEqual([[{ marks: [markOf(TEXT)], viewed }]])
  })

  it('cuts a file into parts once it was measured, and keeps its viewed mark', () => {
    const { hook, shown } = setup()
    act(() => hook.result.current.measure(measured(2)))
    expect(shown().slice(1)).toEqual([
      ['new.json', false],
      ['new.json\u00002', false],
    ])

    const viewed = setup([NEW])
    act(() => viewed.hook.result.current.measure(measured(2)))
    expect(viewed.shown()[1]).toEqual(['new.json', true])
  })
})
