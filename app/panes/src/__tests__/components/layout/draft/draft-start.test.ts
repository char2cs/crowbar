import { beforeEach, describe, expect, it, vi } from 'vitest'
import { startDraftThread } from '@/components/layout/draft/draft-start'
import { filesBaseForWorkspace } from '@/lib/workspace/capability-url'

const calls = vi.hoisted(() => ({
  apiFetch: vi.fn(),
  enabledProvider: vi.fn(),
  readUnreadHostProviders: vi.fn(),
}))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: calls.apiFetch }))
vi.mock('@/lib/host/host-resolve', () => ({
  hostIdForProject: () => 'local',
  hostIdForWorkspace: () => 'local',
}))
vi.mock('@/components/layout/action/thread-create', () => ({
  enabledProvider: calls.enabledProvider,
  readUnreadHostProviders: calls.readUnreadHostProviders,
}))

const draft = {
  paneId: 'p1',
  draftId: 'draft-1',
  spaceId: 's 1',
  folderId: 'f1',
  parentThreadId: 't1',
  mode: 'new',
} as const
const footers = [{ ext: 'git', submit: 'git.create', values: { where: 'worktree' } }]
const onCreated = vi.fn().mockResolvedValue(undefined)
const start = (over = {}) =>
  startDraftThread({
    draft,
    providerId: 'claude',
    presentation: 'chat',
    prompt: 'hello',
    footers,
    onCreated,
    ...over,
  })

beforeEach(() => {
  vi.clearAllMocks()
  calls.readUnreadHostProviders.mockReturnValue(null)
  calls.enabledProvider.mockReturnValue({ id: 'claude', enabled: true })
  calls.apiFetch.mockResolvedValue({ id: 'x' })
  vi.spyOn(console, 'error').mockImplementation(() => {})
})

describe('startDraftThread', () => {
  it('posts the folder, parent, prompt and footer values to the space and hands over the new id', async () => {
    await start()

    const [path, init] = calls.apiFetch.mock.calls[0] as [string, RequestInit]
    const body = JSON.parse(init.body as string)
    expect(path).toBe('/v1/spaces/s%201/threads')
    expect(init.method).toBe('POST')
    expect(init.headers).toMatchObject({ 'Idempotency-Key': body.id })
    expect(body).toMatchObject({
      provider: 'claude',
      surface: 'chat',
      folder: 'f1',
      parentThreadId: 't1',
      prompt: 'hello',
      footers,
    })
    expect(onCreated).toHaveBeenCalledExactlyOnceWith(body.id)
    expect(filesBaseForWorkspace(body.id)).toBe(`/v1/threads/${body.id}/files`)
  })

  it.each([
    ['no provider is enabled', () => calls.enabledProvider.mockReturnValue(null)],
    [
      'the host list cannot be read',
      () => calls.readUnreadHostProviders.mockReturnValue(Promise.resolve(false)),
    ],
    ['the daemon refuses the create', () => calls.apiFetch.mockRejectedValue(new Error('refused'))],
  ])('hands nothing over when %s', async (_name, arrange) => {
    arrange()
    await start()
    expect(onCreated).not.toHaveBeenCalled()
  })

  it('asks for the provider of the prompt, once the host list is read', async () => {
    calls.readUnreadHostProviders.mockReturnValue(Promise.resolve(true))
    await start({ providerId: 'codex' })
    expect(calls.enabledProvider).toHaveBeenCalledExactlyOnceWith('s 1', 'codex')
  })
})
