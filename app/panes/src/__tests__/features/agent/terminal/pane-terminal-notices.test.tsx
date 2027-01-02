import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import {
  landOnTerminal,
  liveChat,
  openChatPane,
  renderPane,
  seedWorkspace,
} from '@/__tests__/__fixtures__/chat/agent-chat-pane'

const queue = () => seedFeed('c1', [ledger('c1', 4).queue('r-1', 'held back')])
const sending = () =>
  chatStore.setState({ sending: { c1: [{ requestId: 'r-1', wsId: 'w1', text: 'held back' }] } })

describe('PaneTerminalNotices', () => {
  it.each([
    {
      title: 'counts a queued prompt and offers to cancel it',
      terminal: true,
      put: queue,
      pending: true,
      cancel: true,
    },
    {
      title: 'counts a sending prompt but cannot cancel it',
      terminal: true,
      put: sending,
      pending: true,
      cancel: false,
    },
    {
      title: 'says nothing while the chat shows',
      terminal: false,
      put: queue,
      pending: false,
      cancel: false,
    },
  ])('$title', async ({ terminal, put, pending, cancel }) => {
    if (terminal) landOnTerminal()
    const store = seedWorkspace([liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })])
    put()
    await renderPane(store, openChatPane(store, 'c1', 'r1'))
    expect(screen.queryByText(/1 prompt pending in Chat/i) !== null).toBe(pending)
    expect(screen.queryByRole('button', { name: /cancel unsent prompts/i }) !== null).toBe(cancel)
  })
})
