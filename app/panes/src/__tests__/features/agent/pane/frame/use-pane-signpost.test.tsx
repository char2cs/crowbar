import { screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import {
  dormantChat,
  liveChat,
  openChatPane,
  renderPane,
  seedWorkspace,
  startingChat,
} from '@/__tests__/__fixtures__/chat/agent-chat-pane'

vi.mock(
  '@/lib/shell/platform',
  async () => (await import('@/__tests__/__fixtures__/panes/pane-platform')).platformModule,
)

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
