import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/api/fetch', () => ({ apiFetch: vi.fn() }))
vi.mock('@/components/ui/primitive-dialog-service', () => ({ primitiveConfirm: vi.fn() }))
vi.mock('@/lib/remote-host-commands', () => ({
  forgetHostToken: vi.fn(),
  unregisterRemoteHost: vi.fn(),
}))

import { primitiveConfirm } from '@/components/ui/primitive-dialog-service'
import { revokeHost } from '@/features/hosts/lib/host-revoke'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import type { Host } from '@/features/hosts/types'
import { apiFetch } from '@/lib/api/fetch'
import { forgetHostToken, unregisterRemoteHost } from '@/lib/remote-host-commands'
import { ApiError } from '@/lib/errors/api-error'

const host: Host = {
  id: 'home-lab',
  name: 'Home lab',
  endpoint: 'https://lab:3737',
  pairedFingerprint: 'ab:cd',
  clientId: 'client-1',
}

const hostIds = () => useHostConfigStore.getState().hosts.map((h) => h.id)

beforeEach(() => {
  vi.mocked(apiFetch).mockReset().mockResolvedValue(undefined)
  vi.mocked(primitiveConfirm).mockReset().mockResolvedValue(true)
  vi.mocked(unregisterRemoteHost).mockReset().mockResolvedValue(undefined)
  vi.mocked(forgetHostToken).mockReset().mockResolvedValue(undefined)
  useHostConfigStore.setState({ hosts: [host] })
})

describe('revokeHost', () => {
  it('does nothing when the revoke is not confirmed', async () => {
    vi.mocked(primitiveConfirm).mockResolvedValueOnce(false)

    await expect(revokeHost(host)).resolves.toBe(false)

    expect(apiFetch).not.toHaveBeenCalled()
    expect(hostIds()).toEqual(['home-lab'])
  })

  it('revokes this client on the host, then forgets it locally', async () => {
    await expect(revokeHost(host)).resolves.toBe(true)

    expect(apiFetch).toHaveBeenCalledWith(
      '/v1/clients/client-1',
      { method: 'DELETE' },
      undefined,
      'home-lab',
    )
    expect(unregisterRemoteHost).toHaveBeenCalledWith('home-lab')
    expect(forgetHostToken).toHaveBeenCalledWith('home-lab')
    expect(hostIds()).toEqual([])
  })

  it('keeps the host when the revoke fails and removal is declined', async () => {
    vi.mocked(apiFetch).mockRejectedValueOnce(new Error('boom'))
    vi.mocked(primitiveConfirm).mockResolvedValueOnce(true).mockResolvedValueOnce(false)

    await expect(revokeHost(host)).resolves.toBe(false)

    expect(hostIds()).toEqual(['home-lab'])
  })

  it('removes the host anyway when the revoke fails and removal is accepted', async () => {
    vi.mocked(apiFetch).mockRejectedValueOnce(new Error('boom'))

    await expect(revokeHost(host)).resolves.toBe(true)

    expect(primitiveConfirm).toHaveBeenCalledTimes(2)
    expect(hostIds()).toEqual([])
  })

  it('removes the host without asking again when it already refuses this client', async () => {
    vi.mocked(apiFetch).mockRejectedValueOnce(new ApiError('unauthorized', 401, 'unauthorized'))

    await expect(revokeHost(host)).resolves.toBe(true)

    expect(primitiveConfirm).toHaveBeenCalledTimes(1)
    expect(hostIds()).toEqual([])
  })

  it('still removes the host when clearing local state fails', async () => {
    vi.mocked(forgetHostToken).mockRejectedValueOnce(new Error('keychain'))
    vi.spyOn(console, 'error').mockImplementation(() => undefined)

    await expect(revokeHost(host)).resolves.toBe(true)

    expect(hostIds()).toEqual([])
  })
})
