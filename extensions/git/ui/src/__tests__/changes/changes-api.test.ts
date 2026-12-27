import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { commitChanges, getChanges, mergeIntoParent, setMergeStrategy } from '@/changes/changes-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

function names(prefix: string, count: number): string[] {
  return Array.from({ length: count }, (_, at) => `${prefix}${at}`)
}

beforeEach(() => {
  requestMock.mockReset()
  requestMock.mockResolvedValue(null)
})

describe('changes api', () => {
  it('reads the status of the folder through git.status', async () => {
    const status = { branch: 'feature' }
    requestMock.mockResolvedValueOnce(status)
    await expect(getChanges('f1')).resolves.toBe(status)
    expect(requestMock).toHaveBeenCalledWith('git.status', { workspace: 'f1' })
  })

  it.each([
    {
      name: 'stores the strategy',
      call: () => setMergeStrategy('f1', 'squash'),
      sent: ['git.set-merge-strategy', { workspace: 'f1', strategy: 'squash' }],
    },
    {
      name: 'merges through git.merge',
      call: () => mergeIntoParent('f1'),
      sent: ['git.merge', { workspace: 'f1' }],
    },
    {
      name: 'commits the chosen files in one request',
      call: () => commitChanges('f1', { message: 'fix', paths: ['a.ts'], skipped: ['b.ts'] }),
      sent: ['git.commit', { workspace: 'f1', message: 'fix', paths: ['a.ts'], skipped: ['b.ts'] }],
    },
  ])('$name', async ({ call, sent }) => {
    requestMock.mockResolvedValueOnce({ conflictsPending: true })
    await expect(call()).resolves.toBeUndefined()
    expect(requestMock.mock.calls).toEqual([sent])
  })

  it('stages a very large commit in pieces, what is left out first', async () => {
    await commitChanges('f1', {
      message: 'fix',
      paths: names('a', 10_001),
      skipped: names('s', 5_001),
    })

    const sent = requestMock.mock.calls.map(([action, values]) => {
      const { paths, skipped } = values as { paths: string[]; skipped: string[] }
      return [action, paths.length, skipped.length]
    })
    expect(sent).toEqual([
      ['git.stage', 0, 5_000],
      ['git.stage', 5_000, 0],
      ['git.stage', 5_000, 0],
      ['git.commit', 1, 1],
    ])
  })

  it('does not commit when a piece could not be staged', async () => {
    requestMock.mockRejectedValueOnce(new Error('locked'))

    const commit = commitChanges('f1', { message: 'fix', paths: names('a', 5_001), skipped: [] })

    await expect(commit).rejects.toThrow('locked')
    expect(requestMock).toHaveBeenCalledTimes(1)
  })
})
