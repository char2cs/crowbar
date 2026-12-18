import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ChatHeaderSlot } from '@/features/agent/hooks/pane/chat-header-slot'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'

describe('ChatHeaderSlotProvider', () => {
  it('renders its children around the slot', () => {
    render(
      <ChatHeaderSlotProvider>
        <ChatHeaderSlot />
        <p>chat</p>
      </ChatHeaderSlotProvider>,
    )
    expect(screen.getByText('chat')).toBeTruthy()
  })
})
