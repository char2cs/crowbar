import { beforeEach, expect, it, vi } from 'vitest'
import { runAction } from '@/lib/api/extension/run-action'

const fetched = vi.hoisted(() => ({ apiFetch: vi.fn() }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: fetched.apiFetch }))
vi.mock('@/lib/host/host-resolve', () => ({ hostIdForProject: () => 'local' }))

beforeEach(() => fetched.apiFetch.mockReset())

const sent = () => {
  const [path, init] = fetched.apiFetch.mock.calls[0] as [string, RequestInit]
  return { path, headers: init.headers, body: JSON.parse(init.body as string) as unknown }
}

it('names only the target and the values a call has', async () => {
  fetched.apiFetch.mockResolvedValue({ value: 'done' })

  const answer = await runAction({
    extensionId: 'git',
    action: 'git.lock',
    origin: 'user',
    spaceId: 's1',
    folderId: 'f1',
  })

  expect(answer).toEqual({ value: 'done' })
  expect(sent()).toEqual({
    path: '/v1/ext/git/action',
    headers: { 'Content-Type': 'application/json' },
    body: { id: 'git.lock', origin: 'user', spaceId: 's1', folderId: 'f1' },
  })
})

it('carries its operation as the key and both consents', async () => {
  await runAction({
    extensionId: 'git',
    action: 'git.discard',
    origin: 'user',
    spaceId: 's1',
    threadId: 't1',
    values: { path: 'a.go' },
    operationId: 'op-1',
    consent: 'discard-work-at-risk',
    resumeConsent: 'keep-work-at-risk',
  })

  expect(sent()).toEqual({
    path: '/v1/ext/git/action',
    headers: { 'Content-Type': 'application/json', 'Idempotency-Key': 'op-1' },
    body: {
      id: 'git.discard',
      origin: 'user',
      spaceId: 's1',
      threadId: 't1',
      values: { path: 'a.go' },
      consent: 'discard-work-at-risk',
      resumeConsent: 'keep-work-at-risk',
    },
  })
})
