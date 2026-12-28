import { render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { ProviderColumnHeader } from '@/features/settings/components/tabs/provider/provider-column-header'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'
import { SortableProviderList } from '@/features/settings/components/tabs/provider-order/sortable-provider-list'

const provider = (id: string, displayName: string): AgentProvider => ({
  id,
  displayName,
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

const renderList = (providers: AgentProvider[]) =>
  render(
    <SortableProviderList
      providers={providers}
      onToggle={vi.fn()}
      onToggleTools={vi.fn()}
      onRemove={vi.fn()}
      onReorder={vi.fn()}
    />,
  )

const two = [provider('codex', 'Codex'), provider('claude', 'Claude')]

describe('ProviderColumnHeader', () => {
  it.each([['Installed'], ['Tools'], ['Enabled']])('titles the %s column', (title) => {
    render(<ProviderColumnHeader />)

    expect(screen.getByText(title)).toBeInTheDocument()
  })

  it('stays out of the accessibility tree', () => {
    render(<ProviderColumnHeader />)

    expect(screen.getByTestId('provider-columns-header')).toHaveAttribute('aria-hidden', 'true')
  })

  it('titles each control column above the list', () => {
    renderList(two)

    const header = screen.getByTestId('provider-columns-header')
    expect(within(header).getByText('Installed')).toBeInTheDocument()
    expect(within(header).getByText('Tools')).toBeInTheDocument()
    expect(within(header).getByText('Enabled')).toBeInTheDocument()
  })

  it('retires the per-row Tools caption now the column is titled', () => {
    renderList(two)

    const captions = screen.getAllByText('Tools')
    expect(captions).toHaveLength(1)
    expect(captions[0]).toBe(
      within(screen.getByTestId('provider-columns-header')).getByText('Tools'),
    )
  })

  it('stays out of the accessibility tree without weakening the per-switch labels', () => {
    renderList([provider('codex', 'Codex')])

    expect(screen.getByTestId('provider-columns-header')).toHaveAttribute('aria-hidden', 'true')
    expect(screen.getByLabelText("Let Codex use Crowbar's tools")).toBeInTheDocument()
    expect(screen.getByLabelText('Enable Codex')).toBeInTheDocument()
    expect(screen.getByTestId('provider-connected-codex')).toHaveAttribute(
      'aria-label',
      'Installed',
    )
  })

  it('does not appear over the empty state', () => {
    render(
      <ProvidersSettingsView
        providers={[]}
        status="ready"
        onToggle={vi.fn()}
        onToggleTools={vi.fn()}
        onRemove={vi.fn()}
        onReorder={vi.fn()}
        permission={null}
      />,
    )

    expect(screen.getByText('No agents available.')).toBeInTheDocument()
    expect(screen.queryByTestId('provider-columns-header')).toBeNull()
  })
})
