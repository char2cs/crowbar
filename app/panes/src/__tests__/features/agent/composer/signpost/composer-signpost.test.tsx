import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { ComposerSignpost } from '@/features/agent/composer/signpost/composer-signpost'

describe('ComposerSignpost', () => {
  it('says why, with no button at all for a dormant chat', () => {
    const onOpenTerminal = vi.fn()
    render(
      <ComposerSignpost
        reason="dormant"
        message="Resume the provider before sending from Chat."
        onOpenTerminal={onOpenTerminal}
      />,
    )

    expect(screen.getByRole('status')).toHaveTextContent('Resume the provider')
    expect(screen.queryByRole('button')).toBeNull()
  })

  it.each([
    ['a provider that cannot take a typed prompt', 'unsupported', 'Cannot accept a prompt here.'],
    ['a CLI blocked where only its terminal can reach', 'terminal_wait', 'Waiting for trust'],
  ] as const)('offers the terminal for %s', (_, reason, message) => {
    const onOpenTerminal = vi.fn()
    render(<ComposerSignpost reason={reason} message={message} onOpenTerminal={onOpenTerminal} />)

    fireEvent.click(screen.getByRole('button', { name: /Terminal/ }))
    expect(onOpenTerminal).toHaveBeenCalled()
  })

  it('offers each declared answer next to the terminal, labelled from the descriptor', () => {
    const onAnswer = vi.fn()
    render(
      <ComposerSignpost
        reason="terminal_wait"
        message="This provider is waiting for you to trust the workspace"
        onOpenTerminal={vi.fn()}
        answers={[{ id: 'accept', label: 'Trust workspace' }]}
        onAnswer={onAnswer}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Trust workspace' }))
    expect(onAnswer).toHaveBeenCalledWith('accept')
    expect(screen.getByRole('button', { name: /Terminal/ })).toBeInTheDocument()
  })

  it('shows a spinner and no button while reviving', () => {
    const { container } = render(
      <ComposerSignpost reason="reviving" message="Resuming this chat…" onOpenTerminal={vi.fn()} />,
    )

    expect(screen.getByText('Resuming this chat…')).toBeInTheDocument()
    expect(container.querySelector('[data-flicker-spinner]')).toBeInTheDocument()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('offers Stop only when there is something to stop', () => {
    const onStop = vi.fn()
    const { rerender } = render(
      <ComposerSignpost reason="terminal_wait" message="Waiting" onOpenTerminal={vi.fn()} />,
    )
    expect(screen.queryByRole('button', { name: 'Stop this turn' })).toBeNull()

    rerender(
      <ComposerSignpost
        reason="terminal_wait"
        message="Waiting"
        onOpenTerminal={vi.fn()}
        onStop={onStop}
      />,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Stop this turn' }))
    expect(onStop).toHaveBeenCalled()
  })
})
