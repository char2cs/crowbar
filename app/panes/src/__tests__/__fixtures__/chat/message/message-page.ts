import { vi } from 'vitest'
import type { MessageDaemon } from '@/__tests__/__fixtures__/chat/message/message-daemon'

const settled = () => vi.waitFor(() => new Promise((done) => setTimeout(done)))

async function freshModules() {
  vi.resetModules()
  const { bindCore } = await import('@/entries/bind-core')
  bindCore()
  return {
    fetching: await import('@/lib/api/fetch'),
    errors: await import('@/lib/errors/problem/api-error'),
    hosts: await import('@/lib/host/host-resolve'),
    paths: await import('@/lib/workspace/capability-url'),
    reports: await import('@/lib/errors/report'),
    links: await import('@/lib/ws/connection/connection-store'),
    chat: await import('@/features/agent/stores/chat-store'),
    folds: await import('@/features/agent/stores/feed/feed-folds'),
    sender: await import('@/features/agent/stores/sending/prompt-sender'),
    takeBacks: await import('@/features/agent/stores/sending/take-back/take-back'),
    settling: await import('@/features/agent/stores/sending/unanswered/settling'),
    drafts: await import('@/features/agent/composer/draft/persist/draft-persistence'),
  }
}

const LINK = '/v1/stream'

export async function messagePage(daemon: MessageDaemon) {
  const on = await freshModules()
  const { chatStore } = on.chat
  let host: string | null = 'local'
  let seen = 0
  vi.spyOn(on.reports, 'report').mockImplementation(() => {})
  vi.spyOn(on.hosts, 'chatHostOf').mockImplementation(() => host)
  vi.spyOn(on.paths, 'threadsBaseForWorkspace').mockReturnValue('/v1/spaces/s1/threads')
  vi.spyOn(on.fetching, 'apiFetch').mockImplementation(async (path, init) => {
    const reply = daemon.answer(path, init)
    if (reply === 'lost') throw new TypeError('Failed to fetch')
    if (reply.status >= 400) throw new on.errors.ApiError('no', reply.status, reply.code)
    return reply.data as never
  })

  function show(from = seen): void {
    for (const row of daemon.rows.slice(from)) on.folds.applyFeedFrame('c1', { type: 'row', row })
    on.folds.applyFeedFrame('c1', { type: 'ready', epoch: 'e1' })
    seen = daemon.rows.length
  }

  const waiting = () => chatStore.getState().unanswered.c1 ?? []
  const named = (text: string) => {
    const queue = chatStore.getState().feeds.c1?.facts.queue ?? []
    const found = [...waiting(), ...queue].find((message) => message.text === text)
    if (!found) throw new Error(`no message says ${text}`)
    return found
  }
  const toBox = (text: string | null) => {
    if (text !== null) on.drafts.writeDraft('c1', [on.drafts.readDraft('c1'), text].join(''))
  }

  async function settle(job: unknown): Promise<void> {
    await job
    await settled()
  }

  return {
    open: () => settle(show()),
    openWithout: (rows: number) => settle(show(rows)),
    readFeed: () => settle(show()),
    relink: () => settle(on.settling.askOutcomes('c1')),
    send: (text: string) => settle(on.sender.sendPrompt('c1', 'c1', { text })),
    sendAgain: (text: string) => settle(on.sender.sendAgain('c1', named(text).requestId)),
    edit: (text: string) => settle(on.takeBacks.takeOut('c1', 'c1', named(text)).then(toBox)),
    remove: (text: string) => settle(on.takeBacks.removeQueued('c1', 'c1', named(text))),
    escape: () => settle(on.takeBacks.retractNewest('c1', 'c1')?.then(toBox)),
    linkDown: () => on.links.reportChannelClosed(LINK, 'local'),
    linkUp: () => settle(on.links.reportChannelOpened(LINK, 'local')),
    forgetHost: () => {
      host = null
    },
    learnHost: () => {
      host = 'local'
      on.links.reportChannelOpened(LINK, 'local')
      return settled()
    },
    box: () => on.drafts.readDraft('c1'),
    unsure: () => waiting().map((send) => send.text),
    isUnsaved: () => waiting().some((send) => send.isUnsaved),
    sending: () =>
      (chatStore.getState().sending.c1 ?? []).flatMap((item) => (item.acked ? [] : [item.text])),
    isRefused: () => 'c1' in chatStore.getState().refused,
  }
}
