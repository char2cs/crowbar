import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  getReviewFileSides,
  getReviewOutline,
  getReviewPatch,
  searchReviewDiff,
} from '@/review/gitcall/review-window-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

beforeEach(() => {
  requestMock.mockReset()
})

describe('getReviewOutline', () => {
  it('asks git.diff for the outline and returns the files', async () => {
    const hunks = [{ oldStart: 1, oldLines: 4, newStart: 1, newLines: 9 }]
    requestMock.mockResolvedValueOnce([
      { path: 'src/a.ts', hunks, isPartial: false, isBinary: false },
    ])

    const outline = await getReviewOutline({ wsId: 'ws-1' })

    expect(requestMock).toHaveBeenCalledWith('git.diff', { workspace: 'ws-1', view: 'outline' })
    expect(outline).toEqual([{ path: 'src/a.ts', hunks, isPartial: false, isBinary: false }])
  })

  it('scopes the outline to a commit', async () => {
    requestMock.mockResolvedValueOnce([])

    await getReviewOutline({ wsId: 'ws-1', commit: 'abc123' })

    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      commit: 'abc123',
      view: 'outline',
    })
  })

  it('carries oldPath for a rename', async () => {
    requestMock.mockResolvedValueOnce([
      { path: 'new.ts', oldPath: 'old.ts', hunks: [], isPartial: false, isBinary: false },
    ])

    expect((await getReviewOutline({ wsId: 'ws-1' }))[0].oldPath).toBe('old.ts')
  })

  it('normalises null hunks to [] (binary file)', async () => {
    requestMock.mockResolvedValueOnce([
      { path: 'logo.png', hunks: null, isPartial: false, isBinary: true },
    ])

    const outline = await getReviewOutline({ wsId: 'ws-1' })

    expect(outline[0].hunks).toEqual([])
    expect(outline[0].isBinary).toBe(true)
  })

  it('returns [] when the answer carries no files', async () => {
    requestMock.mockResolvedValueOnce(null)

    await expect(getReviewOutline({ wsId: 'ws-1' })).resolves.toEqual([])
  })

  it('keeps the partial flag so the last hunk is not taken as the end of the file', async () => {
    requestMock.mockResolvedValueOnce([
      {
        path: 'monster.js',
        hunks: [{ oldStart: 1, oldLines: 0, newStart: 1, newLines: 420000 }],
        isPartial: true,
        isBinary: false,
      },
    ])

    expect((await getReviewOutline({ wsId: 'ws-1' }))[0].isPartial).toBe(true)
  })
})

