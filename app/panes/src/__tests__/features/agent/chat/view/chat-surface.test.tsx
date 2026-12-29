import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import { ChatSurface } from '@/features/agent/chat/view/chat-surface'
import type { ChatInput } from '@/features/agent/chat/input/chat-input'
import type { ChatState } from '@/features/agent/chat/chat-state'

vi.mock('@/features/agent/chat/view/chat-body', () => ({ ChatBody: () => <div>body</div> }))
vi.mock('@/features/agent/controls/chat-view-switch', () => ({
  ChatViewSwitch: (p: { splitEnabled: boolean }) => (
    <div>{p.splitEnabled ? 'split on' : 'split off'}</div>
  ),
}))

const stateOf = ({ hotswap, bar = 9 }: { hotswap: boolean; bar?: number }) =>
  ({
    view: { provider: { hotswap } },
    feed: { facts: { working: false } },
    blank: { dock: { dockHeight: 120.4, scrollbarWidth: bar } },
  }) as unknown as ChatState

const propsOf = ({ splitEnabled }: { splitEnabled: boolean }) =>
  ({
    wsId: 'ws-1',
    presentation: 'chat',
    splitEnabled,
    headerClearancePx: 40,
  }) as unknown as AgentChatViewProps

const input = {} as ChatInput

describe('ChatSurface', () => {
  it('exposes the dock geometry as css variables', () => {
    render(
      <ChatSurface
        props={propsOf({ splitEnabled: false })}
        state={stateOf({ hotswap: true })}
        input={input}
      />,
    )
    const surface = screen.getByRole('region', { name: 'Agent chat' })
    expect(surface.style.getPropertyValue('--agent-header-clearance')).toBe('40px')
    expect(surface.style.getPropertyValue('--agent-dock-h')).toBe('120px')
    expect(surface.style.getPropertyValue('--agent-scrollbar-w')).toBe('9px')
    expect(screen.getByText('body')).toBeInTheDocument()
  })

  it.each([
    { name: 'an overlay scrollbar, which takes no width', bar: 0, lane: '14px' },
    { name: 'a scrollbar narrower than the overlay one', bar: 9, lane: '14px' },
    { name: 'a wider scrollbar', bar: 16, lane: '16px' },
  ])('keeps a lane for $name', ({ bar, lane }) => {
    const state = stateOf({ hotswap: true, bar })
    render(<ChatSurface props={propsOf({ splitEnabled: false })} state={state} input={input} />)
    const surface = screen.getByRole('region', { name: 'Agent chat' })
    expect(surface.style.getPropertyValue('--agent-scrollbar-lane')).toBe(lane)
  })

  it.each([
    { splitEnabled: true, hotswap: true, shown: 'split on' },
    { splitEnabled: true, hotswap: false, shown: 'split off' },
    { splitEnabled: false, hotswap: true, shown: 'split off' },
  ])(
    'split $splitEnabled with hotswap $hotswap shows $shown',
    ({ splitEnabled, hotswap, shown }) => {
      render(
        <ChatSurface
          props={propsOf({ splitEnabled })}
          state={stateOf({ hotswap })}
          input={input}
        />,
      )
      expect(screen.getByText(shown)).toBeInTheDocument()
    },
  )
})
