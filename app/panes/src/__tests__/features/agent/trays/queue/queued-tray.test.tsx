import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import { QueuedTray } from '@/features/agent/trays/queue/queued-tray'

const item = (requestId: string, text: string): OutboxItem => ({
  requestId,
  wsId: 'ws-1',
  text,
  state: 'queued',
  acceptsDuring: [],
})

const hold = (items: OutboxItem[]) => chatStore.setState({ outbox: { 'chat-1': items } })

const onEdit = vi.fn()

beforeEach(() => {
  onEdit.mockReset()
  chatStore.setState({ outbox: {} })
})

describe('QueuedTray', () => {
  it('renders nothing when no message waits', () => {
    const { container } = render(<QueuedTray chatId="chat-1" items={[]} onEdit={onEdit} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('shows one waiting message as a single removable row', () => {
    const items = [item('r1', 'Also update the snapshots')]
    hold(items)
    render(<QueuedTray chatId="chat-1" items={items} onEdit={onEdit} />)
    expect(screen.getByText('Queued')).toBeInTheDocument()
    expect(screen.getByText('Also update the snapshots')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Remove queued message' }))
    expect(chatStore.getState().outbox['chat-1']).toBeUndefined()
  })

  it.each([
    {
      name: 'removes only the one asked',
      button: 'Remove queued message',
      index: 0,
      left: ['r2'],
      edited: undefined,
    },
    {
      name: 'takes it back into the composer and drops it',
      button: 'Edit queued message',
      index: 1,
      left: ['r1'],
      edited: 'second',
    },
  ])('counts several and $name', ({ button, index, left, edited }) => {
    const items = [item('r1', 'first'), item('r2', 'second')]
    hold(items)
    render(<QueuedTray chatId="chat-1" items={items} onEdit={onEdit} />)
    expect(screen.getByText('2 queued')).toBeInTheDocument()
    fireEvent.click(screen.getAllByRole('button', { name: button }).at(index) as HTMLElement)
    expect(chatStore.getState().outbox['chat-1']?.map((i) => i.requestId)).toEqual(left)
    expect(onEdit.mock.calls).toEqual(edited ? [[edited]] : [])
  })
})