describe('getReviewPatch', () => {
  it.each([
    ['no limit', undefined, { workspace: 'ws-1', view: 'patch', path: 'src/x.ts' }],
    ['a line limit', 500, { workspace: 'ws-1', view: 'patch', path: 'src/x.ts', maxLines: 500 }],
  ])('asks git.diff for the patch with %s', async (_name, maxLines, args) => {
    requestMock.mockResolvedValueOnce({ text: 'diff', lines: 1, truncated: false })

    await getReviewPatch({ wsId: 'ws-1' }, 'src/x.ts', maxLines)

    expect(requestMock).toHaveBeenCalledWith('git.diff', args)
  })

  it('names both sides of a renamed file', async () => {
    requestMock.mockResolvedValueOnce({ text: 'diff', lines: 1, truncated: false, whole: false })

    await getReviewPatch({ wsId: 'ws-1' }, 'new.ts', undefined, 'old.ts')

    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      view: 'patch',
      path: 'new.ts',
      oldPath: 'old.ts',
    })
  })

  it.each([false, true])('returns the patch text with truncated=%s', async (truncated) => {
    requestMock.mockResolvedValueOnce({
      text: '@@ -1 +1 @@\n-a\n+b\n',
      lines: 3,
      truncated,
      whole: !truncated,
    })

    await expect(getReviewPatch({ wsId: 'ws-1' }, 'x.ts')).resolves.toEqual({
      patch: '@@ -1 +1 @@\n-a\n+b\n',
      truncated,
      whole: !truncated,
    })
  })

  it('joins the pieces of a patch that is too large for one answer', async () => {
    requestMock
      .mockResolvedValueOnce({ text: 'a\n', lines: 1, truncated: true, whole: false, next: 1 })
      .mockResolvedValueOnce({ text: 'b\n', lines: 1, truncated: true, whole: false, next: 2 })
      .mockResolvedValueOnce({ text: 'c\n', lines: 1, truncated: false, whole: false, next: 0 })

    await expect(getReviewPatch({ wsId: 'ws-1' }, 'x.ts', 0)).resolves.toEqual({
      patch: 'a\nb\nc\n',
      truncated: false,
      whole: false,
    })
    expect(requestMock.mock.calls.map(([, args]) => (args as { offset?: number }).offset)).toEqual([
      undefined,
      1,
      2,
    ])
  })

  it('leaves the rest of a patch for later when it asked for a number of lines', async () => {
    requestMock.mockResolvedValueOnce({ text: 'a\n', lines: 1, truncated: true, next: 1 })

    await expect(getReviewPatch({ wsId: 'ws-1' }, 'x.ts', 1)).resolves.toMatchObject({
      patch: 'a\n',
      truncated: true,
    })
    expect(requestMock).toHaveBeenCalledTimes(1)
  })

  it('scopes the patch to a commit', async () => {
    requestMock.mockResolvedValueOnce({ text: '', lines: 0, truncated: false })

    await getReviewPatch({ wsId: 'ws-1', commit: 'abc' }, 'x.ts')

    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      commit: 'abc',
      view: 'patch',
      path: 'x.ts',
    })
  })
})

describe('getReviewFileSides', () => {
  it.each([
    ['no old path', undefined, {}],
    ['an old path equal to the path', 'a.ts', {}],
    ['a renamed file', 'old.ts', { oldPath: 'old.ts' }],
  ])('asks git.diff for the sides with %s', async (_name, oldPath, extra) => {
    requestMock.mockResolvedValueOnce({ old: 'a', new: 'b' })

    const sides = await getReviewFileSides({ wsId: 'ws-1' }, 'a.ts', oldPath)

    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      view: 'sides',
      path: 'a.ts',
      ...extra,
    })
    expect(sides).toEqual({ old: 'a', new: 'b' })
  })

  it('keeps a missing side as null', async () => {
    requestMock.mockResolvedValueOnce({ old: null, new: 'created' })

    await expect(getReviewFileSides({ wsId: 'ws-1' }, 'a.ts')).resolves.toEqual({
      old: null,
      new: 'created',
    })
  })
})

describe('searchReviewDiff', () => {
  it.each([
    ['no options', undefined, {}],
    ['regex and case', { regex: true, caseSensitive: true }, { regex: true, caseSensitive: true }],
    ['off flags', { regex: false, caseSensitive: false }, {}],
  ])('asks git.review-search with %s', async (_name, opts, extra) => {
    requestMock.mockResolvedValueOnce({ hits: [], truncated: false })

    await searchReviewDiff({ wsId: 'ws-1' }, 'needle', opts)

    expect(requestMock).toHaveBeenCalledWith('git.review-search', {
      workspace: 'ws-1',
      query: 'needle',
      ...extra,
    })
  })

  it('returns the hits and the truncation flag', async () => {
    const hit = { path: 'a.ts', side: 'new', lineNumber: 3, preview: 'needle' }
    requestMock.mockResolvedValueOnce({ hits: [hit], truncated: true })

    await expect(searchReviewDiff({ wsId: 'ws-1' }, 'needle')).resolves.toEqual({
      hits: [hit],
      truncated: true,
    })
  })

  it('treats null hits as none', async () => {
    requestMock.mockResolvedValueOnce({ hits: null, truncated: false })

    await expect(searchReviewDiff({ wsId: 'ws-1' }, 'x')).resolves.toEqual({
      hits: [],
      truncated: false,
    })
  })
})
