import { afterEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'
import type { PaneClient } from '@/sdk/pane/pane-client'
import { chatSession } from '@/entries/chat-pane/chat-session'
import { draftOfPane } from '@/components/layout/draft/draft-thread'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { NO_DRAFT } from '@/entries/document/draft-target'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import { takesFields } from '@/features/agent/composer/flow/flow-feed'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { flowSource } from '@/__tests__/__fixtures__/composer/flow-source'

const broken = vi.hoisted(() => ({ chatId: '' }))

vi.mock('@/entries/chat-pane/chat-pane-host', async () => {
  const { useStore } = await import('zustand')
  const { chatSession: session } = await import('@/entries/chat-pane/chat-session')
  function ChatPaneHost() {
    const chatId = useStore(session, (s) => s.chatId)
    if (chatId === broken.chatId) throw new Error('chat view failed')
    return <>{chatId}</>
  }
  return { ChatPaneHost }
})

const { ChatPaneMount } = await import('@/entries/chat-pane/chat-pane-mount')

const setParams = vi.fn()
const setState = vi.fn()
const flow = { question: 'What should happen?', submits: false }
const footers = [{ extensionId: 'git', fields: [], submit: 'git.create' }]
const noNotices: never[] = []
const mounted: Array<() => void> = []
let container = document.createElement('div')

function startedMount() {
  let deliver: (message: LifecycleMessage) => void = () => {}
  const onLifecycle = (listener: (message: LifecycleMessage) => void) => {
    deliver = listener
    return () => {}
  }
  const client = {
    onLifecycle,
    setParams,
    setState,
    ...flowSource(flow).client,
    newThreadFooters: () => footers,
    onNewThreadFooters: () => () => {},
    newThreadFooterState: () => ({ waiting: [], didNotAnswer: [] }),
    onNewThreadFooterState: () => () => {},
    retryNewThreadFooter: () => {},
    composerActionItems: () => [],
    onComposerActions: () => () => {},
    attachmentTypeItems: () => [],
    onAttachmentTypes: () => () => {},
    blockRendererItems: () => [],
    onBlockRenderers: () => () => {},
    onComposerAttach: () => () => {},
    slotAction: () => {},
    threadNotices: () => noNotices,
    onThreadNotices: () => () => {},
  } as unknown as PaneClient
  container = document.createElement('div')
  new ChatPaneMount(container, client).start()
  const send = (
    event: LifecycleMessage['event'],
    params: Record<string, string> = {},
    state: unknown = null,
  ) => deliver({ paneId: 'p1', event, params, state })
  mounted.push(() => send('destroy'))
  return send
}

afterEach(() => {
  mounted.splice(0).forEach((destroy) => destroy())
  setParams.mockReset()
  setState.mockReset()
  localStorage.clear()
  chatSession.setState(chatSession.getInitialState())
})

describe('ChatPaneMount', () => {
  it('shows the chat named by threadId on mount and follows activation', () => {
    const send = startedMount()
    send('mount', { threadId: 't1' })
    expect(chatSession.getState()).toEqual({
      chatId: 't1',
      active: false,
      surface: 'pane',
      awaiting: false,
    })
    send('activate')
    expect(chatSession.getState().active).toBe(true)
    send('deactivate')
    expect(chatSession.getState().active).toBe(false)
  })

  it.each(['park', 'destroy'] as const)('forgets the chat on %s', (event) => {
    const send = startedMount()
    send('mount', { threadId: 't1' })
    send(event)
    expect(chatSession.getState().chatId).toBeNull()
  })

  it.each([
    [{}, 'pane'],
    [{ surface: 'modal' }, 'modal'],
    [{ surface: 'welcome' }, 'welcome'],
    [{ surface: 'sideways' }, 'pane'],
  ])('reads the composer surface from the params %o, defaulting to pane', (params, surface) => {
    const send = startedMount()
    send('mount', { threadId: 'draft-1', ...params })
    expect(chatSession.getState().surface).toBe(surface)
  })

  it.each(['activate', 'deactivate'] as const)(
    'reads the params again on %s, so a chat that stops awaiting gets its buttons back',
    (event) => {
      const send = startedMount()
      send('mount', { threadId: 't1', surface: 'modal', awaiting: 'first-message' })
      expect(chatSession.getState()).toMatchObject({ surface: 'modal', awaiting: true })
      send(event, { threadId: 't1' })
      expect(chatSession.getState()).toMatchObject({ surface: 'pane', awaiting: false })
    },
  )

  it('refuses a mount without a threadId', () => {
    const send = startedMount()
    expect(() => send('mount')).toThrow(/threadId/)
  })

  it.each([
    [{}, NO_DRAFT],
    [
      { spaceId: 's1', folderId: 'f1', parentThreadId: 't1', mode: 'import' },
      { spaceId: 's1', folderId: 'f1', parentThreadId: 't1', mode: 'import' },
    ],
    [
      { spaceId: 's1', mode: 'sideways' },
      { ...NO_DRAFT, spaceId: 's1' },
    ],
  ])('reads the draft target from the params %o', (params, draft) => {
    const send = startedMount()
    send('mount', { threadId: 'draft-2', ...params })
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.draft).toEqual(draft)
  })

  it.each([
    ['a draft in the space it will be made in', { threadId: 'draft-3', spaceId: 's1' }, 's1'],
    ['a thread nowhere until its host lists it', { threadId: 't1' }, null],
  ])('seats %s', (_name, params, seat) => {
    const send = startedMount()
    send('mount', params)
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.workspaceId).toBe(seat)
  })

  it('feeds the new-thread footer from the shell while mounted and drops it on destroy', () => {
    const send = startedMount()
    send('mount', { threadId: 'draft-5' })
    expect(useFooterFeed.getState().footers).toEqual(footers)
    send('destroy')
    expect(useFooterFeed.getState().footers).toEqual([])
  })

  it('feeds the flow from the shell while mounted and drops it on destroy', () => {
    const send = startedMount()
    const draft = { ...NO_DRAFT, flow: { ext: 'w', id: 'new' } }
    send('mount', { threadId: 'draft-6' })
    expect(takesFields(draft)).toBe(true)
    send('destroy')
    expect(takesFields(draft)).toBe(false)
  })

  it.each(['mount', 'activate'] as const)(
    'puts the text filled in into an empty box on %s, once',
    (event) => {
      const send = startedMount()
      if (event === 'activate') send('mount', { threadId: 'draft-7', spaceId: 's1' })
      send(event, { threadId: 'draft-7', spaceId: 's1' }, { text: 'Look at step 2' })
      expect(readDraft('draft-7')).toBe('Look at step 2')
      expect(setState.mock.calls).toEqual([[null]])
    },
  )

  it.each([
    ['keeps what was typed and adds the text', 'mine', 'mine\n\nstep 2'],
    ['does not add it a second time', 'mine\n\nstep 2', 'mine\n\nstep 2'],
    [
      'adds it although what was typed holds it somewhere',
      'see step 2 too',
      'see step 2 too\n\nstep 2',
    ],
  ])('%s', (_name, typed, kept) => {
    writeDraft('draft-8', typed)
    startedMount()('mount', { threadId: 'draft-8', spaceId: 's1' }, { text: 'step 2' })
    expect(readDraft('draft-8')).toBe(kept)
  })

  it.each([
    ['no state', 'draft-9', null],
    ['a state without a text', 'draft-9', { scroll: 1 }],
    ['a text that is none', 'draft-9', { text: 7 }],
    ['a chat that is no draft', 't9', { text: 'step 2' }],
  ])('leaves the box and the state alone for %s', (_name, threadId, state) => {
    startedMount()('mount', { threadId }, state)
    expect(readDraft(threadId)).toBe('')
    expect(setState).not.toHaveBeenCalled()
  })

  it('takes up the flow a composer is repointed at while it stays open', () => {
    const send = startedMount()
    send('mount', { threadId: 'draft-10', spaceId: 's1' })
    send('activate', { threadId: 'draft-10', spaceId: 's1', flowExtension: 'w', flow: 'new' })
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.draft?.flow).toEqual({
      ext: 'w',
      id: 'new',
    })
  })

  it('has the chat on screen by the time it tells the shell the draft became that chat', async () => {
    const send = startedMount()
    send('mount', { threadId: 'draft-4', spaceId: 's1' })
    await vi.waitFor(() => expect(container.textContent).toBe('draft-4'))
    const onScreen: Array<string | null> = []
    setParams.mockImplementation(() => onScreen.push(container.textContent))

    windowPaneStore.getState().paneActions.retargetPane(ROOT_PANE_ID, 'c4', null)

    await vi.waitFor(() => expect(onScreen).toEqual(['c4']))
  })

  it('mounts a draft where its chat will be made and re-points the shell at the chat it becomes', async () => {
    const send = startedMount()
    send('mount', { threadId: 'draft-1', spaceId: 's1', folderId: 'f1', parentThreadId: 'bo' })
    expect(draftOfPane(ROOT_PANE_ID)).toEqual({
      paneId: ROOT_PANE_ID,
      draftId: 'draft-1',
      spaceId: 's1',
      folderId: 'f1',
      parentThreadId: 'bo',
      mode: 'new',
    })
    await vi.waitFor(() => expect(container.textContent).toBe('draft-1'))
    expect(setParams).not.toHaveBeenCalled()
    windowPaneStore.getState().paneActions.retargetPane(ROOT_PANE_ID, 'c9', null)
    expect(chatSession.getState().chatId).toBe('c9')
    await vi.waitFor(() => expect(setParams.mock.calls).toEqual([[{ threadId: 'c9' }]]))
  })

  it('passes the placement a chat was retargeted with, and only for that retarget', async () => {
    const send = startedMount()
    send('mount', { threadId: 'draft-1', spaceId: 's1' })
    await vi.waitFor(() => expect(container.textContent).toBe('draft-1'))
    const { retargetPane } = windowPaneStore.getState().paneActions

    retargetPane(ROOT_PANE_ID, 'c9', null, 'pip')
    await vi.waitFor(() => expect(setParams).toHaveBeenCalledTimes(1))
    retargetPane(ROOT_PANE_ID, 'c10', null)

    await vi.waitFor(() =>
      expect(setParams.mock.calls).toStrictEqual([
        [{ threadId: 'c9', placement: 'pip' }],
        [{ threadId: 'c10' }],
      ]),
    )
  })

  it('a chat whose view throws shows its own fallback and comes back on retry', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    onTestFinished(() => {
      vi.restoreAllMocks()
    })
    broken.chatId = 'c-broken'
    const send = startedMount()
    send('mount', { threadId: 'c-broken' })

    const retry = await vi.waitFor(() => {
      const button = [...container.querySelectorAll('button')].find(
        (b) => b.textContent === 'Try again',
      )
      if (!button) throw new Error('no fallback yet')
      return button
    })
    broken.chatId = ''
    retry.click()

    await vi.waitFor(() => expect(container.textContent).toBe('c-broken'))
  })
})
