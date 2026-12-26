import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'

const { listProvidersFn, listGlobalProvidersFn } = vi.hoisted(() => ({
  listProvidersFn: vi.fn(),
  listGlobalProvidersFn: vi.fn(),
}))

vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  listProviders: (...a: unknown[]) => listProvidersFn(...a),
  listGlobalProviders: (...a: unknown[]) => listGlobalProvidersFn(...a),
}))

import { usePaneProviders } from '@/features/agent/hooks/pane/use-pane-providers'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { ApiError } from '@/lib/errors/problem/api-error'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { reconnectStream } from '@/__tests__/__fixtures__/daemon/stream-daemon'

const claude: AgentProvider = {
  id: 'claude',
  displayName: 'Claude',
  icon: '',
  connected: true,
  enabled: true,
  mcpEnabled: true,
  modelSelect: true,
  effortSelect: false,
  compaction: false,
  hasTerminal: true,
  hotswap: false,
  terminalStartHere: false,
}

beforeEach(() => {
  listProvidersFn.mockReset()
  listGlobalProvidersFn.mockReset().mockResolvedValue([claude])
  useAgentProvidersStore.setState({ status: 'idle', providers: [], remote: {} })
})

afterEach(() => {
  useAgentProvidersStore.setState({ status: 'idle', providers: [], remote: {} })
  resetHostWorld()
})

describe('usePaneProviders', () => {
  it('loads the local list for a local pane before any workspace host resolves', async () => {
    pairRemoteHost()
    const { result } = renderHook(() => usePaneProviders(LOCAL_HOST.id))
    await waitFor(() => expect(result.current).toEqual([claude]))
  })

  it('reads the catalog again once the daemon it could not reach is back', async () => {
    listGlobalProvidersFn
      .mockReset()
      .mockRejectedValueOnce(
        new ApiError('the daemon is not running yet', 503, 'daemon_unavailable'),
      )
      .mockResolvedValue([claude])
    const { result } = renderHook(() => usePaneProviders(LOCAL_HOST.id))
    await waitFor(() => expect(useAgentProvidersStore.getState().status).toBe('failed'))
    expect(result.current).toEqual([])

    reconnectStream()

    await waitFor(() => expect(result.current).toEqual([claude]))
  })
})
