import { DndContext } from '@dnd-kit/core'
import { SortableContext } from '@dnd-kit/sortable'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/settings/components/tabs/provider-order/sortable-provider-row.test.tsx
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { SortableProviderRow } from '@/features/settings/components/tabs/provider-order/sortable-provider-row'
=======
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { SortableProviderRow } from '@/features/settings/components/tabs/provider-order/sortable-provider-row'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/settings/components/tabs/sortable-provider-row.test.tsx

const provider = (patch: Partial<AgentProvider> = {}): AgentProvider => ({
  id: 'codex',
  displayName: 'Codex',
  icon: '<svg></svg>',
  connected: true,
  enabled: true,
  mcpEnabled: false,
  modelSelect: false,
  effortSelect: false,
  compaction: false,
  hasTerminal: true,
  hotswap: false,
  terminalStartHere: false,
  ...patch,
})

function renderRow(subject: AgentProvider, onToggle = vi.fn(), onToggleTools = vi.fn()) {
  render(
    <DndContext>
      <SortableContext items={[subject.id]}>
        <SortableProviderRow provider={subject} onToggle={onToggle} onToggleTools={onToggleTools} />
      </SortableContext>
    </DndContext>,
  )
}

describe('SortableProviderRow', () => {
  it.each([
    [true, 'true', 'Installed'],
    [false, 'false', 'Not installed'],
  ])('reports connected=%s', (connected, attribute, label) => {
    renderRow(provider({ connected }))

    const dot = screen.getByTestId('provider-connected-codex')
    expect(dot).toHaveAttribute('data-connected', attribute)
    expect(dot).toHaveAttribute('aria-label', label)
  })

  it('reports each switch to its own handler', async () => {
    const onToggle = vi.fn()
    const onToggleTools = vi.fn()
    renderRow(provider(), onToggle, onToggleTools)

    await userEvent.click(screen.getByTestId('provider-toggle-codex'))
    await userEvent.click(screen.getByTestId('provider-tools-toggle-codex'))

    expect(onToggle).toHaveBeenCalledWith({ id: 'codex', enabled: false })
    expect(onToggleTools).toHaveBeenCalledWith({ id: 'codex', enabled: true })
  })

  it('offers a handle to reorder the row', () => {
    renderRow(provider())

    expect(screen.getByRole('button', { name: 'Reorder Codex' })).toBeInTheDocument()
  })
})
