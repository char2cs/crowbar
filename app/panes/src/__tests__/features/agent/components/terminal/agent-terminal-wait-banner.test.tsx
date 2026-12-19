import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { AgentTerminalWaitBanner } from '@/features/agent/components/terminal/agent-terminal-wait-banner'
import { TERMINAL_WAIT_TRUST } from '@/features/agent/api/chat/agent-chat-reads'

const wordings = [
  {
    name: 'names the prompt when Crowbar recognises it',
    kind: TERMINAL_WAIT_TRUST,
    providerLabel: 'Claude',
    said: 'Claude is asking whether you trust this folder.',
  },
  {
    name: 'says only that input is wanted when it cannot identify the prompt',
    kind: '',
    providerLabel: 'Codex',
    said: 'Codex is waiting for input in its terminal',
  },
  {
    name: 'falls back to the generic wording for a kind it does not know',
    kind: 'some_future_prompt',
    providerLabel: 'Claude',
    said: 'Claude is waiting for input in its terminal',
  },
  {
    name: 'falls back to a neutral subject when the provider is not known yet',
    kind: '',
    providerLabel: '',
    said: 'The agent is waiting for input',
  },
]

describe('AgentTerminalWaitBanner', () => {
  it.each(wordings)('$name', ({ kind, providerLabel, said }) => {
    render(
      <AgentTerminalWaitBanner
        kind={kind}
        providerLabel={providerLabel}
        onOpenTerminal={vi.fn()}
      />,
    )

    expect(screen.getByRole('alert')).toHaveTextContent(said)
  })

  it('does not call an unrecognised prompt a trust question', () => {
    render(<AgentTerminalWaitBanner kind="" providerLabel="Codex" onOpenTerminal={vi.fn()} />)

    expect(screen.getByRole('alert')).not.toHaveTextContent('trust')
  })

  it('offers only the terminal when the prompt declares no answers', () => {
    const onOpenTerminal = vi.fn()
    render(
      <AgentTerminalWaitBanner
        kind={TERMINAL_WAIT_TRUST}
        providerLabel="Claude"
        onOpenTerminal={onOpenTerminal}
      />,
    )

    const buttons = screen.getAllByRole('button')
    expect(buttons).toHaveLength(1)
    fireEvent.click(buttons[0]!)
    expect(onOpenTerminal).toHaveBeenCalledTimes(1)
  })

  it('puts each declared answer beside the terminal button', () => {
    const onAnswer = vi.fn()
    const onOpenTerminal = vi.fn()
    render(
      <AgentTerminalWaitBanner
        kind={TERMINAL_WAIT_TRUST}
        providerLabel="Claude"
        onOpenTerminal={onOpenTerminal}
        answers={[{ id: 'accept', label: 'Trust workspace' }]}
        onAnswer={onAnswer}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Trust workspace' }))
    expect(onAnswer).toHaveBeenCalledWith('accept')
    expect(onOpenTerminal).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: /Open Terminal/ })).toBeInTheDocument()
  })
})
