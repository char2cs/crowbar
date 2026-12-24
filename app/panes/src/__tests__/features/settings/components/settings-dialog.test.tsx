import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  updateProviderPreferences: vi.fn(),
  listProviders: vi.fn().mockResolvedValue([]),
  getDefaultPermissionLevel: vi.fn().mockResolvedValue('guarded'),
  updateDefaultPermissionLevel: vi.fn(),
  getDescriptorReports: vi.fn().mockResolvedValue([]),
  PERMISSION_LEVEL_OPTIONS: [
    { value: 'guarded', label: 'Guarded' },
    { value: 'trusted', label: 'Trusted' },
    { value: 'full-auto', label: 'Full Auto' },
  ],
}))

const api = vi.hoisted(() => ({ fetch: vi.fn() }))
vi.mock('@/lib/api/fetch', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/fetch')>()),
  apiFetch: api.fetch,
}))

import {
  ExtensionDaemon,
  extensionRecord,
  grantOf,
} from '@/__tests__/__fixtures__/daemon/extension-daemon'
import SettingsDialog from '@/features/settings/components/settings-dialog'
import { SETTINGS_TAB_ITEMS } from '@/features/settings/components/nav/settings-tab-items'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import {
  destroyWorkspaceStore,
  getOrCreateWorkspaceStore,
  setActiveWorkspaceId,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'

const CLAUDE: AgentProvider = {
  id: 'claude',
  displayName: 'Claude',
  icon: '<svg></svg>',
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

beforeEach(() => {
  getOrCreateWorkspaceStore('w1')
  act(() => {
    setActiveWorkspaceId('w1')
    useAgentProvidersStore.setState({ providers: [CLAUDE], status: 'ready' })
    useUIState.getState().setSettingsInitialTab('providers')
  })
})

afterEach(() => {
  cleanup()
  act(() => {
    setActiveWorkspaceId(null)
    useUIState.getState().setSettingsInitialTab('appearance')
  })
  useAgentProvidersStore.setState({ providers: [], status: 'idle' })
  destroyWorkspaceStore('w1')
})

describe('Settings dialog — Agents tab registration', () => {
  it.each([
    ['lists the tab under its providers id', (ids: string[]) => ids.includes('providers')],
    ['never keys it as agents', (ids: string[]) => !ids.includes('agents')],
  ])('%s', (_name, holds) => {
    expect(holds(SETTINGS_TAB_ITEMS.map((t) => t.id))).toBe(true)
  })

  it('reads "Agents" in the rail', () => {
    expect(SETTINGS_TAB_ITEMS.find((t) => t.id === 'providers')?.label).toBe('Agents')
  })

  it('renders the real ProvidersSettings when opened on the providers tab', () => {
    render(<SettingsDialog isOpen onClose={() => {}} />)
    expect(screen.getByTestId('provider-connected-claude')).toBeInTheDocument()
    expect(screen.getByTestId('provider-toggle-claude')).toBeInTheDocument()
  })
})

describe('Settings dialog — outside the desktop app', () => {
  it('offers no Browser settings, since there is no browser pane to apply them to', () => {
    render(<SettingsDialog isOpen onClose={() => {}} />)
    expect(screen.queryByRole('tab', { name: 'Browser' })).toBeNull()
  })
})

describe('Settings dialog — Extensions', () => {
  let daemon: ExtensionDaemon

  beforeEach(() => {
    daemon = new ExtensionDaemon()
    daemon.records = [extensionRecord('git', { name: 'Git', desired: 'enabled', state: 'running' })]
    daemon.grants = [grantOf('git', 'process:git')]
    api.fetch.mockImplementation(daemon.fetch)
  })

  const open = async () => {
    act(() => useUIState.getState().openSettingsDialog('extensions'))
    render(<SettingsDialog isOpen onClose={() => {}} />)
    return screen.findByRole('switch', { name: 'Turn Git on' })
  }
  const click = (name: string) => fireEvent.click(screen.getByRole('button', { name }))

  it('shows the page it was asked for', async () => {
    expect(await open()).toBeChecked()
    expect(SETTINGS_TAB_ITEMS.find((t) => t.id === 'extensions')?.label).toBe('Extensions')
  })

  it('turns one off at once, and back on when the daemon refuses', async () => {
    daemon.grants = [grantOf('git', 'process:git', 'approved')]
    const toggle = await open()

    fireEvent.click(toggle)

    expect(toggle).not.toBeChecked()
    expect(daemon.writes).toEqual([
      expect.objectContaining({ path: '/v1/extensions/git/disable', method: 'POST' }),
    ])
    await act(async () => daemon.held[0].reject(new Error('no disk')))
    await waitFor(() => expect(toggle).toBeChecked())
    expect(screen.getByRole('alert')).toHaveTextContent('no disk')
  })

  it('approves a permission at once and takes it back when refused', async () => {
    await open()
    click('Git details')

    click('Approve Run git')

    expect(screen.getByRole('button', { name: 'Revoke Run git' })).toBeInTheDocument()
    expect(daemon.writes).toEqual([
      expect.objectContaining({
        path: '/v1/permissions',
        body: { extension: 'git', grant: 'process:git' },
      }),
    ])
    await act(async () => daemon.held[0].reject(new Error('no disk')))
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Approve Run git' })).toBeInTheDocument(),
    )
  })
})
