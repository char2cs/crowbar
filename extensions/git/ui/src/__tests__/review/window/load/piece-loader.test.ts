import { act } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { deferred } from '@/__tests__/__fixtures__/deferred'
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
  const events = { loaded: vi.fn(), failed: vi.fn(), measured: vi.fn(), freed: vi.fn() }
  const loader = new PieceLoader(events)
  const load = (...missing: ReviewPiece[]) => act(async () => loader.load(SCOPE, missing))
  return { events, loader, load }
}

function answerLater() {
  const { promise, resolve } = deferred<ReturnType<typeof patch>>()
  loadMock.mockReturnValueOnce(promise)
  return (loaded: ReturnType<typeof patch>) => act(async () => resolve(loaded))
}

function listOf(...pieces: ReviewPiece[]) {
  return new PieceList(pieces)
}

beforeEach(() => {
  loadMock.mockReset()
  loadMock.mockResolvedValue(patch('TWO'))
})

function numbered(count: number): ReviewPiece[] {
  return Array.from({ length: count }, (_, at) => onePiece(listed(`f${at}`)))
}

describe('PieceLoader', () => {
  it('holds a piece from the moment it is read and has its diff once loaded', async () => {
    const { loader, load, events } = setup()
    const answer = answerLater()

    await load(A)
    expect(loader.ids()).toEqual(['a.ts'])
    expect(loader.isReady('a.ts')).toBe(false)
    await answer(patch('TWO'))

    expect(loader.isReady('a.ts')).toBe(true)
    expect(loader.diffOf('a.ts')?.additionLines).toEqual(['one\n', 'TWO\n'])
    expect(events.loaded).toHaveBeenCalledWith('a.ts')
  })

  it('reads the first four and says when it has room for more', async () => {
    const { loader, load, events } = setup()
    const answer = answerLater()
    loadMock.mockReturnValue(new Promise(() => undefined))
    await load(...numbered(6))
    expect(loader.ids()).toEqual(['f0', 'f1', 'f2', 'f3'])
    await load(...numbered(6).slice(4))
    expect(loadMock).toHaveBeenCalledTimes(4)

    await answer(patch('TWO'))
    expect(events.freed).toHaveBeenCalledTimes(1)
    await load(...numbered(6).slice(4))

    expect(loader.ids()).toEqual(['f0', 'f1', 'f2', 'f3', 'f4'])
  })

  it.each([
    { name: 'cannot be read', answer: () => Promise.reject(new Error('git')) },
    { name: 'is not a patch', answer: () => Promise.resolve({ text: 'garbage', whole: false }) },
  ])('says so when a piece $name, and keeps what it had', async ({ answer }) => {
    const { loader, load, events } = setup()
    await load(A)
    const before = loader.diffOf('a.ts')
    loadMock.mockImplementationOnce(answer)
    loader.expire('a.ts')

    await load()

    expect(events.failed).toHaveBeenCalledWith('a.ts')
    expect(loader.diffOf('a.ts')).toBe(before)
  })

  it('hands over a file that turned out to be long and reads its part once it is cut', async () => {
    const { loader, load, events } = setup()
    const measured = listed('a.ts', { parts: [PART] })
    loadMock.mockResolvedValueOnce({ measured })

    await load(A)

    expect(events.measured).toHaveBeenCalledWith(measured)
    expect(loader.isReady('a.ts')).toBe(false)
    await load()
    expect(loadMock).toHaveBeenCalledTimes(1)
    const cut = { ...onePiece(measured), part: PART }
    loader.follow(listOf(cut))
    await load()
    expect(loadMock).toHaveBeenLastCalledWith(SCOPE, cut)
  })

  it('ignores the answer for a piece that was dropped meanwhile', async () => {
    const { loader, load, events } = setup()
    const answer = answerLater()
    await load(A)
    loader.drop('a.ts')

    await answer(patch('TWO'))

    expect(events.loaded).not.toHaveBeenCalled()
    expect(events.freed).toHaveBeenCalledTimes(1)
    expect(loader.diffOf('a.ts')).toBeUndefined()
  })

  it('keeps the same diff when the same text comes again, and takes a new one', async () => {
    const { loader, load } = setup()
    await load(A)
    const before = loader.diffOf('a.ts')

    loader.expireWhole()
    expect(loader.isReady('a.ts')).toBe(false)
    await load()
    expect(loader.diffOf('a.ts')).toBe(before)
    loadMock.mockResolvedValueOnce(patch('2WO'))
    loader.expireWhole()
    await load()

    expect(loader.diffOf('a.ts')?.additionLines).toEqual(['one\n', '2WO\n'])
  })

  it('reads once more when the file changed while it was being read', async () => {
    const { loader, load } = setup()
    const answer = answerLater()
    await load(A)
    loader.expireWhole()
    await load()
    expect(loadMock).toHaveBeenCalledTimes(1)

    await answer(patch('old'))
    await load()

    expect(loadMock).toHaveBeenCalledTimes(2)
    expect(loader.diffOf('a.ts')?.additionLines).toEqual(['one\n', 'TWO\n'])
  })

  it('reads the parts of a long file again only once the list has their new places', async () => {
    const { loader, load } = setup()
    const part = partPiece(PART, 1)
    const piece = { ...part, id: part.file.path }
    await load(piece)

    loader.expireWhole()
    loader.follow(listOf(piece))
    await load()
    expect(loadMock).toHaveBeenCalledTimes(1)
    const moved = { ...piece, file: { ...piece.file }, part: { ...PART, lines: 12 } }
    loader.follow(listOf(moved))
    await load()

    expect(loadMock).toHaveBeenLastCalledWith(SCOPE, moved)
    expect(loadMock).toHaveBeenCalledTimes(2)
  })

  it('ignores the old place of a part that moved while it was being read', async () => {
    const { loader, load, events } = setup()
    const answer = answerLater()
    const piece = { ...partPiece(PART, 1), id: 'long.json' }
    await load(piece)
    loader.follow(listOf({ ...piece, file: { ...piece.file }, part: { ...PART, lines: 12 } }))

    await answer(patch('old'))

    expect(events.loaded).not.toHaveBeenCalled()
    await load()
    expect(loader.isReady('long.json')).toBe(true)
  })

  it.each([
    { name: 'leaves a whole file alone', over: {}, reads: 1 },
    { name: 'reads a renamed file again', over: { oldPath: 'was.ts' }, reads: 2 },
  ])('$name when the list was read again', async ({ over, reads }) => {
    const { loader, load } = setup()
    await load(A)

    loader.follow(listOf(onePiece(listed('a.ts', over))))
    await load()

    expect(loadMock).toHaveBeenCalledTimes(reads)
    expect(loader.ids()).toEqual(['a.ts'])
  })

  it.each([
    { name: 'are no longer listed', list: listOf() },
    { name: 'were viewed', list: listOf({ ...A, viewed: true }) },
  ])('lets go of pieces that $name', async ({ list }) => {
    const { loader, load } = setup()
    await load(A)

    loader.follow(list)

    expect(loader.ids()).toEqual([])
  })
})
