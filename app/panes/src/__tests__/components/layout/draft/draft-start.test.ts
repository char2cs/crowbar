import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { startDraftThread } from '@/components/layout/draft/draft-start'
import { ApiError } from '@/lib/errors/problem/api-error'
import { UnreachableError } from '@/lib/errors/unreachable-error'
import { filesBaseForWorkspace } from '@/lib/workspace/capability-url'
import { pickForDraft, useDraftPick } from '@/features/agent/composer/draft/persist/draft-pick'
import { setFooterValue } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { chatStore } from '@/features/agent/stores/chat-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { deferred } from '@/__tests__/__fixtures__/deferred'

const calls = vi.hoisted(() => ({
  apiFetch: vi.fn(),
  enabledProvider: vi.fn(),
  readUnreadHostProviders: vi.fn(),
}))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: calls.apiFetch }))
vi.mock('@/lib/host/host-resolve', () => ({
  chatHostOf: () => null,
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
    sent: 'hello',
    footers,
    choice: { model: 'opus', effort: 'high', permissionLevel: 'guarded' },
    onCreated,
    ...over,
  })

beforeEach(() => {
  vi.clearAllMocks()
  calls.readUnreadHostProviders.mockReturnValue(null)
  calls.enabledProvider.mockReturnValue({ id: 'claude', enabled: true })
  calls.apiFetch.mockResolvedValue({ id: 'x' })
  vi.spyOn(console, 'error').mockImplementation(() => {})
  resetChatStore()
  resetWindowPaneStoreForTests()
  localStorage.clear()
  seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
})

const pane = () => windowPaneStore.getState().panes.p1
const sentId = () => String(JSON.parse(calls.apiFetch.mock.calls[0]?.[1].body as string).id)
const sentTexts = (chatId: string) =>
  (chatStore.getState().sending[chatId] ?? []).map((item) => item.text)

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
      model: 'opus',
      effort: 'high',
      permissionLevel: 'guarded',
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

  it('draws the sent prompt on the new thread before the daemon answers', async () => {
    const answer = deferred<unknown>()
    calls.apiFetch.mockReturnValue(answer.promise)
    const started = start()

    const id = String(pane()?.chatId)
    expect(id).not.toBe('draft-1')
    expect(sentTexts(id)).toEqual(['hello'])

    answer.resolve({ id })
    await started
    expect(sentId()).toBe(id)
    expect(pane()?.chatId).toBe(id)
  })

  it('places the pane where the prompt asked as the new thread takes it', async () => {
    await start({ placement: 'pip' })

    expect(pane()).toMatchObject({ chatId: sentId(), placement: 'pip' })
  })

  it('leaves a pane bound for picture-in-picture on its draft until the thread exists', async () => {
    const answer = deferred<unknown>()
    calls.apiFetch.mockReturnValue(answer.promise)
    const started = start({ placement: 'pip' })

    await vi.waitFor(() => expect(calls.apiFetch).toHaveBeenCalled())
    expect(pane()?.chatId).toBe('draft-1')
    expect(pane()?.placement).toBeUndefined()

    answer.reject(new Error('refused'))
    await started
    expect(pane()?.chatId).toBe('draft-1')
    expect(pane()?.placement).toBeUndefined()
  })

  it('takes the pane back to its draft when the create is refused', async () => {
    calls.apiFetch.mockRejectedValue(new Error('refused'))

    await start()

    expect(pane()?.chatId).toBe('draft-1')
    expect(pane()?.draft).toEqual({
      spaceId: 's 1',
      folderId: 'f1',
      parentThreadId: 't1',
      mode: 'new',
    })
    expect(sentTexts(sentId())).toEqual([])
  })

  it('brings back to the draft what was typed on a thread the daemon then refused', async () => {
    const answer = deferred<unknown>()
    calls.apiFetch.mockReturnValue(answer.promise)
    const started = start()
    writeDraft(String(pane()?.chatId), 'typed ahead')

    answer.reject(new Error('refused'))
    await started

    expect(readDraft('draft-1')).toBe('typed ahead')
  })

  it('leaves a pane that has moved on where it is when the create is refused', async () => {
    const answer = deferred<unknown>()
    calls.apiFetch.mockReturnValue(answer.promise)
    const started = start()
    windowPaneStore.getState().paneActions.retargetPane('p1', 'other', null)

    answer.reject(new Error('refused'))
    await started

    expect(pane()?.chatId).toBe('other')
  })

  it('asks for the provider of the prompt, once the host list is read', async () => {
    calls.readUnreadHostProviders.mockReturnValue(Promise.resolve(true))
    await start({ providerId: 'codex' })
    expect(calls.enabledProvider).toHaveBeenCalledExactlyOnceWith('s 1', 'codex')
  })
})

