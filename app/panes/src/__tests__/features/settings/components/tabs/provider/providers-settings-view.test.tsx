import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'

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
    onRemove={vi.fn()}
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

  it('shows no tools switch for an agent that cannot use them', () => {
    render(view([{ ...provider, mcpSupported: false }], 'ready'))

    expect(screen.queryByTestId('provider-tools-toggle-codex')).not.toBeInTheDocument()
    expect(screen.getByTestId('provider-toggle-codex')).toBeInTheDocument()
  })

  it.each([
    [true, 1],
    [false, 0],
    [undefined, 0],
  ])('with custom=%s shows %i Custom tag and Remove button', (custom, count) => {
    render(view([{ ...provider, custom }], 'ready'))

    expect(screen.queryAllByText('Custom')).toHaveLength(count)
    expect(screen.queryAllByRole('button', { name: 'Remove Codex' })).toHaveLength(count)
  })

  it('labels the tools switch for what it does, not for the protocol behind it', () => {
    render(view([provider], 'ready'))

    expect(screen.getByLabelText("Let Codex use Crowbar's tools")).toBeInTheDocument()
    expect(document.body.textContent).not.toMatch(/MCP/i)
  })
})
