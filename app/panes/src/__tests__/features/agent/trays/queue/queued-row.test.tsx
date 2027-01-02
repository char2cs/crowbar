import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { QueuedRow } from '@/features/agent/trays/queue/queued-row'

const message = { requestId: 'r2', text: 'second' }
const onEdit = vi.fn()
let retract: MockInstance<typeof commands.retractPrompt>

beforeEach(() => {
  onEdit.mockReset()
  retract = vi
    .spyOn(commands, 'retractPrompt')
    .mockResolvedValue({ state: 'retracted', text: 'second' })
})

afterEach(() => vi.restoreAllMocks())

const draw = (offline = false) =>
  render(<QueuedRow {...{ wsId: 'ws', chatId: 'chat-1', message, label: null, onEdit, offline }} />)

describe('QueuedRow', () => {
  it.each([
    {
      name: 'asks the daemon to take it out only while it is queued',
      button: 'Remove queued message',
      retracts: [['ws', 'chat-1', expect.objectContaining({ requestId: 'r2', reach: 'queued' })]],
      edits: [],
    },
    {
      name: 'hands it to the composer to edit',
      button: 'Edit queued message',
      retracts: [],
      edits: [[message]],
    },
  ])('$name', ({ button, retracts, edits }) => {
    draw()
    fireEvent.click(screen.getByRole('button', { name: button }))
    expect(retract.mock.calls).toEqual(retracts)
    expect(onEdit.mock.calls).toEqual(edits)
  })

  it('rests while the computer is out of reach', () => {
    draw(true)
    for (const button of screen.getAllByRole('button')) expect(button).toBeDisabled()
  })
})
