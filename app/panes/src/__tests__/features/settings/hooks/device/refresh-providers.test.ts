import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  listGlobalProviders: vi.fn(),
}))
vi.mock('@/features/window/stores/notice/toast-store', () => ({ toast: { error: vi.fn() } }))

import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { listGlobalProviders } from '@/features/agent/api/provider/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { refreshProviders } from '@/features/settings/hooks/device/refresh-providers'
import {
  beginProviderWrite,
  providersOf,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'
import { toast } from '@/features/window/stores/notice/toast-store'

const listed = [{ id: 'mine' }] as AgentProvider[]
const known = (hostId: string) => providersOf(useAgentProvidersStore.getState(), hostId)

beforeEach(() => {
  resetHostWorld()
  pairRemoteHost('h1')
  vi.mocked(listGlobalProviders).mockReset().mockResolvedValue(listed)
  vi.mocked(toast.error).mockReset()
  useAgentProvidersStore.setState({ providers: [], remote: {}, status: 'idle' })
})

describe('refreshProviders', () => {
  it.each(['local', 'h1'])('publishes the list read from %s to that host', async (hostId) => {
    await refreshProviders(beginProviderWrite(), 'hint', hostId)

    expect(known(hostId)).toEqual(listed)
  })

  it('drops a list that a later write has superseded', async () => {
    const seq = beginProviderWrite()
    beginProviderWrite()

    await refreshProviders(seq, 'hint')

    expect(known('local')).toEqual([])
  })

  it.each([
    ['local', 'failed'],
    ['h1', 'idle'],
  ])('says so when %s cannot be read, leaving the status %s', async (hostId, status) => {
    vi.mocked(listGlobalProviders).mockRejectedValue(new Error('down'))

    await refreshProviders(beginProviderWrite(), 'hint', hostId)

    expect(toast.error).toHaveBeenCalledWith('Could not refresh agents', 'hint')
    expect(useAgentProvidersStore.getState().status).toBe(status)
  })
})
