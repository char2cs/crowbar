import { act } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { onePiece, partPiece } from '@/__tests__/__fixtures__/piece'
import { PieceList } from '@/review/piece/piece-list'
import type { ReviewPiece } from '@/review/piece/review-piece'
import { loadPiece } from '@/review/window/load/load-piece'
import { PieceLoader } from '@/review/window/load/piece-loader'

vi.mock('@/review/window/load/load-piece', () => ({ loadPiece: vi.fn() }))

const loadMock = vi.mocked(loadPiece)

const SCOPE = { wsId: 'w' }

const A = onePiece(listed('a.ts'))

const PART = { offset: 0, lines: 9, oldStart: 1, newStart: 1, context: 1, added: 1, removed: 1 }

function patch(line: string) {
  const head = 'diff --git a/a.ts b/a.ts\n--- a/a.ts\n+++ b/a.ts\n@@ -1,2 +1,2 @@\n one\n-two\n'
  return { text: `${head}+${line}\n`, whole: false }
}

function setup() {
  const events = { loaded: vi.fn(), failed: vi.fn(), measured: vi.fn() }
  return { events, loader: new PieceLoader(events) }
}

function answerLater() {
  let answer: (loaded: ReturnType<typeof patch>) => void = () => undefined
  loadMock.mockReturnValueOnce(new Promise((resolve) => (answer = resolve)))
  return (loaded: ReturnType<typeof patch>) => act(async () => answer(loaded))
}

function listOf(...pieces: ReviewPiece[]) {
  return new PieceList(pieces)
}

const settled = () => act(async () => undefined)

beforeEach(() => {
  loadMock.mockReset()
  loadMock.mockResolvedValue(patch('TWO'))
})

describe('PieceLoader', () => {
  it('holds a piece from the moment it is asked for and has its diff once loaded', async () => {
    const { loader, events } = setup()

    const loading = loader.load(SCOPE, A)
    expect(loader.ids()).toEqual(['a.ts'])
    expect(loader.isReady('a.ts')).toBe(false)
    await loading

    expect(loader.isReady('a.ts')).toBe(true)
    expect(loader.diffOf('a.ts')?.additionLines).toEqual(['one\n', 'TWO\n'])
    expect(events.loaded).toHaveBeenCalledWith('a.ts')
  })

  it('asks once for a piece that is already on its way', async () => {
    const { loader } = setup()
    loader.ensure(SCOPE, A)
    loader.ensure(SCOPE, A)
    await settled()
    loader.ensure(SCOPE, A)

    expect(loadMock).toHaveBeenCalledTimes(1)
  })

  it.each([
    { name: 'cannot be read', load: () => Promise.reject(new Error('git')) },
    { name: 'is not a patch', load: () => Promise.resolve({ text: 'garbage', whole: false }) },
  ])('says so when a piece $name, and keeps what it had', async ({ load }) => {
    const { loader, events } = setup()
    await loader.load(SCOPE, A)
    const before = loader.diffOf('a.ts')
    loadMock.mockImplementationOnce(load)

    await loader.load(SCOPE, A)

    expect(events.failed).toHaveBeenCalledWith('a.ts')
    expect(loader.diffOf('a.ts')).toBe(before)
  })

  it('hands over a file that turned out to be long and reads its part once it is cut', async () => {
    const { loader, events } = setup()
    const measured = listed('a.ts', { parts: [PART] })
    loadMock.mockResolvedValueOnce({ measured })

    await loader.load(SCOPE, A)

    expect(events.measured).toHaveBeenCalledWith(measured)
    expect(loader.isReady('a.ts')).toBe(false)
    loader.ensure(SCOPE, A)
    expect(loadMock).toHaveBeenCalledTimes(1)
    const cut = { ...onePiece(measured), part: PART }
    loader.follow(SCOPE, listOf(cut))
    expect(loadMock).toHaveBeenLastCalledWith(SCOPE, cut)
  })

  it('ignores the answer for a piece that was dropped meanwhile', async () => {
    const { loader, events } = setup()
    const answer = answerLater()
    void loader.load(SCOPE, A)
    loader.drop('a.ts')

    await answer(patch('TWO'))

    expect(events.loaded).not.toHaveBeenCalled()
    expect(loader.diffOf('a.ts')).toBeUndefined()
  })

  it('keeps the same diff when a refresh brings the same text, and takes a new one', async () => {
    const { loader } = setup()
    await loader.load(SCOPE, A)
    const before = loader.diffOf('a.ts')

    loader.refreshWhole(SCOPE)
    await settled()
    expect(loader.diffOf('a.ts')).toBe(before)
    loadMock.mockResolvedValueOnce(patch('2WO'))
    loader.refreshWhole(SCOPE)
    await settled()

    expect(loader.diffOf('a.ts')?.additionLines).toEqual(['one\n', '2WO\n'])
  })

  it('reads once more when the file changed while it was being read', async () => {
    const { loader } = setup()
    const answer = answerLater()
    void loader.load(SCOPE, A)
    loader.refreshWhole(SCOPE)
    loader.refreshWhole(SCOPE)
    expect(loadMock).toHaveBeenCalledTimes(1)

    await answer(patch('old'))

    expect(loadMock).toHaveBeenCalledTimes(2)
    expect(loader.diffOf('a.ts')?.additionLines).toEqual(['one\n', 'TWO\n'])
  })

  it('reads the parts of a long file again only once the list has their new places', async () => {
    const { loader } = setup()
    const part = partPiece(PART, 1)
    const piece = { ...part, id: part.file.path }
    await loader.load(SCOPE, piece)

    loader.refreshWhole(SCOPE)
    loader.follow(SCOPE, listOf(piece))
    expect(loadMock).toHaveBeenCalledTimes(1)
    const moved = { ...piece, file: { ...piece.file }, part: { ...PART, lines: 12 } }
    loader.follow(SCOPE, listOf(moved))

    expect(loadMock).toHaveBeenLastCalledWith(SCOPE, moved)
    expect(loadMock).toHaveBeenCalledTimes(2)
  })

  it('does not read a whole file again because the list was read again', async () => {
    const { loader } = setup()
    await loader.load(SCOPE, A)

    loader.follow(SCOPE, listOf(onePiece(listed('a.ts'))))

    expect(loadMock).toHaveBeenCalledTimes(1)
    expect(loader.ids()).toEqual(['a.ts'])
  })

  it('reads a file again that got another former name', async () => {
    const { loader } = setup()
    await loader.load(SCOPE, A)
    const renamed = onePiece(listed('a.ts', { status: 'renamed', oldPath: 'was.ts' }))

    loader.follow(SCOPE, listOf(renamed))

    expect(loadMock).toHaveBeenLastCalledWith(SCOPE, renamed)
  })

  it.each([
    { name: 'are no longer listed', list: listOf() },
    { name: 'were viewed', list: listOf({ ...A, viewed: true }) },
  ])('lets go of pieces that $name', async ({ list }) => {
    const { loader } = setup()
    await loader.load(SCOPE, A)

    loader.follow(SCOPE, list)

    expect(loader.ids()).toEqual([])
  })
})
