import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ChatViewSwitch } from '@/features/agent/controls/view/chat-view-switch'
import { ChatHeaderSlot } from '@/features/agent/hooks/pane/chat-header-slot'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/bridge/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/bridge/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))
afterEach(() => {
  platform.mobile = false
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
    { name: 'on the phone, whose switch is in the dock footer', mobile: true, over: {} },
    {
      name: 'on the terminal, which carries its own',
      mobile: false,
      over: { presentation: 'terminal' as const },
    },
    { name: 'for a provider with no terminal', mobile: false, over: { hasTerminal: false } },
  ])('is absent $name', ({ mobile, over }) => {
    platform.mobile = mobile
    render(
      <ChatHeaderSlotProvider>
        <ChatHeaderSlot />
        <ChatViewSwitch {...props} {...over} />
      </ChatHeaderSlotProvider>,
    )
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument()
  })
})