describe('the text a new thread was started with', () => {
  const unanswered = () => {
    const answer = deferred<unknown>()
    calls.apiFetch.mockReturnValue(answer.promise)
    writeDraft('draft-1', 'typed')
    const started = start({ presentation: 'terminal', prompt: '', sent: '' })
    return { answer, started, id: String(pane()?.chatId) }
  }

  it('stays in the draft store while the create is unanswered', async () => {
    const { answer, started } = unanswered()
    expect(readDraft('draft-1')).toBe('typed')
    answer.resolve({})
    await started
  })

  it('moves to the new chat once accepted, leaving what was typed after the press', async () => {
    const { answer, started, id } = unanswered()
    writeDraft('draft-1', 'typed and later')
    answer.resolve({})
    await started
    expect(readDraft(id)).toBe('typed')
    expect(readDraft('draft-1')).toBe('and later')
  })

  it('is found under the draft after a refusal, newer text first, though no pane shows it', async () => {
    const { answer, started, id } = unanswered()
    windowPaneStore.getState().paneActions.retargetPane('p1', 'other', null)
    writeDraft(id, 'newer')
    answer.reject(new Error('refused'))
    await started
    expect(readDraft('draft-1')).toBe('newer\n\ntyped')
  })
})

describe('a first message sent again after it failed', () => {
  const idOf = (call: number) =>
    String(JSON.parse(calls.apiFetch.mock.calls[call]?.[1].body as string).id)
  const lost = new UnreachableError('gone')

  it.each([
    ['the answer got lost', lost, {}, true],
    ['the host went away', new ApiError('gone', 503, 'host_unreachable'), {}, true],
    ['the daemon refused it', new ApiError('no', 400, 'invalid_argument'), {}, false],
    ['the answer got lost, but it says something else now', lost, { prompt: 'other' }, false],
    ['the answer got lost, and the places came in only now', lost, { footers: [] }, true],
  ])('%s', async (_name, failure, over, isSameThread) => {
    calls.apiFetch.mockRejectedValueOnce(failure)
    await start()

    await start(over)

    expect(idOf(1) === idOf(0)).toBe(isSameThread)
    expect(onCreated).toHaveBeenCalledExactlyOnceWith(idOf(1))
  })

  it.each([
    ['is the same thread after a restart', () => {}, true],
    [
      'is another thread once another place is picked',
      () => setFooterValue('draft-1', 'git', 'where', 'branch'),
      false,
    ],
  ])('%s', async (_name, change, isSameThread) => {
    pickForDraft('draft-1', { model: 'opus' })
    setFooterValue('draft-1', 'git', 'where', 'worktree')
    calls.apiFetch.mockImplementationOnce(() => new Promise(() => {}))
    void start()
    await vi.waitFor(() => expect(calls.apiFetch).toHaveBeenCalledOnce())
    windowPaneStore.getState().paneActions.retargetPane('p1', 'draft-1', null)
    expect(renderHook(() => useDraftPick('draft-1')).result.current.model).toBe('opus')
    change()

    await start()

    expect(idOf(1) === idOf(0)).toBe(isSameThread)
  })

  it('starts another thread with the same words once the first one is there', async () => {
    await start()
    windowPaneStore.getState().paneActions.retargetPane('p1', 'draft-1', null)
    await start()
    expect(idOf(1)).not.toBe(idOf(0))
  })
})
