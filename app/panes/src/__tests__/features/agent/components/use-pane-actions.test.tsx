import { act, fireEvent, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { AgentChat } from '@/features/agent/api/agent-chat-reads'
import {
  landOnTerminal,
  liveChat,
  openChatPane,
  renderPane,
  seedWorkspace,
  startingChat,
  switchProviderFn,
} from '@/__tests__/__fixtures__/agent-chat-pane'

vi.mock(
  '@/utils/platform',
  async () => (await import('@/__tests__/__fixtures__/pane-platform')).platformModule,
)

const idle = liveChat({ id: 'c1', runnerId: 'r1', pty: 'pty1' })

describe('usePaneActions', () => {
  it.each([
    { title: 'switches the provider of an idle chat', chat: idle, runner: 'r1', calls: 1 },
    {
      title: 'will not switch while the chat is working',
      chat: { ...idle, working: true } satisfies AgentChat,
      runner: 'r1',
      calls: 0,
    },
    {
      title: 'will not switch while the chat is starting',
      chat: startingChat({ id: 'c1' }),
      runner: '',
      calls: 0,
    },
  ])('$title', async ({ chat, runner, calls }) => {
    landOnTerminal()
    const store = seedWorkspace([chat])
    await renderPane(store, openChatPane(store, 'c1', runner))
    await act(async () => {
      fireEvent.click(screen.getByTestId('provider-switch'))
    })
    expect(switchProviderFn).toHaveBeenCalledTimes(calls)
  })
})
