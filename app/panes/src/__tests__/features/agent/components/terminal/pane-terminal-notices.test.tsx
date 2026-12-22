import { screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import {
  landOnTerminal,
  liveChat,
  openChatPane,
  renderPane,
  seedWorkspace,
} from '@/__tests__/__fixtures__/chat/agent-chat-pane'

vi.mock(
  '@/lib/shell/platform',
  async () => (await import('@/__tests__/__fixtures__/panes/pane-platform')).platformModule,
)

const prompt = (state: OutboxItem['state']): OutboxItem => ({
  requestId: 'r-1',
  wsId: 'w1',
  text: 'held back',
  state,
  acceptsDuring: [],
})

describe('PaneTerminalNotices', () => {
  it.each([
    {
      title: 'counts a queued prompt and offers to cancel it',
      terminal: true,
      state: 'queued',
      pending: true,
      cancel: true,
    },
    {
      title: 'counts a sending prompt but cannot cancel it',
      terminal: true,
      state: 'sending',
      pending: true,
      cancel: false,
    },
    {
      title: 'says nothing while the chat shows',
      terminal: false,
      state: 'queued',
      pending: false,
      cancel: false,
    },
  ] as const)('$title', async ({ terminal, state, pending, cancel }) => {
    if (terminal) landOnTerminal()
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    chatStore.setState({ outbox: { c1: [prompt(state)] } })
    await renderPane(store, openChatPane(store, 'c1', 'r1'))
    expect(screen.queryByText(/1 prompt pending in Chat/i) !== null).toBe(pending)
    expect(screen.queryByRole('button', { name: /cancel unsent prompts/i }) !== null).toBe(cancel)
  })
})
