import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import { loadOlder } from '@/features/agent/stores/feed/chat-feed'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import { OlderNotice } from '@/features/agent/transcript/older-notice'

vi.mock('@/features/agent/stores/feed/chat-feed', () => ({ loadOlder: vi.fn() }))

const holding = (older?: 'missing') =>
  chatStore.setState({ feeds: { 'chat-1': { ...emptyFeed(), older } } })

beforeEach(() => vi.mocked(loadOlder).mockClear())

describe('OlderNotice', () => {
  it('says that older messages are missing and asks for them again', () => {
    holding('missing')
    render(<OlderNotice chatId="chat-1" />)
    expect(screen.getByRole('status')).toHaveTextContent('Couldn’t load older messages.')
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(loadOlder).toHaveBeenCalledWith('chat-1')
  })

  it('says nothing while nothing is missing', () => {
    holding()
    const { container } = render(<OlderNotice chatId="chat-1" />)
    expect(container).toBeEmptyDOMElement()
  })
})
