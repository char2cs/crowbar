import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { showUnanswered } from '@/features/agent/stores/sending/unanswered/unanswered'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'
import { UnansweredRow } from '@/features/agent/trays/failure/unanswered-row'

const sent: UnansweredSend = { requestId: 'r1', wsId: 'ws', text: 'ship it' }
const takenBack: UnansweredSend = { ...sent, takeBack: { id: 't1', isKept: true } }
const onEdit = vi.fn()

beforeEach(() => {
  resetChatStore()
  onEdit.mockReset()
})
afterEach(() => vi.restoreAllMocks())

const draw = (send: UnansweredSend, offline = false) =>
  render(<UnansweredRow {...{ wsId: 'ws', chatId: 'c1', send, onEdit, offline }} />)

const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }))

describe('UnansweredRow', () => {
  it('sends a message again under its id, edits it or removes it', () => {
    const submit = vi.spyOn(commands, 'submitAgentPrompt').mockReturnValue(new Promise(() => {}))
    const retract = vi.spyOn(commands, 'retractPrompt').mockReturnValue(new Promise(() => {}))
    showUnanswered('c1', sent)
    draw(sent)

    press('Edit unanswered message')
    press('Send message again')
    press('Remove unanswered message')

    expect(onEdit.mock.calls).toEqual([[sent]])
    expect(retract.mock.calls).toEqual([
      ['ws', 'c1', expect.objectContaining({ requestId: 'r1', reach: 'queued' })],
    ])
    expect(submit.mock.calls[0]?.[0]).toMatchObject({ clientRequestId: 'r1', text: 'ship it' })
  })

  it.each([
    { name: 'what can be sent', send: sent, offline: false, labels: 3, enabled: 3 },
    { name: 'no Send for a take-back', send: takenBack, offline: false, labels: 2, enabled: 2 },
    { name: 'resting buttons while offline', send: sent, offline: true, labels: 3, enabled: 0 },
  ])('offers $name', ({ send, offline, labels, enabled }) => {
    draw(send, offline)
    const buttons = screen.getAllByRole<HTMLButtonElement>('button')
    expect(buttons).toHaveLength(labels)
    expect(buttons.filter((button) => !button.disabled)).toHaveLength(enabled)
  })
})
