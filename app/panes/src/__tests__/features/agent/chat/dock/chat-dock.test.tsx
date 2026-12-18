import { render, screen } from '@testing-library/react'
import type { ComponentProps } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { ChatDock } from '@/features/agent/chat/dock/chat-dock'

vi.mock('@/features/agent/trays/top-tray', () => ({ TopTray: () => <i data-testid="top" /> }))
vi.mock('@/features/agent/composer/agent-composer', () => ({
  AgentComposer: (p: { placement: string }) => (
    <i data-testid="composer" data-place={p.placement} />
  ),
}))
vi.mock('@/features/agent/controls/provider/provider-bar', () => ({
  ProviderBar: () => <i data-testid="footer" />,
}))

const props = (over: Partial<ComponentProps<typeof ChatDock>> = {}) =>
  ({
    wsId: 'ws',
    chatId: 'chat',
    blank: false,
    dockRef: null,
    plan: undefined,
    providers: [],
    failureActions: {},
    onEditPrompt: vi.fn(),
    pickers: <i data-testid="pickers" />,
    error: '',
    composer: {},
    footer: {},
    ...over,
  }) as unknown as ComponentProps<typeof ChatDock>

describe('ChatDock', () => {
  it.each([
    { blank: false, place: 'dock', shown: true },
    { blank: true, place: 'document', shown: false },
  ])('blank=$blank places the composer in the $place', ({ blank, place, shown }) => {
    render(<ChatDock {...props({ blank })} />)
    for (const id of ['top', 'pickers', 'footer']) {
      expect(!!screen.queryByTestId(id)).toBe(shown)
    }
    expect(screen.getByTestId('composer')).toHaveAttribute('data-place', place)
  })

  it.each([
    { note: undefined, error: '', hasNote: false, hasAlert: false },
    { note: 'No agent yet', error: 'Send failed', hasNote: true, hasAlert: true },
  ])('note=$note error=$error', ({ note, error, hasNote, hasAlert }) => {
    render(<ChatDock {...props({ note, error })} />)
    expect(!!screen.queryByTestId('agent-session-note')).toBe(hasNote)
    expect(!!screen.queryByRole('alert')).toBe(hasAlert)
  })
})
