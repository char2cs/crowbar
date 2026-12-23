import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { postAction } from '@/features/extension-page/frame/session/page-actions'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import {
  actionAnswer,
  daemonAnswer,
  gitOwner,
} from '@/__tests__/__fixtures__/extension-page/git-extension'

const fetched = vi.fn<typeof fetch>()
const ask = (values: unknown = { path: 'a' }) =>
  postAction(gitOwner, { action: 'git.diff', origin: 'page', values })

beforeEach(() => {
  resetEntities()
  fetched.mockReset()
  vi.stubGlobal('fetch', fetched)
})
afterEach(() => vi.unstubAllGlobals())

describe('postAction', () => {
  it('posts to its own extension with the host’s ids and the given origin', async () => {
    fetched.mockImplementation(() => actionAnswer(undefined, '{"n":1}'))
    await expect(ask()).resolves.toEqual({ result: { n: 1 }, then: undefined })
    const [url, init] = fetched.mock.calls[0]
    expect(url).toBe('/v1/ext/git/action')
    expect(JSON.parse(init!.body as string)).toEqual({
      id: 'git.diff',
      origin: 'page',
      spaceId: 's1',
      threadId: 't1',
      values: { path: 'a' },
    })
  })

  it.each([
    ['needs_approval', 403, 'NeedsApproval'],
    ['host_unreachable', 502, 'Unavailable'],
    ['daemon_unavailable', 503, 'Unavailable'],
    ['forbidden', 403, 'PermissionDenied'],
    ['invalid_argument', 400, 'InvalidParams'],
    ['unavailable', 503, 'Unavailable'],
    ['conflict', 409, 'Rejected'],
  ])('answers a %s refusal as %s', async (code, status, rpc) => {
    fetched.mockImplementation(() => daemonAnswer(status, { success: false, error: 'no', code }))
    await expect(ask()).resolves.toEqual({ error: { code: rpc, message: 'no' } })
  })

  it('answers an offline host as unavailable', async () => {
    fetched.mockImplementation(() => Promise.reject(new TypeError('offline')))
    await expect(ask(null)).resolves.toMatchObject({ error: { code: 'Unavailable' } })
  })

  it('rejects an answer it cannot read', async () => {
    fetched.mockImplementation(() => actionAnswer(undefined, '{'))
    await expect(ask()).resolves.toMatchObject({ error: { code: 'Rejected' } })
  })
})
