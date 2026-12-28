import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { searchReviewDiff } from '@/review/search/query/search-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

beforeEach(() => {
  requestMock.mockReset()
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
