import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getExcerpt, getFileSides, getPatch } from '@/review/gitcall/patch-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

beforeEach(() => {
  requestMock.mockReset()
})

const NAMES = [
  { name: 'no old path', oldPath: undefined, extra: {} },
  { name: 'an old path equal to the path', oldPath: 'a.ts', extra: {} },
  { name: 'a renamed file', oldPath: 'old.ts', extra: { oldPath: 'old.ts' } },
]

describe('getPatch', () => {
  it.each(NAMES)('asks for a patch with $name', async ({ oldPath, extra }) => {
    const answer = { text: 'diff', whole: true, next: 0 }
    requestMock.mockResolvedValueOnce(answer)

    const patch = await getPatch({ wsId: 'ws-1' }, { path: 'a.ts', oldPath }, { maxLines: 9 })

    expect(patch).toEqual(answer)
    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      view: 'patch',
      path: 'a.ts',
      maxLines: 9,
      ...extra,
    })
  })

  it('asks for a later piece of a patch of a commit', async () => {
    requestMock.mockResolvedValueOnce({ text: '', whole: false, next: 0 })

    await getPatch({ wsId: 'ws-1', commit: 'abc' }, { path: 'a.ts' }, { offset: 40 })

    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      commit: 'abc',
      view: 'patch',
      path: 'a.ts',
      offset: 40,
    })
  })
})

describe('getFileSides', () => {
  it.each(NAMES)('asks for both sides with $name', async ({ oldPath, extra }) => {
    requestMock.mockResolvedValueOnce({ old: null, new: 'created' })

    const sides = await getFileSides({ wsId: 'ws-1' }, { path: 'a.ts', oldPath })

    expect(sides).toEqual({ old: null, new: 'created' })
    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      view: 'sides',
      path: 'a.ts',
      ...extra,
    })
  })
})

describe('getExcerpt', () => {
  it('asks for the lines around a place in a file', async () => {
    requestMock.mockResolvedValueOnce({ text: '@@ -1 +1 @@' })

    const place = { side: 'new', startLine: 3, line: 5 } as const

    await expect(getExcerpt({ wsId: 'ws-1' }, 'a.ts', place)).resolves.toBe('@@ -1 +1 @@')
    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      view: 'excerpt',
      path: 'a.ts',
      ...place,
    })
  })
})
