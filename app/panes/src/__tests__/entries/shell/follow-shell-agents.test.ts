import { afterEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/entries/shell/follow-shell-agents.test.ts
import { followShellAgents } from '@/entries/shell/follow-shell-agents'
import * as api from '@/features/agent/api/provider/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
=======
import { followShellAgents } from '@/entries/shell/follow-shell-agents'
import * as api from '@/features/agent/api/provider/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/entries/follow-shell-agents.test.ts
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/remote-host'

const DISABLED = [{ id: 'a1', enabled: false }] as AgentProvider[]
const ENABLED = [{ id: 'a1', enabled: true }] as AgentProvider[]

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
      providers: DISABLED,
      remote: { h1: DISABLED },
    })
    vi.spyOn(api, 'listGlobalProviders').mockResolvedValue(ENABLED)
    const tell = shellThatChangesAgents()

    tell()

    await vi.waitFor(() => {
      expect(useAgentProvidersStore.getState().providers).toEqual(ENABLED)
      expect(useAgentProvidersStore.getState().remote.h1).toEqual(ENABLED)
    })
  })

  it('reads nothing for a page that never listed an agent', () => {
    const read = vi.spyOn(api, 'listGlobalProviders')
    const tell = shellThatChangesAgents()

    tell()

    expect(read).not.toHaveBeenCalled()
  })
})
