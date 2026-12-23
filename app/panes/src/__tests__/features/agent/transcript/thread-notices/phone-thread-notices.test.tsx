import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PaneChatView } from '@/features/panes/components/content/pane-chat-view'
import { followSpaces } from '@/core/entities/entity/follow-spaces'
import { followExtensions } from '@/core/entities/extension/follow-extensions'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { startStream } from '@/core/stream/stream'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import * as reports from '@/__tests__/__fixtures__/daemon/reports'
import {
  projectDTO,
  putEntities,
  resetEntities,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import type { HostedSpace } from '@/core/entities/hosted-space'

vi.mock('@/features/agent/pane/agent-chat-pane-gate', async () => {
  const { useThreadNotices } =
    await import('@/features/agent/transcript/rows/thread-notices-provider')
  const { NoticeRow } = await import('@/features/agent/transcript/rows/notice/notice-row')
  function Drawn() {
    const { notices, onAction } = useThreadNotices()
    const row = (notice: (typeof notices)[number]) => (
      <NoticeRow key={notice.text} notice={notice} onAction={onAction} />
    )
    return notices.map(row)
  }
  return { AgentChatPaneGate: Drawn }
})

const failed = {
  kind: 'notice',
  data: {
    text: 'Making a branch failed',
    tone: 'negative',
    action: 'git.branch-out-retry',
    turnId: 'u1',
    params: { branch: 'feat/x' },
  },
}
const entry = (targetId: string, surface: string, items: unknown[]) => ({
  owner: 'git',
  targetKind: 'thread',
  targetId,
  surface,
  items,
})

let entries: unknown[] = []
const posted: { url: string; body: unknown }[] = []
let answer: () => Promise<Response>
const ok = () => Promise.resolve(Response.json({ success: true, data: {} }))

const fetched = vi.fn(async (url: string, init?: RequestInit) => {
  if (init?.method === 'POST') {
    posted.push({ url, body: JSON.parse(init.body as string) })
    return answer()
  }
  const data = url.endsWith('/decorations')
    ? { revision: 1, entries }
    : { cursor: 1, extensions: [{ id: 'git', name: 'Git' }] }
  return Response.json({ success: true, data })
})

const chats = createWorkspaceStore('t1')
const shown = () =>
  render(
    <PaneChatView
      ref={null}
      paneId="p1"
      chatId="t1"
      runnerId=""
      wsId="t1"
      chatWsId="t1"
      chatStore={chats}
      hidden={false}
      basis={null}
      alongsideEditor={false}
      chatFillsPane
      isBottomPane={false}
      isActivePane
      isVisible
    />,
  )

const stops: (() => void)[] = []

beforeEach(() => {
  resetEntities()
  seedProjects([{ id: 's1', name: 'one', path: '/one' } as unknown as HostedSpace])
  putEntities('space', [projectDTO({ id: 's1', hostId: 'local' })], 'local')
  putEntities('thread', [threadRecord({ thread: 't1', spaceId: 's1' })], 'local')
  entries = [
    entry('t1', 'thread.notices', [failed]),
    entry('t2', 'thread.notices', [{ kind: 'notice', data: { text: 'Other', tone: 'muted' } }]),
    entry('t1', 'row.subtitle', [{ kind: 'subtitle', data: { text: 'main' } }]),
  ]
  posted.length = 0
  answer = ok
  vi.stubGlobal('fetch', fetched)
  stops.push(startStream(), followSpaces(), followExtensions())
})

afterEach(() => {
  stops.splice(0).forEach((stop) => stop())
  extensionStore.getState().forgetHost('local')
  vi.unstubAllGlobals()
})

describe('thread notices of a phone chat', () => {
  it('shows this thread’s pushed notices only, until decorations.changed removes them', async () => {
    shown()
    expect(await screen.findByText('Making a branch failed')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Retry' })).toBeInTheDocument()
    expect(screen.queryByText('Other')).toBeNull()

    entries = []
    streamDaemon.deliver({ t: 'signal', scope: 'space:s1', kind: 'decorations.changed' })

    await waitFor(() => expect(screen.queryByText('Making a branch failed')).toBeNull())
  })

  it('posts Retry once as the user’s click, taking the button away while it runs', async () => {
    let settle = () => {}
    answer = () => new Promise((resolve) => (settle = () => resolve(ok())))
    shown()
    fireEvent.click(await screen.findByRole('button', { name: 'Retry' }))

    expect(screen.queryByRole('button', { name: 'Retry' })).toBeNull()
    await waitFor(() => expect(posted).toHaveLength(1))
    expect(posted[0]?.url).toBe('/v1/ext/git/action')
    expect(posted[0]?.body).toEqual({
      id: 'git.branch-out-retry',
      origin: 'user',
      spaceId: 's1',
      threadId: 't1',
      values: { branch: 'feat/x' },
    })
    settle()
    expect(await screen.findByRole('button', { name: 'Retry' })).toBeInTheDocument()
    expect(posted).toHaveLength(1)
  })

  it.each([
    ['accepts it', 200, []],
    ['refuses it', 409, [['Failed to run git.branch-out-retry', 'boom']]],
  ])('gives Retry back once the daemon %s', async (_name, status, reported) => {
    const toasts = reports.watchToasts()
    const body = { success: status === 200, error: 'boom' }
    answer = () => Promise.resolve(Response.json(body, { status }))
    shown()
    fireEvent.click(await screen.findByRole('button', { name: 'Retry' }))

    expect(await screen.findByRole('button', { name: 'Retry' })).toBeInTheDocument()
    const told = () =>
      reported.forEach(([title, why]) => reports.expectReported(toasts, title!, why!))
    await waitFor(told)
    expect(posted).toHaveLength(1)
  })
})
