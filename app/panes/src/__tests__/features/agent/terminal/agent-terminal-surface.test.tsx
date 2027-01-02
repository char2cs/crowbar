import { createElement, type ComponentProps } from 'react'
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { AgentTerminalSurface } from '@/features/agent/terminal/agent-terminal-surface'
import * as lazyTerminal from '@/features/terminal/components/lazy-xterm-terminal'
import * as platform from '@/lib/shell/platform'
import { provider } from '@/__tests__/__fixtures__/chat/agent-chat'

vi.spyOn(lazyTerminal, 'LazyXtermTerminal').mockImplementation(
  ({
    sessionId,
    isActive,
    isVisible,
  }: {
    sessionId: string
    isActive?: boolean
    isVisible?: boolean
  }) =>
    createElement('div', {
      'data-testid': 'xterm',
      'data-session-id': sessionId,
      'data-active': String(isActive),
      'data-visible': String(isVisible),
    }),
)

type Props = ComponentProps<typeof AgentTerminalSurface>

function surface(over: Partial<Props> = {}) {
  const props: Props = {
    wsId: 'w1',
    chatId: 'c1',
    paneId: 'p1',
    attachment: { state: 'idle' },
    presentation: 'terminal',
    splitting: false,
    focused: false,
    basis: 50,
    isActivePane: true,
    isVisible: true,
    gridSlack: 0,
    providers: [provider('claude', 'Claude', { hasTerminal: true })],
    activeProviderId: 'claude',
    switchDisabled: false,
    splitEnabled: false,
    onSwitchProvider: vi.fn(),
    onSelectPresentation: vi.fn(),
    onTakeFocus: vi.fn(),
    onDeadSpaceMouseDown: vi.fn(),
    terminalRef: { current: null },
    onStartSession: vi.fn(),
    offline: false,
    headerClearancePx: 0,
    ...over,
  }
  render(<AgentTerminalSurface {...props} />)
  return props
}

describe('AgentTerminalSurface', () => {
  it.each([
    {
      name: 'an attached terminal',
      attachment: { state: 'attached', sessionId: 'pty1' },
      shown: () => expect(screen.getByTestId('xterm')).toHaveAttribute('data-session-id', 'pty1'),
    },
    {
      name: 'a notice when the agent has no terminal to attach',
      attachment: { state: 'attached', sessionId: '' },
      shown: () => expect(screen.getByText(/no terminal view attached/i)).toBeInTheDocument(),
    },
    {
      name: 'the reviving message',
      attachment: { state: 'reviving', message: 'Resuming this chat…' },
      shown: () => expect(screen.getByText('Resuming this chat…')).toBeInTheDocument(),
    },
    {
      name: 'a Start session button when idle',
      attachment: { state: 'idle' },
      shown: () => expect(screen.getByTestId('pane-resume')).toBeEnabled(),
    },
  ] as const)('shows $name', ({ attachment, shown }) => {
    surface({ attachment })
    shown()
  })

  it('starts the session from the idle button, which waits while the host is offline', () => {
    const online = surface()
    fireEvent.click(screen.getByTestId('pane-resume'))
    expect(online.onStartSession).toHaveBeenCalledTimes(1)
  })

  it('disables Start session and says why while the host is offline', () => {
    surface({ offline: true })
    expect(screen.getByTestId('pane-resume')).toBeDisabled()
    expect(screen.getByText(/a session can start once the host is back/i)).toBeInTheDocument()
  })

  it.each([
    { presentation: 'chat', visible: 'false', active: 'true' },
    { presentation: 'terminal', visible: 'true', active: 'true' },
  ] as const)('keeps the terminal $presentation-side visible=$visible', (c) => {
    surface({ attachment: { state: 'attached', sessionId: 'pty1' }, presentation: c.presentation })
    const term = screen.getByTestId('xterm')
    expect(term).toHaveAttribute('data-visible', c.visible)
    expect(term).toHaveAttribute('data-active', c.presentation === 'terminal' ? 'true' : 'false')
  })

  it('draws no notices or controls behind the chat', () => {
    surface({ presentation: 'chat' })
    expect(screen.queryByTestId('pane-resume')).toBeNull()
    expect(screen.queryByRole('tablist')).toBeNull()
  })

  it.each([
    { name: 'a provider with a terminal', hasTerminal: true, tabs: true },
    { name: 'a provider with none', hasTerminal: false, tabs: false },
  ])('offers the view switch for $name', ({ hasTerminal, tabs }) => {
    surface({ providers: [provider('claude', 'Claude', { hasTerminal })] })
    expect(screen.queryByRole('tablist', { name: 'View' }) !== null).toBe(tabs)
  })

  it.each([
    { name: 'the terminal alone', over: { presentation: 'terminal' }, keys: true },
    { name: 'the side of a split in use', over: { splitting: true, focused: true }, keys: true },
    { name: 'the side of a split not in use', over: { splitting: true }, keys: false },
    { name: 'the chat', over: { presentation: 'chat' }, keys: false },
  ] as const)('gives a finger the keys it lacks for $name', ({ over, keys }) => {
    vi.spyOn(platform, 'isPhone').mockReturnValue(true)
    const attachment = { state: 'attached', sessionId: 'pty1' } as const
    surface({ attachment, presentation: 'split', ...over })
    expect(screen.queryByRole('button', { name: 'Escape' }) !== null).toBe(keys)
  })

  it.each([
    { device: 'a phone', phone: true, controls: false, foot: true },
    { device: 'a computer', phone: false, controls: true, foot: false },
  ])(
    'on $device keeps its controls at the top: $controls, and room for the bar: $foot',
    ({ phone, controls, foot }) => {
      vi.spyOn(platform, 'isPhone').mockReturnValue(phone)
      const footRef = vi.fn()
      surface({ footRef })
      expect(screen.queryByRole('tablist', { name: 'View' }) !== null).toBe(controls)
      expect(footRef.mock.calls.length > 0).toBe(foot)
    },
  )

  it('takes focus on a split surface, and only then', () => {
    const split = surface({ splitting: true, focused: true })
    fireEvent.mouseDown(screen.getByTestId('agent-terminal-surface'))
    expect(split.onDeadSpaceMouseDown).toHaveBeenCalledTimes(1)
    expect(screen.getByTestId('agent-terminal-surface')).toHaveAttribute(
      'data-surface-focused',
      'true',
    )
  })

  it('ignores dead-space clicks when not split', () => {
    const single = surface()
    fireEvent.mouseDown(screen.getByTestId('agent-terminal-surface'))
    expect(single.onDeadSpaceMouseDown).not.toHaveBeenCalled()
  })
})
