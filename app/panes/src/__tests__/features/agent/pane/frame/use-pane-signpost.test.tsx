import { act, fireEvent, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import * as fetchApi from '@/lib/api/fetch'
import { toastManager } from '@/lib/interaction/toast-manager'
import { entityStore } from '@/core/entities/entity/entity-store'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { putEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import {
  dormantChat,
  liveChat,
  openChatPane,
  renderPane,
  seedWorkspace,
  startingChat,
  submitPromptFn,
} from '@/__tests__/__fixtures__/chat/agent-chat-pane'

vi.mock(
  '@/lib/shell/platform',
  async () => (await import('@/__tests__/__fixtures__/panes/pane-platform')).platformModule,
)

const apiFetch = vi.spyOn(fetchApi, 'apiFetch')
const addToast = vi.spyOn(toastManager, 'add')

afterEach(() => {
  apiFetch.mockReset()
  addToast.mockReset()
  useSlotFeed.setState({ runCommand: undefined })
  entityStore.setState((s) => ({ byKind: { ...s.byKind, operation: {} } }))
})

type ThreadState = 'pending' | 'ready' | 'failed'

interface Failure {
  code: string
  message: string
  extension?: string
}

function setThread(state: ThreadState) {
  putEntities('thread', [threadRecord({ thread: 'c1', spaceId: 'p1', state })])
}

function failCreate(error: Failure) {
  putEntities('operation', [
    {
      id: 'op1',
      kind: 'thread.create',
      label: 'New thread',
      spaceId: 'p1',
      threadId: 'c1',
      state: 'failed',
      items: [],
      error: error as never,
      dismissed: false,
      createdAt: '2026-01-01T00:00:00Z',
      updatedAt: '2026-01-01T00:00:00Z',
    },
  ])
}

async function openThread(state: ThreadState, error?: Failure) {
  chatStore.setState({ feeds: {} })
  const store = seedWorkspace([dormantChat({ id: 'c1' })])
  setThread(state)
  if (error) failCreate(error)
  await renderPane(store, openChatPane(store, 'c1', ''))
}

function submit(text: string) {
  const input = screen.getByRole('textbox')
  fireEvent.change(input, { target: { value: text } })
  fireEvent.keyDown(input, { key: 'Enter', metaKey: true })
}

const banner = () => screen.queryByTestId('agent-thread-banner')
const press = (name: RegExp) =>
  act(async () => {
    fireEvent.click(screen.getByRole('button', { name }))
  })
const BROKE = { code: 'internal', message: 'The worktree could not be made' }
const APPROVAL = { code: 'needs_approval', message: 'needs approval', extension: 'git' }

describe('usePaneSignpost', () => {
  it.each([
    {
      title: 'tells a blank chat that its runner is starting',
      chat: startingChat({ id: 'c1' }),
      shown: true,
    },
    {
      title: 'stays quiet for a blank chat that is live',
      chat: liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' }),
      shown: false,
    },
    {
      title: 'stays quiet for a blank chat that is dormant',
      chat: dormantChat({ id: 'c1' }),
      shown: false,
    },
  ])('$title', async ({ chat, shown }) => {
    chatStore.setState({ feeds: {} })
    const store = seedWorkspace([chat])
    await renderPane(store, openChatPane(store, 'c1', chat.liveRunnerId))
    expect(screen.queryByTestId('agent-reviving-banner') !== null).toBe(shown)
  })

  it('renders the reviving banner in the pill shape', async () => {
    chatStore.setState({ feeds: {} })
    const store = seedWorkspace([startingChat({ id: 'c1' })])
    await renderPane(store, openChatPane(store, 'c1', ''))

    const banner = await screen.findByTestId('agent-reviving-banner')
    expect(banner.querySelector('.pill.halted')).not.toBeNull()
  })
})

describe('usePaneSignpost on a thread being created', () => {
  it('says a pending thread is preparing and sends nothing', async () => {
    await openThread('pending')
    expect(banner()).toHaveTextContent('Preparing…')
    submit('too soon')
    expect(chatStore.getState().outbox.c1).toBeUndefined()
    expect(submitPromptFn).not.toHaveBeenCalled()
  })

  it('shows why a failed thread failed, with Retry and Delete, and sends nothing', async () => {
    await openThread('failed', BROKE)
    expect(banner()).toHaveTextContent('The worktree could not be made')
    expect(screen.getByRole('button', { name: /retry/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /delete/i })).toBeInTheDocument()
    submit('into the void')
    expect(chatStore.getState().outbox.c1).toBeUndefined()
  })

  it('takes the place of the composer of a thread that already has turns', async () => {
    const store = seedWorkspace([dormantChat({ id: 'c1' })])
    setThread('pending')
    await renderPane(store, openChatPane(store, 'c1', ''))
    expect(banner()).toHaveTextContent('Preparing…')
    expect(screen.queryByText('Loading this chat…')).toBeNull()
  })

  it('shows nothing for a ready thread', async () => {
    await openThread('ready')
    expect(banner()).toBeNull()
  })

  it('retries at once and goes back with a toast when refused', async () => {
    const answer = deferred<{ id: string }>()
    apiFetch.mockReturnValue(answer.promise)
    await openThread('failed', BROKE)
    await press(/retry/i)
    expect(apiFetch).toHaveBeenCalledWith('/v1/spaces/p1/threads/c1/retry', { method: 'POST' })
    expect(banner()).toHaveTextContent('Preparing…')
    await act(async () => answer.reject(new Error('refused')))
    expect(banner()).toHaveTextContent('The worktree could not be made')
    expect(addToast).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Could not retry that thread' }),
    )
  })

  it('deletes at once and puts the thread back with a toast when refused', async () => {
    const answer = deferred<void>()
    apiFetch.mockReturnValue(answer.promise)
    await openThread('failed', BROKE)
    await press(/delete/i)
    expect(apiFetch).toHaveBeenCalledWith('/v1/spaces/p1/threads/c1', { method: 'DELETE' })
    expect(entityStore.getState().byKind.thread.c1).toBeUndefined()
    await act(async () => answer.reject(new Error('refused')))
    expect(entityStore.getState().byKind.thread.c1?.data.state).toBe('failed')
    expect(addToast).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Could not delete that thread' }),
    )
  })

  it.each([
    {
      name: 'names the extension that needs approval and opens its settings',
      error: APPROVAL,
      client: true,
      shown: 'git needs approval in Settings › Extensions',
      commands: ['settings.extensions.git'],
    },
    {
      name: 'offers no settings button without a shell client',
      error: APPROVAL,
      client: false,
      shown: 'git needs approval in Settings › Extensions',
      commands: [],
    },
    {
      name: 'shows the message when no extension is named',
      error: { code: 'needs_approval', message: 'Approve it first' },
      client: true,
      shown: 'Approve it first',
      commands: [],
    },
  ])('$name', async ({ error, client, shown, commands }) => {
    const runCommand = vi.fn()
    if (client) useSlotFeed.setState({ runCommand })
    await openThread('failed', error)
    expect(banner()).toHaveTextContent(shown)
    expect(screen.getByRole('button', { name: /retry/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /delete/i })).toBeInTheDocument()
    const settings = screen.queryByRole('button', { name: /open settings/i })
    expect(settings !== null).toBe(commands.length > 0)
    if (settings) fireEvent.click(settings)
    expect(runCommand.mock.calls.flat()).toEqual(commands)
  })
})
