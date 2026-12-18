import { act, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { seedChats } from '@/__tests__/__fixtures__/agent-chat'
import {
  dormantChat,
  liveChat,
  openChatPane,
  renderPane,
  seedWorkspace,
} from '@/__tests__/__fixtures__/agent-chat-pane'

vi.mock(
  '@/utils/platform',
  async () => (await import('@/__tests__/__fixtures__/pane-platform')).platformModule,
)

describe('usePaneState', () => {
  it.each([
    {
      title: 'attaches the runner terminal of a live chat',
      chats: [liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })],
      session: 'pty1',
    },
    {
      title: 'follows its runner to the chat that now runs it',
      chats: [dormantChat({ id: 'c1' }), liveChat({ id: 'c2', runnerId: 'r1', pty: 'pty2' })],
      session: 'pty2',
    },
    {
      title: 'attaches nothing for a dormant chat',
      chats: [dormantChat({ id: 'c1' })],
      session: null,
    },
  ])('$title', async ({ chats, session }) => {
    const store = seedWorkspace(chats)
    await renderPane(store, openChatPane(store, 'c1', 'r1'))
    const terminal = screen.queryByTestId('xterm')
    expect(terminal?.getAttribute('data-session-id') ?? null).toBe(session)
  })

  it('moves the terminal onto a new session when the chat list changes', async () => {
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    await renderPane(store, openChatPane(store, 'c1', 'r1'))
    await act(async () => {
      seedChats([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty9' })])
    })
    expect(screen.getByTestId('xterm')).toHaveAttribute('data-session-id', 'pty9')
  })
})
