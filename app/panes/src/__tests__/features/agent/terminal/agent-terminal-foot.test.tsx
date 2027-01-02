import { afterEach, describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { AgentTerminalFoot } from '@/features/agent/terminal/agent-terminal-foot'

const footer = { model: '', effort: '', telemetry: null, onSelectionChange: () => {} }

afterEach(() => document.body.replaceChildren())

describe('AgentTerminalFoot', () => {
  it('draws the chat’s bar into the room under the terminal', () => {
    const slot = document.body.appendChild(document.createElement('div'))
    render(
      <AgentTerminalFoot
        chatId="c1"
        slot={slot}
        footer={{ ...footer, viewSwitch: <button type="button">switch</button> }}
      />,
    )
    expect(slot).toContainElement(screen.getByRole('button', { name: 'switch' }))
  })
})
