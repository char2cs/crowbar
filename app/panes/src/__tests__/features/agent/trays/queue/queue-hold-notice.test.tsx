import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { QueueHoldNotice } from '@/features/agent/trays/queue/queue-hold-notice'
import { deferred } from '@/__tests__/__fixtures__/deferred'

afterEach(() => vi.restoreAllMocks())

describe('QueueHoldNotice', () => {
  it('says why the queue waits and sends it once on a tap', async () => {
    const answer = deferred<void>()
    const send = vi.spyOn(commands, 'sendQueued').mockReturnValue(answer.promise)
    render(<QueueHoldNotice wsId="ws" chatId="c1" hold={{ reason: 'daemon_restart' }} />)
    expect(screen.getByTestId('agent-failed-hint')).toHaveTextContent(/was restarted/)

    fireEvent.click(screen.getByRole('button', { name: 'Send' }))
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
    await act(async () => answer.resolve())

    expect(send.mock.calls).toEqual([['ws', 'c1']])
    expect(screen.getByRole('button', { name: 'Send' })).toBeEnabled()
  })

  it('cannot be sent while the computer is out of reach', () => {
    render(<QueueHoldNotice wsId="ws" chatId="c1" hold={{}} offline />)
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
  })
})
