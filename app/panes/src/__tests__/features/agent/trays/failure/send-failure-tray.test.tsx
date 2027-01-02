import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { chatStore } from '@/features/agent/stores/chat-store'
import { SendFailureTray } from '@/features/agent/trays/failure/send-failure-tray'

beforeEach(resetChatStore)

describe('SendFailureTray', () => {
  it('renders nothing while no send has failed', () => {
    const { container } = render(<SendFailureTray chatId="chat-1" />)
    expect(container).toBeEmptyDOMElement()
  })

  it('says in plain words that the message is back, until it is dismissed', () => {
    const failure = { message: 'fetch failed: ECONNRESET' }
    chatStore.setState({ refused: { 'chat-1': { requestId: 'r1', text: 'ship it', failure } } })
    render(<SendFailureTray chatId="chat-1" />)
    expect(screen.getByTestId('agent-send-failure')).toHaveTextContent('Your message was not sent')
    expect(screen.getByTestId('agent-failed-hint')).toHaveTextContent(/back in the box/)
    expect(screen.queryByText(/ECONNRESET/)).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Dismiss' }))

    expect(screen.queryByTestId('agent-send-failure')).toBeNull()
  })
})
