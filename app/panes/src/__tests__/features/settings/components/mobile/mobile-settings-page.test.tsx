import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/settings/components/mobile/mobile-settings-page.test.tsx
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { NativeAgentsSettings } from '@/features/window/native-chrome/types/screen/native-agents-settings'
import { MobileSettingsPage } from '@/features/settings/components/mobile/mobile-settings-page'
=======
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { NativeAgentsSettings } from '@/features/window/native-chrome/types/screen/native-agents-settings'
import { MobileSettingsPage } from '@/features/settings/components/mobile/mobile-settings-page'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/settings/components/mobile-settings-page.test.tsx
import { getDefaultSetting, useSettingsStore } from '@/features/settings/store'

await Promise.all([
  import('@/features/settings/components/tabs/appearance/appearance-settings'),
  import('@/features/settings/components/tabs/terminal/terminal-settings'),
  import('@/features/settings/components/mobile/mobile-agents-settings'),
])

type Shell = {
  webkit?: unknown
  __crowbarAgentsSettings?: (s: NativeAgentsSettings) => void
  __crowbarSettingsTab?: (tab: string | null) => void
}
const shell = window as unknown as Shell
const posted = vi.fn()

beforeEach(() => {
  posted.mockClear()
  shell.webkit = { messageHandlers: { settings: { postMessage: posted } } }
})
afterEach(() => {
  delete shell.webkit
  useSettingsStore.setState((s) => {
    s.settings.terminalCursorBlink = getDefaultSetting('terminalCursorBlink')
  })
})

const showTab = (tab: string | null) => act(() => shell.__crowbarSettingsTab!(tab))

describe('MobileSettingsPage', () => {
  it('draws nothing until the shell names a tab, then just that tab', async () => {
    render(<MobileSettingsPage />)
    await waitFor(() => expect(posted).toHaveBeenCalledWith({ type: 'settingsTabReady' }))
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument()
    expect(screen.queryByPlaceholderText('Search settings...')).not.toBeInTheDocument()
    showTab('appearance')
    expect(await screen.findByText('Color Theme')).toBeInTheDocument()
    showTab(null)
    expect(screen.queryByText('Color Theme')).not.toBeInTheDocument()
  })

  it('edits through the settings store the app reads', async () => {
    render(<MobileSettingsPage />)
    showTab('terminal')
    const before = useSettingsStore.getState().settings.terminalCursorBlink
    fireEvent.click((await screen.findAllByRole('switch'))[0])
    expect(useSettingsStore.getState().settings.terminalCursorBlink).toBe(!before)
  })

  it.each([
    { themeMode: 'system', label: 'Sync with System' },
    { themeMode: 'dark', label: 'Dark' },
  ] as const)('names the chosen $themeMode option by its label', async ({ themeMode, label }) => {
    useSettingsStore.setState((s) => {
      s.settings.themeMode = themeMode
    })
    render(<MobileSettingsPage />)
    showTab('appearance')
    expect(await screen.findByText(label)).toBeInTheDocument()
    expect(screen.queryByText(themeMode)).not.toBeInTheDocument()
  })

  it('draws the agents it is sent and sends edits back to the shell', async () => {
    render(<MobileSettingsPage />)
    showTab('providers')
    await waitFor(() => expect(posted).toHaveBeenCalledWith({ type: 'agentsSettingsReady' }))
    const agent = (id: string, displayName: string): AgentProvider =>
      ({
        id,
        displayName,
        icon: id,
        connected: true,
        enabled: true,
        mcpEnabled: true,
      }) as AgentProvider
    act(() =>
      shell.__crowbarAgentsSettings!({
        hostId: 'h1',
        hostName: 'dockerlab',
        status: 'ready',
        providers: [agent('claude', 'Claude Code'), agent('codex', 'Codex')],
        permissionLevel: 'trusted',
      }),
    )
    expect(screen.getByText('Claude Code')).toBeInTheDocument()
    expect(screen.getByTestId('default-permission-level-trigger')).toHaveTextContent('Trusted')
    fireEvent.click(screen.getByRole('switch', { name: 'Enable Claude Code' }))
    expect(posted).toHaveBeenCalledWith({ type: 'toggleProvider', id: 'claude', enabled: false })
  })
})
