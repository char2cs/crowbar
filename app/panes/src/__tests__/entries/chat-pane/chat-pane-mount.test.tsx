import { renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'
import type { PaneClient } from '@/sdk/pane/pane-client'
import { chatSession } from '@/entries/chat-pane/chat-session'
import {
  draftOfPane,
  showSentThread,
  takeBackSentThread,
} from '@/components/layout/draft/draft-thread'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { NO_DRAFT } from '@/entries/document/draft-target'
import {
  claimAutoOpen,
  heldFooterValues,
  setFooterValue,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'

const broken = vi.hoisted(() => ({ chatId: '' }))

vi.mock('@/entries/chat-pane/chat-pane-host', async () => {
  const { useContext, useState } = await import('react')
  const { useStore } = await import('zustand')
  const { ToldEmpty } = await import('@/features/agent/chat/told-empty')
  const { chatSession: session } = await import('@/entries/chat-pane/chat-session')
  function ChatPaneHost() {
    const chatId = useStore(session, (s) => s.chatId)
    const [born] = useState(() => chatId)
    const empty = useContext(ToldEmpty)
    if (chatId === broken.chatId) throw new Error('chat view failed')
    return (
      <span data-born={born} data-empty={String(empty)}>
        {chatId}
      </span>
    )
  }
  return { ChatPaneHost }
})

const { useModelPickerOpen, openModelPicker } =
  await import('@/features/agent/controls/model/model-picker-open')
const { ChatPaneMount } = await import('@/entries/chat-pane/chat-pane-mount')

const setParams = vi.fn()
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
  const send = (event: LifecycleMessage['event'], params: Record<string, string> = {}) =>
    deliver({ paneId: 'p1', event, params, state: null })
  mounted.push(() => send('destroy'))
  return send
}

afterEach(() => {
  mounted.splice(0).forEach((destroy) => destroy())
  setParams.mockReset()
  chatSession.setState(chatSession.getInitialState())
})

describe('ChatPaneMount', () => {
  it('shows the chat named by threadId on mount and follows activation', () => {
    const send = startedMount()
    send('mount', { threadId: 't1' })
    expect(chatSession.getState()).toEqual({
      chatId: 't1',
      seat: 1,
      active: false,
      surface: 'pane',
      awaiting: false,
      empty: undefined,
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

  it('takes another thread after it let go of the first', async () => {
    const send = startedMount()
    send('mount', { threadId: 'draft-1', spaceId: 's1' })
    await vi.waitFor(() => expect(container.textContent).toBe('draft-1'))
    send('park')
    expect(container.textContent).toBe('')
    send('mount', { threadId: 't2' })
    await vi.waitFor(() => expect(container.textContent).toBe('t2'))
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]).toMatchObject({
      chatId: 't2',
      workspaceId: null,
    })
  })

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

  it.each(['activate', 'deactivate'] as const)(
    'starts the choices of an import anew once for each time it is chosen, told by %s',
    (event) => {
      const send = startedMount()
      const draft = { threadId: 'draft-6', spaceId: 's1', mode: 'import' }
      send('mount', { ...draft, asked: '1' })
      const choose = () => {
        claimAutoOpen('draft-6')
        setFooterValue('draft-6', 'git', 'remote', 'main')
      }
      const isAnew = () => claimAutoOpen('draft-6') && !heldFooterValues('draft-6')?.git
      choose()
      const told = ['1', '2', '2', undefined, '3'].map((asked) => {
        send(event, asked ? { ...draft, asked } : draft)
        const anew = isAnew()
        choose()
        return anew
      })
      expect(told).toEqual([false, true, false, false, true])
    },
  )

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

  it('names the whole place again when the first message of a draft fails', async () => {
    const send = startedMount()
    const place = { spaceId: 's1', folderId: 'f1', parentThreadId: 'bo' }
    send('mount', { threadId: 'draft-1', ...place })
    await vi.waitFor(() => expect(container.textContent).toBe('draft-1'))
    const draft = draftOfPane(ROOT_PANE_ID)!
    showSentThread(draft, 'c9', { text: '', presentation: 'chat' })
    await vi.waitFor(() => expect(setParams).toHaveBeenCalledOnce())

    takeBackSentThread(draft, 'c9')

    await vi.waitFor(() =>
      expect(setParams).toHaveBeenLastCalledWith({ threadId: 'draft-1', ...place, mode: 'new' }),
    )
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

describe('a page that takes another thread', () => {
  it.each(['activate', 'deactivate'] as const)('shows the next one on %s', async (event) => {
    const send = startedMount()
    send('mount', { threadId: 't1', surface: 'modal' })
    await vi.waitFor(() => expect(container.textContent).toBe('t1'))

    send(event, { threadId: 'draft-9', spaceId: 's1', folderId: 'f1' })

    await vi.waitFor(() => expect(container.textContent).toBe('draft-9'))
    expect(chatSession.getState()).toMatchObject({
      chatId: 'draft-9',
      active: event === 'activate',
      surface: 'pane',
    })
    expect(draftOfPane(ROOT_PANE_ID)).toMatchObject({ draftId: 'draft-9', folderId: 'f1' })
    expect(setParams).not.toHaveBeenCalled()
  })

  it('keeps nothing of a thread whose view failed', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    onTestFinished(() => void vi.restoreAllMocks())
    broken.chatId = 't-broken'
    const send = startedMount()
    send('mount', { threadId: 't-broken' })
    await vi.waitFor(() => expect(container.textContent).toContain('Try again'))

    send('activate', { threadId: 't2' })

    await vi.waitFor(() => expect(container.textContent).toBe('t2'))
  })

  it('closes a picker the old thread had open', () => {
    const send = startedMount()
    send('mount', { threadId: 't1' })
    openModelPicker('t1')
    send('activate', { threadId: 't2' })
    send('activate', { threadId: 't1' })
    const { result } = renderHook(() => useModelPickerOpen('t1'))
    expect(result.current[0]).toBe(false)
  })

  it('starts the same draft in the place it was moved to, on the same page', async () => {
    const send = startedMount()
    send('mount', { threadId: 'draft-1', spaceId: 's1', folderId: 'gone' })
    await vi.waitFor(() => expect(container.textContent).toBe('draft-1'))
    const { seat } = chatSession.getState()

    send('activate', { threadId: 'draft-1', spaceId: 's1' })

    expect(draftOfPane(ROOT_PANE_ID)).toMatchObject({ spaceId: 's1', folderId: '' })
    expect(chatSession.getState().seat).toBe(seat)
    expect(setParams).not.toHaveBeenCalled()
  })

  it('stays in its seat when it is told about the thread it has', async () => {
    const send = startedMount()
    send('mount', { threadId: 'draft-1', spaceId: 's1' })
    await vi.waitFor(() => expect(container.textContent).toBe('draft-1'))
    windowPaneStore.getState().paneActions.retargetPane(ROOT_PANE_ID, 'c9', null)
    await vi.waitFor(() => expect(setParams).toHaveBeenCalledOnce())
    const { seat } = chatSession.getState()

    send('activate', { threadId: 'c9' })

    expect(chatSession.getState()).toMatchObject({ chatId: 'c9', seat })
  })
})

const box = () => container.querySelector('[role="textbox"]')
const view = () => container.querySelector('[data-born]')

describe('the page the phone keeps ready', () => {
  beforeEach(() => setDevice('phone'))
  afterEach(() => void vi.restoreAllMocks())

  it('has the message box before it has a thread, and it takes no text and no focus', async () => {
    startedMount()
    await vi.waitFor(() => expect(box()).not.toBeNull())
    expect(box()?.closest('[inert]')).not.toBeNull()
    expect(container.contains(document.activeElement)).toBe(false)
    expect(chatSession.getState().chatId).toBeNull()
  })

  it('waits with an empty box again once it let its thread go', async () => {
    const send = startedMount()
    send('mount', { threadId: 't1' })
    await vi.waitFor(() => expect(view()?.textContent).toBe('t1'))
    expect(box()).toBeNull()

    send('park')

    await vi.waitFor(() => expect(box()).not.toBeNull())
    expect(view()).toBeNull()
    expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.chatId ?? null).toBeNull()
  })

  it.each(['park', 'activate'] as const)(
    'builds the view afresh for the thread after the first, by way of %s',
    async (way) => {
      const send = startedMount()
      send('mount', { threadId: 't1' })
      await vi.waitFor(() => expect(view()?.getAttribute('data-born')).toBe('t1'))

      if (way === 'park') send('park')
      send(way === 'park' ? 'mount' : 'activate', { threadId: 't2' })

      await vi.waitFor(() => expect(view()?.textContent).toBe('t2'))
      expect(view()?.getAttribute('data-born')).toBe('t2')
    },
  )

  it.each([
    ['true', 'true'],
    ['false', 'false'],
    [undefined, 'undefined'],
  ])('tells the view what the app said of the thread: %s', async (empty, told) => {
    const send = startedMount()
    send('mount', { threadId: 't1', ...(empty && { empty }) })
    await vi.waitFor(() => expect(view()?.getAttribute('data-empty')).toBe(told))
  })
})

describe('the page on a computer', () => {
  it('shows nothing before it has a thread', async () => {
    setDevice('computer')
    onTestFinished(() => void vi.restoreAllMocks())
    const send = startedMount()
    send('mount', { threadId: 't1' })
    await vi.waitFor(() => expect(view()).not.toBeNull())
    send('park')
    expect(container.childElementCount).toBe(0)
  })
})
