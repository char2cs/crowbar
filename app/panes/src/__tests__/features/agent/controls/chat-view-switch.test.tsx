import { fireEvent, render, screen } from '@testing-library/react'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ChatViewSwitch } from '@/features/agent/controls/chat-view-switch'
import { ChatHeaderSlot } from '@/features/agent/hooks/pane/chat-header-slot'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'

afterEach(() => {
  setDevice('computer')
})

const props = {
  presentation: 'chat' as const,
  splitEnabled: false,
  hasTerminal: true,
  onSelect: vi.fn(),
}

describe('ChatViewSwitch', () => {
  it('sits in the pane header, where the terminal surface puts it', () => {
    const { container } = render(
      <ChatHeaderSlotProvider>
        <ChatHeaderSlot />
        <ChatViewSwitch {...props} />
      </ChatHeaderSlotProvider>,
    )
    const header = container.firstElementChild as HTMLElement
    expect(header).toContainElement(screen.getByRole('tablist', { name: 'View' }))
    fireEvent.click(screen.getByRole('tab', { name: 'Terminal' }))
    expect(props.onSelect).toHaveBeenCalledWith('terminal')
  })

  it('stays on the chat surface when the pane has no header row', () => {
    render(<ChatViewSwitch {...props} />)
    expect(screen.getByRole('tablist', { name: 'View' })).toBeInTheDocument()
  })

  it.each([
    {
      name: 'for fingers, whose switch is in the dock footer',
      device: 'phone' as const,
      over: {},
    },
    {
      name: 'on the terminal, which carries its own',
      device: 'computer' as const,
      over: { presentation: 'terminal' as const },
    },
    {
      name: 'for a provider with no terminal',
      device: 'computer' as const,
      over: { hasTerminal: false },
    },
  ])('is absent $name', ({ device, over }) => {
    setDevice(device)
    render(
      <ChatHeaderSlotProvider>
        <ChatHeaderSlot />
        <ChatViewSwitch {...props} {...over} />
      </ChatHeaderSlotProvider>,
    )
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument()
  })
})
