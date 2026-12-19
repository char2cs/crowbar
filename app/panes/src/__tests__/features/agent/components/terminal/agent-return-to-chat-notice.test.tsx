import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { AgentReturnToChatNotice } from '@/features/agent/components/terminal/agent-return-to-chat-notice'

describe('AgentReturnToChatNotice', () => {
  it.each([
    { button: 'Return to Chat', fires: 'onReturn' },
    { button: 'Dismiss', fires: 'onDismiss' },
  ] as const)('$button calls only $fires', ({ button, fires }) => {
    const handlers = { onReturn: vi.fn(), onDismiss: vi.fn() }
    render(<AgentReturnToChatNotice {...handlers} />)

    fireEvent.click(screen.getByRole('button', { name: button }))

    expect(handlers[fires]).toHaveBeenCalledTimes(1)
    const other = fires === 'onReturn' ? handlers.onDismiss : handlers.onReturn
    expect(other).not.toHaveBeenCalled()
  })
})
