import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { QueuedTray } from '@/features/agent/trays/queue/queued-tray'

const first = { requestId: 'r1', text: 'first' }
const second = { requestId: 'r2', text: 'second' }
const draw = (queued: QueuedMessage[], arriving: QueuedMessage[]) =>
  render(<QueuedTray {...{ wsId: 'ws', chatId: 'chat-1', queued, arriving, onEdit() {} }} />)

describe('QueuedTray', () => {
  it.each([
    { name: 'nothing', queued: [], arriving: [], said: null, buttons: 0 },
    { name: 'one by its name', queued: [first], arriving: [], said: 'Queued', buttons: 1 },
    {
      name: 'several by number',
      queued: [first, second],
      arriving: [],
      said: '2 queued',
      buttons: 2,
    },
    {
      name: 'one still on its way without buttons',
      queued: [first],
      arriving: [second],
      said: '2 queued',
      buttons: 1,
    },
  ])('shows $name', ({ queued, arriving, said, buttons }) => {
    const { container } = draw(queued, arriving)
    expect(container.childElementCount).toBe(said ? 1 : 0)
    if (said) expect(screen.getByText(said)).toBeInTheDocument()
    expect(screen.queryAllByRole('button', { name: 'Remove queued message' })).toHaveLength(buttons)
  })
})
