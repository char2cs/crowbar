import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  updateProviderPreferences: vi.fn(),
  listGlobalProviders: vi.fn(),
}))
vi.mock('@/features/window/stores/notice/toast-store', () => ({ toast: { error: vi.fn() } }))

import {
  listGlobalProviders,
  updateProviderPreferences,
} from '@/features/agent/api/provider/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { useProvidersSettings } from '@/features/settings/hooks/provider/use-providers-settings'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { toast } from '@/features/window/stores/notice/toast-store'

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
const seeded = [provider('claude'), provider('codex')]

beforeEach(() => {
  vi.mocked(updateProviderPreferences).mockReset()
  vi.mocked(listGlobalProviders).mockReset().mockResolvedValue(seeded)
  vi.mocked(toast.error).mockReset()
  useAgentProvidersStore.setState({ providers: seeded, status: 'ready', remote: {} })
})

describe('useProvidersSettings', () => {
  it.each([
    ['toggle', 'enable', { id: 'claude', disabled: true, mcpDisabled: false }],
    ['toggleTools', 'tools', { id: 'claude', disabled: false, mcpDisabled: true }],
  ] as const)(
    '%s saves the full ordered list with only %s flipped',
    async (method, _name, first) => {
      vi.mocked(updateProviderPreferences).mockResolvedValue(seeded)
      const { result } = renderHook(() => useProvidersSettings())

      act(() => result.current[method]({ id: 'claude', enabled: false }))

      await waitFor(() => expect(updateProviderPreferences).toHaveBeenCalledTimes(1))
      expect(updateProviderPreferences).toHaveBeenCalledWith([
        first,
        { id: 'codex', disabled: false, mcpDisabled: false },
      ])
    },
  )

  it('reorders by saving the new order', async () => {
    vi.mocked(updateProviderPreferences).mockResolvedValue(seeded)
    const { result } = renderHook(() => useProvidersSettings())

    act(() => result.current.reorder(['codex', 'claude']))

    await waitFor(() => expect(updateProviderPreferences).toHaveBeenCalled())
    expect(vi.mocked(updateProviderPreferences).mock.calls[0][0].map((p) => p.id)).toEqual([
      'codex',
      'claude',
    ])
  })

  it('restores the list and says so when saving fails', async () => {
    vi.mocked(updateProviderPreferences).mockRejectedValue(new Error('down'))
    const { result } = renderHook(() => useProvidersSettings())

    act(() => result.current.toggle({ id: 'claude', enabled: false }))

    await waitFor(() =>
      expect(toast.error).toHaveBeenCalledWith('Could not save providers', expect.any(String)),
    )
    expect(useAgentProvidersStore.getState().providers[0].enabled).toBe(true)
  })

  it('routes a remote host through its own id', async () => {
    vi.mocked(updateProviderPreferences).mockResolvedValue([])
    useAgentProvidersStore.setState({ remote: { h1: seeded } })
    const { result } = renderHook(() => useProvidersSettings('h1'))

    act(() => result.current.toggle({ id: 'claude', enabled: false }))

    await waitFor(() =>
      expect(updateProviderPreferences).toHaveBeenCalledWith(expect.any(Array), 'h1'),
    )
  })

  it('turning tools off PUTs mcpDisabled for that provider and leaves the others alone', async () => {
    vi.mocked(updateProviderPreferences).mockResolvedValue([
      { ...provider('claude'), mcpEnabled: false },
      provider('codex'),
    ])
    const { result } = renderHook(() => useProvidersSettings())

    act(() => result.current.toggleTools({ id: 'claude', enabled: false }))

    expect(updateProviderPreferences).toHaveBeenCalledWith([
      { id: 'claude', disabled: false, mcpDisabled: true },
      { id: 'codex', disabled: false, mcpDisabled: false },
    ])
    await waitFor(() => expect(result.current.providers[0].mcpEnabled).toBe(false))
    expect(result.current.providers[0].enabled).toBe(true)
  })

  it("keeps the tools switch off across a later toggle of the same provider's enable switch", async () => {
    vi.mocked(updateProviderPreferences)
      .mockResolvedValueOnce([{ ...provider('claude'), mcpEnabled: false }, provider('codex')])
      .mockResolvedValueOnce([
        { ...provider('claude'), enabled: false, mcpEnabled: false },
        provider('codex'),
      ])
    const { result } = renderHook(() => useProvidersSettings())

    act(() => result.current.toggleTools({ id: 'claude', enabled: false }))
    await waitFor(() => expect(result.current.providers[0].mcpEnabled).toBe(false))
    act(() => result.current.toggle({ id: 'claude', enabled: false }))

    expect(updateProviderPreferences).toHaveBeenNthCalledWith(2, [
      { id: 'claude', disabled: true, mcpDisabled: true },
      { id: 'codex', disabled: false, mcpDisabled: false },
    ])
    await waitFor(() => expect(result.current.providers[0].enabled).toBe(false))
    expect(result.current.providers[0].mcpEnabled).toBe(false)
  })
})
