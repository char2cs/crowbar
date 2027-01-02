import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { QueuedTray } from '@/features/agent/trays/queue/queued-tray'

const first = { requestId: 'r1', text: 'first' }
const second = { requestId: 'r2', text: 'second' }
const onEdit = vi.fn()
let retract: MockInstance<typeof commands.retractPrompt>

beforeEach(() => {
  onEdit.mockReset()
  retract = vi
    .spyOn(commands, 'retractPrompt')
    .mockResolvedValue({ state: 'retracted', text: 'first' })
})

afterEach(() => vi.restoreAllMocks())

const draw = (queued: QueuedMessage[], arriving: QueuedMessage[] = []) =>
  render(
    <QueuedTray wsId="ws" chatId="chat-1" queued={queued} arriving={arriving} onEdit={onEdit} />,
  )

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

  it('asks the daemon to take out only the one removed', () => {
    draw([first, second])
    fireEvent.click(screen.getAllByRole('button', { name: 'Remove queued message' })[1]!)
    expect(retract.mock.calls).toEqual([['ws', 'chat-1', 'r2']])
  })

  it('hands the one to edit to the composer', () => {
    draw([first, second])
    fireEvent.click(screen.getAllByRole('button', { name: 'Edit queued message' })[0]!)
    expect(onEdit.mock.calls).toEqual([[first]])
    expect(retract).not.toHaveBeenCalled()
  })
})
