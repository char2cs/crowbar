import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { getFilePage, getListedFile } from '@/listing/listing-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

beforeEach(() => {
  requestMock.mockReset()
})

describe('listing api', () => {
  it.each([
    { name: 'the first page', from: null, args: {} },
    {
      name: 'a later page',
      from: { path: 'b', untracked: true },
      args: { from: { path: 'b', untracked: true } },
    },
  ])('reads $name of the changed files', async ({ from, args }) => {
    const page = { files: [listed('b')], next: null }
    requestMock.mockResolvedValueOnce(page)

    expect(await getFilePage({ wsId: 'w' }, from)).toEqual(page)

    expect(requestMock).toHaveBeenCalledWith('git.diff', { workspace: 'w', view: 'files', ...args })
  })

  it.each([
    { name: 'a changed file', files: [listed('a')] },
    { name: 'a file that is not changed', files: [] },
  ])('reads $name on its own', async ({ files }) => {
    requestMock.mockResolvedValueOnce({ files, next: null })

    expect(await getListedFile({ wsId: 'w' }, 'a')).toBe(files.at(0))

    const args = { workspace: 'w', view: 'file', path: 'a' }
    expect(requestMock).toHaveBeenCalledWith('git.diff', args)
  })
})
