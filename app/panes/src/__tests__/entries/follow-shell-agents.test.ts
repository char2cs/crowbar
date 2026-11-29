import { afterEach, describe, expect, it, vi } from 'vitest'
import { followShellAgents } from '@/entries/follow-shell-agents'
import * as api from '@/features/agent/api/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/agent-providers-api'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/remote-host'

const agents = (enabled: boolean) => [{ id: 'a1', enabled }] as AgentProvider[]

function shellThatChangesAgents() {
  let tell = () => {}
  followShellAgents({ onAgentsChanged: (listener) => ((tell = listener), () => {}) })
  return () => tell()
}

afterEach(() => {
  useAgentProvidersStore.setState({ status: 'idle', providers: [], remote: {} })
  resetHostWorld()
  vi.restoreAllMocks()
})

describe('followShellAgents', () => {
  it('reads again every list this page holds', async () => {
    pairRemoteHost('h1', 'homelab')
    useAgentProvidersStore.setState({
      status: 'ready',
      providers: agents(false),
      remote: { h1: agents(false) },
    })
    vi.spyOn(api, 'listGlobalProviders').mockResolvedValue(agents(true))
    const tell = shellThatChangesAgents()

    tell()

    await vi.waitFor(() => {
      expect(useAgentProvidersStore.getState().providers).toEqual(agents(true))
      expect(useAgentProvidersStore.getState().remote.h1).toEqual(agents(true))
    })
  })

  it('reads nothing for a page that never listed an agent', () => {
    const read = vi.spyOn(api, 'listGlobalProviders')
    const tell = shellThatChangesAgents()

    tell()

    expect(read).not.toHaveBeenCalled()
  })
})
