import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { ModelSections } from '@/features/agent/controls/model/model-sections'
import { buildSections } from '@/features/agent/controls/provider/provider-section'

const claude = { id: 'claude', displayName: 'Claude', icon: '', models: ['sonnet', 'opus'] }
const codex = { id: 'codex', displayName: 'Codex', icon: '', models: ['gpt-5'] }
const providers = [claude, codex] as AgentProvider[]

function draw(query = '', highlight = 0) {
  const onHighlight = vi.fn()
  const onPick = vi.fn()
  const sections = buildSections(providers, query, { provider: providers[0], model: 'opus' })
  render(
    <ModelSections
      sections={sections}
      query={query}
      highlight={highlight}
      onHighlight={onHighlight}
      onPick={onPick}
    />,
  )
  return { onHighlight, onPick }
}

describe('ModelSections', () => {
  it('lists each provider with its models', () => {
    draw()
    expect(screen.getAllByRole('menuitem').map((row) => row.textContent)).toEqual([
      'sonnet',
      'opus',
      'gpt-5',
    ])
    expect(screen.getByText('Claude')).toBeInTheDocument()
    expect(screen.getByText('Codex')).toBeInTheDocument()
  })

  it('names the query when nothing matches', () => {
    draw('zzz')
    expect(screen.getByText(/No matches for/)).toHaveTextContent('zzz')
  })

  it.each([
    { name: 'picks a row with its provider', row: 'gpt-5', picked: ['codex', 'gpt-5'], hovered: 2 },
    {
      name: 'picks within the first section',
      row: 'sonnet',
      picked: ['claude', 'sonnet'],
      hovered: 0,
    },
  ])('$name', ({ row, picked, hovered }) => {
    const { onPick, onHighlight } = draw()
    const target = screen.getByRole('menuitem', { name: row })
    fireEvent.mouseEnter(target)
    fireEvent.click(target)
    expect(onHighlight).toHaveBeenCalledWith(hovered)
    expect(onPick.mock.calls[0]?.[0].id).toBe(picked[0])
    expect(onPick.mock.calls[0]?.[1]).toBe(picked[1])
  })
})
