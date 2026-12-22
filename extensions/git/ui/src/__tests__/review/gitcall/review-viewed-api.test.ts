import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getViewed, setViewed } from '@/review/gitcall/review-viewed-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

const files = [
  { path: 'a.ts', signature: 'M||1|0' },
  { path: 'b.ts', signature: 'A||2|0' },
]

beforeEach(() => {
  requestMock.mockReset()
})

describe('review-viewed-api', () => {
  it('getViewed reads the marks through git.viewed, none as empty', async () => {
    requestMock.mockResolvedValueOnce({ 'a.ts': 'M||1|0' })
    await expect(getViewed('ws-1')).resolves.toEqual({ 'a.ts': 'M||1|0' })
    expect(requestMock).toHaveBeenCalledWith('git.viewed', { workspace: 'ws-1' })

    requestMock.mockResolvedValueOnce(null)
    await expect(getViewed('ws-1')).resolves.toEqual({})
  })

  it.each([
    ['marks', true, { mark: files }],
    ['clears', false, { clear: ['a.ts', 'b.ts'] }],
  ])('setViewed %s the files and returns the marks now stored', async (_name, viewed, edit) => {
    requestMock.mockResolvedValueOnce({ 'a.ts': 'M||1|0' })

    const marks = await setViewed('ws-1', { files, viewed })

    expect(requestMock).toHaveBeenCalledWith('git.viewed', { workspace: 'ws-1', ...edit })
    expect(marks).toEqual({ 'a.ts': 'M||1|0' })
  })
})
