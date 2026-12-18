import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { AgentChatUnavailable } from '@/features/agent/components/pane/agent-chat-unavailable'

describe('AgentChatUnavailable', () => {
  it.each([
    { reason: null, title: 'Opening this chat…', body: null },
    {
      reason: 'host-unavailable',
      title: 'Chat unavailable',
      body: 'The host this chat runs on is not available right now.',
    },
    {
      reason: 'project-missing',
      title: 'Chat unavailable',
      body: 'Its space is no longer in your list. You can close this tab.',
    },
  ] as const)('says "$title" for $reason', ({ reason, title, body }) => {
    render(<AgentChatUnavailable reason={reason} />)

    const status = screen.getByRole('status')
    expect(status).toHaveTextContent(title)
    expect(status).toHaveTextContent(body ?? title)
    expect(status.children).toHaveLength(body ? 2 : 1)
  })
})
