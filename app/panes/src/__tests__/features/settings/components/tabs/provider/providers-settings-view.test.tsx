import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/settings/components/tabs/provider/providers-settings-view.test.tsx
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'
=======
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/settings/components/tabs/providers-settings-view.test.tsx

const provider: AgentProvider = {
  id: 'codex',
  displayName: 'Codex',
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
}

const view = (providers: AgentProvider[], status: 'ready' | 'loading' | 'failed') => (
  <ProvidersSettingsView
    providers={providers}
    status={status}
    onToggle={vi.fn()}
    onToggleTools={vi.fn()}
    onReorder={vi.fn()}
    permission={<span>permission-slot</span>}
    descriptor={<span>descriptor-slot</span>}
    footer={<span>footer-slot</span>}
  />
)

describe('ProvidersSettingsView', () => {
  it('shows the providers with the supplied slots', () => {
    render(view([provider], 'ready'))

    expect(screen.getByTestId('provider-toggle-codex')).toBeInTheDocument()
    for (const slot of ['permission-slot', 'descriptor-slot', 'footer-slot'])
      expect(screen.getByText(slot)).toBeInTheDocument()
  })

  it.each([
    ['loading', 'providers-loading'],
    ['failed', 'providers-unavailable'],
  ] as const)('shows the %s notice instead of a list when there are no providers', (status, id) => {
    render(view([], status))

    expect(screen.getByTestId(id)).toBeInTheDocument()
    expect(screen.queryByTestId('provider-columns-header')).toBeNull()
  })
})
