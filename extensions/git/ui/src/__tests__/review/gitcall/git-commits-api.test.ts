import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getGitLog } from '@/review/gitcall/git-commits-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

beforeEach(() => {
  requestMock.mockReset()
})

describe('getGitLog', () => {
  it.each([
    ['defaults', [], { limit: 50, skip: 0 }],
    ['a page', [20, 40], { limit: 20, skip: 40 }],
  ])('asks git.log with %s', async (_name, page, args) => {
    requestMock.mockResolvedValueOnce([])

    await getGitLog('ws-1', ...(page as [number, number] | []))

    expect(requestMock).toHaveBeenCalledWith('git.log', { workspace: 'ws-1', ...args })
  })

  it('returns the commits', async () => {
    const commit = { hash: 'a1', shortHash: 'a', message: 'm', author: 'me', date: 'd' }
    requestMock.mockResolvedValueOnce([commit])

    await expect(getGitLog('ws-1')).resolves.toEqual([commit])
  })

  it('returns no commits when the log cannot be read', async () => {
    requestMock.mockRejectedValueOnce(new Error('no repository'))

    await expect(getGitLog('ws-1')).resolves.toEqual([])
  })
})
