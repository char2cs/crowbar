import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { onePiece, partPiece } from '@/__tests__/__fixtures__/piece'
import { loadPiece, MOST_LINES } from '@/review/window/load/load-piece'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

const PART = { offset: 0, lines: 30, oldStart: 1, newStart: 1, context: 4, added: 10, removed: 6 }

const LATER = { ...PART, offset: 100 }

const RENAMED = onePiece(listed('a.ts', { oldPath: 'was.ts' }))

const NEW = onePiece(listed('new.json'))

const MEASURED = listed('new.json', { parts: [PART, { ...PART, offset: 30 }] })

function patch(text: string, next = 0, whole = false) {
  return { text, next, whole }
}

function measured(file: object) {
  return { files: [file], next: null }
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('loadPiece', () => {
  it.each([
    {
      name: 'reads a file in one request, under both of its names',
      piece: RENAMED,
      answers: [patch('patch', 0, true)],
      asked: [{ view: 'patch', path: 'a.ts', oldPath: 'was.ts', maxLines: MOST_LINES }],
      loaded: { text: 'patch', whole: true },
    },
    {
      name: 'has a file measured that turns out to be long',
      piece: NEW,
      answers: [patch('start', 10_000), measured(MEASURED)],
      asked: [{ view: 'patch' }, { view: 'file', path: 'new.json' }],
      loaded: { measured: MEASURED },
    },
    {
      name: 'reads on when a file is only a little too long to be cut',
      piece: NEW,
      answers: [patch('start;', 10_000), measured(NEW.file), patch('end')],
      asked: [{ view: 'patch' }, { view: 'file' }, { view: 'patch', offset: 10_000 }],
      loaded: { text: 'start;end', whole: false },
    },
    {
      name: 'reads exactly the lines of the first part',
      piece: partPiece(PART, 1),
      answers: [patch('patch', 30)],
      asked: [{ offset: 0, maxLines: 30 }],
      loaded: { text: 'patch', whole: false },
    },
    {
      name: 'reads a later part in as many answers as git needs',
      piece: partPiece(LATER, 2),
      answers: [patch('@@ one', 110), patch('@@ two', 130)],
      asked: [
        { offset: 100, maxLines: 30 },
        { offset: 110, maxLines: 20 },
      ],
      loaded: { text: 'diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ one@@ two', whole: false },
    },
  ])('$name', async ({ piece, answers, asked, loaded }) => {
    answers.forEach((answer) => requestMock.mockResolvedValueOnce(answer))

    expect(await loadPiece({ wsId: 'w', commit: 'c1' }, piece)).toEqual(loaded)

    const inScope = asked.map((args) => ({ workspace: 'w', commit: 'c1', ...args }))
    expect(requestMock.mock.calls.map(([, args]) => args)).toMatchObject(inScope)
  })
})
