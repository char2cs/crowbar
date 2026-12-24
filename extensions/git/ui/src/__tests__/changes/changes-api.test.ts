import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  clearViewed,
  commitChanges,
  getChanges,
  getViewed,
  markViewed,
  mergeIntoParent,
  setMergeStrategy,
} from '@/changes/changes-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

const MARKS = [
  { path: 'a.ts', signature: 'M||1|0' },
  { path: 'b.ts', signature: 'A||2|0' },
]

beforeEach(() => {
  requestMock.mockReset()
})

describe('changes api', () => {
  it('reads the status of the folder through git.status', async () => {
    const status = { branch: 'feature', files: [] }
    requestMock.mockResolvedValueOnce(status)
    await expect(getChanges('f1')).resolves.toBe(status)
    expect(requestMock).toHaveBeenCalledWith('git.status', { workspace: 'f1' })
  })

  it('reads the viewed marks through git.viewed, none as empty', async () => {
    requestMock.mockResolvedValueOnce({ 'a.ts': 's' })
    await expect(getViewed('f1')).resolves.toEqual({ 'a.ts': 's' })
    requestMock.mockResolvedValueOnce(null)
    await expect(getViewed('f1')).resolves.toEqual({})
    expect(requestMock).toHaveBeenCalledWith('git.viewed', { workspace: 'f1' })
  })

  it.each([
    ['marks', markViewed, { mark: MARKS }],
    ['clears', clearViewed, { clear: ['a.ts', 'b.ts'] }],
  ])(
    '%s the files through git.viewed and returns the marks now stored',
    async (_name, call, edit) => {
      requestMock.mockResolvedValueOnce({ 'a.ts': 'M||1|0' })
      await expect(call('f1', MARKS)).resolves.toEqual({ 'a.ts': 'M||1|0' })
      expect(requestMock).toHaveBeenCalledWith('git.viewed', { workspace: 'f1', ...edit })
      requestMock.mockResolvedValueOnce(null)
      await expect(call('f1', MARKS)).resolves.toEqual({})
    },
  )

  it.each([
    [
      'commits the chosen paths',
      () => commitChanges('f1', { message: 'fix', paths: ['a.ts'], skipped: ['b.ts'] }),
      'git.commit',
      { workspace: 'f1', message: 'fix', paths: ['a.ts'], skipped: ['b.ts'] },
    ],
    [
      'stores the strategy',
      () => setMergeStrategy('f1', 'squash'),
      'git.set-merge-strategy',
      { workspace: 'f1', strategy: 'squash' },
    ],
  ])('%s', async (_name, call, action, values) => {
    requestMock.mockResolvedValueOnce(null)
    await call()
    expect(requestMock).toHaveBeenCalledWith(action, values)
  })

  it('merges through git.merge and returns the outcome', async () => {
    requestMock.mockResolvedValueOnce({ conflictsPending: true })
    await expect(mergeIntoParent('f1')).resolves.toEqual({ conflictsPending: true })
    expect(requestMock).toHaveBeenCalledWith('git.merge', { workspace: 'f1' })
  })
})
