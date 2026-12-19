import { render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/settings/components/tabs/provider-order/sortable-provider-list.test.tsx
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { SortableProviderList } from '@/features/settings/components/tabs/provider-order/sortable-provider-list'
=======
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { SortableProviderList } from '@/features/settings/components/tabs/provider-order/sortable-provider-list'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/settings/components/tabs/sortable-provider-list.test.tsx

const provider = (id: string): AgentProvider => ({
  id,
  displayName: id,
  icon: '',
  connected: true,
  enabled: true,
  mcpEnabled: true,
  modelSelect: false,
  effortSelect: false,
  compaction: false,
  hasTerminal: true,
  hotswap: false,
  terminalStartHere: false,
})

describe('SortableProviderList', () => {
  it('lists every provider in order under a column header', () => {
    render(
      <SortableProviderList
        providers={[provider('claude'), provider('codex')]}
        onToggle={vi.fn()}
        onToggleTools={vi.fn()}
        onReorder={vi.fn()}
      />,
    )

    const handles = screen.getAllByRole('button', { name: /^Reorder / })
    expect(handles.map((h) => h.getAttribute('aria-label'))).toEqual([
      'Reorder claude',
      'Reorder codex',
    ])
    expect(
      within(screen.getByTestId('provider-columns-header')).getByText('Tools'),
    ).toBeInTheDocument()
  })
})
