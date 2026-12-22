import { act, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import { noRowActions } from '@/__tests__/__fixtures__/transcript/row-actions'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import { TopTray } from '@/features/agent/trays/top-tray'

const rest = { providers: [], actions: noRowActions, onEdit: () => {} }
const plan = [{ id: '1', text: 'Survey docs', status: 'active' }]
const outboxItem = (requestId: string, text: string, state: 'failed' | 'queued'): OutboxItem => ({
  requestId,
  wsId: 'ws',
  text,
  state,
  acceptsDuring: [],
})
const setOutbox = (items: OutboxItem[]) => chatStore.setState({ outbox: { 'chat-1': items } })

beforeEach(() => chatStore.setState({ feeds: {}, outbox: {} }))

describe('TopTray', () => {
  it('renders nothing when no section has anything to say', () => {
    const { container } = render(<TopTray chatId="chat-1" plan={undefined} {...rest} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('holds the plan, queued messages and a failed send in one tray', () => {
    render(<TopTray chatId="chat-1" plan={plan} {...rest} />)
    act(() => setOutbox([outboxItem('r0', 'lost', 'failed'), outboxItem('r1', 'later', 'queued')]))
    const tray = screen.getByTestId('agent-top-tray')
    expect(tray).toHaveTextContent('Your message was not sent')
    expect(tray).toHaveTextContent('0 of 1 done')
    expect(tray).toHaveTextContent('later')
    expect(document.querySelectorAll('[data-testid="agent-top-tray"]')).toHaveLength(1)
  })

  it.each([
    { name: 'shows a failed send alone', failed: true, offline: false, said: /not sent/ },
    {
      name: 'warns that the host is offline, even with nothing else to say',
      failed: false,
      offline: true,
      said: /offline/i,
    },
  ])('$name', ({ failed, offline, said }) => {
    if (failed) setOutbox([outboxItem('r0', 'lost', 'failed')])
    render(<TopTray chatId="chat-1" plan={undefined} offline={offline} {...rest} />)
    expect(screen.getByTestId('agent-top-tray')).toHaveTextContent(said)
  })
})
