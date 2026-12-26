import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { McpServerBadge } from '@/features/agent/transcript/rows/work/mcp-server-badge'

describe('McpServerBadge', () => {
  it('names the server', () => {
    render(<McpServerBadge server="crowbar" />)
    expect(screen.getByTestId('agent-mcp-server')).toHaveTextContent('crowbar')
  })

  it('gives a server the same hue every time, one of the five in use', () => {
    render(<McpServerBadge server="echo" />)
    const hue = screen.getByTestId('agent-mcp-server').getAttribute('data-hue')
    expect(hue).toMatch(/^[1-5]$/)
    render(<McpServerBadge server="echo" />)
    expect(
      screen.getAllByTestId('agent-mcp-server').map((el) => el.getAttribute('data-hue')),
    ).toEqual([hue, hue])
  })
})
