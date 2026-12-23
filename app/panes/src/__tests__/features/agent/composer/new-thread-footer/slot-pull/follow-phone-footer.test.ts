import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { followPhoneFooter } from '@/features/agent/composer/new-thread-footer/slot-pull/follow-phone-footer'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import { setFooterValue } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { promoteDraftThread } from '@/components/layout/draft/draft-promote'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { startStream } from '@/core/stream/stream'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import * as reports from '@/__tests__/__fixtures__/daemon/reports'
import { streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { resetEntities, seedProjects } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import type { HostedSpace } from '@/core/entities/hosted-space'
import type { DraftTarget } from '@/entries/document/draft-target'

const SLOT = '/v1/slots/new-thread.footer'
const where = {
  id: 'where',
  label: 'Where',
  kind: 'select',
  required: true,
  default: 'here',
  options: [
    { value: 'here', label: 'This worktree', enabled: true },
    { value: 'branch', label: 'New branch', enabled: true },
  ],
}
const git = {
  extension: 'git',
  status: 'ready',
  footer: { submit: 'git.new-thread', fields: [where] },
}
const pending = { extension: 'git', status: 'pending' }

const asked: string[] = []
const created: unknown[] = []
let answers: (url: string) => unknown = () => [git]

const fetched = vi.fn(async (url: string, init?: RequestInit) => {
  if (init?.method === 'POST') created.push(JSON.parse(init.body as string))
  else asked.push(url)
  const data = url.includes(SLOT) ? await answers(url) : {}
  return data instanceof Response ? data : Response.json({ success: true, data })
})

const target: DraftTarget = { spaceId: 's1', folderId: '', parentThreadId: '', mode: 'new' }

function show(draftId: string, over: Partial<DraftTarget> = {}): void {
  const { paneActions } = windowPaneStore.getState()
  paneActions.openChat(draftId, { projectId: 's1', workspaceId: 's1' })
  paneActions.holdDraftTarget(draftId, { ...target, ...over })
}

const signal = (scope: string) => streamDaemon.deliver({ t: 'signal', scope, kind: 'slot.changed' })
const shown = () => useFooterFeed.getState().footers.map((footer) => footer.extensionId)
const slotReads = () => asked.filter((url) => url.startsWith(SLOT))

const stops: (() => void)[] = []

function follow(): void {
  stops.push(startStream(), followPhoneFooter())
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetEntities()
  seedProjects([{ id: 's1', name: 'one', path: '/one' } as unknown as HostedSpace])
  extensionStore.getState().keepContributions('local', [{ id: 'git', name: 'Git' } as never])
  asked.length = 0
  created.length = 0
  answers = () => [git]
  vi.stubGlobal('fetch', fetched)
})

afterEach(() => {
  stops.splice(0).forEach((stop) => stop())
  extensionStore.getState().forgetHost('local')
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('followPhoneFooter', () => {
  it('reads the slot for the shown draft’s Space, folder and mode', async () => {
    follow()
    show('draft-1', { folderId: 'f 1', mode: 'import' })

    await vi.waitFor(() => expect(shown()).toEqual(['git']))
    expect(slotReads()).toEqual([`${SLOT}?space=s1&folder=f%201&mode=import`])
    expect(useFooterFeed.getState().footers[0]).toEqual({
      extensionId: 'git',
      submit: 'git.new-thread',
      fields: [
        {
          id: 'where',
          label: 'Where',
          required: true,
          default: 'here',
          kind: { kind: 'select', value: { kind: 'fixed', value: where.options } },
        },
      ],
    })
  })

  it('reads again when the draft’s folder changes, dropping the other draft’s chips at once', async () => {
    follow()
    show('draft-1')
    await vi.waitFor(() => expect(shown()).toEqual(['git']))

    show('draft-2', { folderId: 'f2' })
    expect(shown()).toEqual([])
    await vi.waitFor(() => expect(shown()).toEqual(['git']))
    expect(slotReads()[1]).toBe(`${SLOT}?space=s1&folder=f2&mode=new`)

    windowPaneStore.getState().paneActions.openChat('c1', { projectId: 's1', workspaceId: 'c1' })
    expect(shown()).toEqual([])
    expect(slotReads()).toHaveLength(2)
  })

  it('reads again on slot.changed in its Space only', async () => {
    follow()
    show('draft-1')
    await vi.waitFor(() => expect(shown()).toEqual(['git']))

    signal('space:s2')
    signal('space:s1')

    await vi.waitFor(() => expect(slotReads()).toHaveLength(2))
  })

  it('waits two seconds for a silent contributor, then says it did not answer until Retry', async () => {
    vi.useFakeTimers()
    answers = () => [pending]
    follow()
    show('draft-1')
    await vi.advanceTimersByTimeAsync(1999)
    expect(useFooterFeed.getState().state).toEqual({ waiting: ['git'], didNotAnswer: [] })

    await vi.advanceTimersByTimeAsync(1)
    const silent = { waiting: [], didNotAnswer: [{ extensionId: 'git', name: 'Git' }] }
    expect(useFooterFeed.getState().state).toEqual(silent)

    useFooterFeed.getState().retry()
    expect(useFooterFeed.getState().state).toEqual({ waiting: ['git'], didNotAnswer: [] })
    await vi.advanceTimersByTimeAsync(2000)
    expect(useFooterFeed.getState().state).toEqual(silent)
    expect(slotReads()).toHaveLength(2)
  })

  it('puts the answer back and says so when Retry is refused', async () => {
    const toasts = reports.watchToasts()
    answers = () => [{ extension: 'git', status: 'failed' }]
    follow()
    show('draft-1')
    await vi.waitFor(() => expect(useFooterFeed.getState().state.didNotAnswer).toHaveLength(1))

    answers = () => Response.json({ success: false, error: 'boom' }, { status: 500 })
    useFooterFeed.getState().retry()
    expect(useFooterFeed.getState().state.waiting).toEqual(['git'])

    await vi.waitFor(() => expect(useFooterFeed.getState().state.didNotAnswer).toHaveLength(1))
    reports.expectReported(toasts, 'Could not load the new thread options', 'boom')
  })

  it('sends a chosen “New branch” with the create', async () => {
    useAgentProvidersStore.getState().setProviders([{ id: 'claude', enabled: true } as never])
    follow()
    show('draft-1')
    await vi.waitFor(() => expect(shown()).toEqual(['git']))
    setFooterValue('draft-1', 'git', 'where', 'branch')

    const paneId = windowPaneStore.getState().activePaneId
    await promoteDraftThread(paneId, { text: 'hi', provider: '', model: '', effort: '' }, () => '')

    expect(created[0]).toMatchObject({
      footers: [{ ext: 'git', submit: 'git.new-thread', values: { where: 'branch' } }],
    })
  })
})
