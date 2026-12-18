import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/api/fetch', () => ({ apiFetch: vi.fn() }))
vi.mock('@/components/ui/primitive-dialog/primitive-dialog', () => ({ primitiveConfirm: vi.fn() }))
vi.mock('@/lib/host/remote/remote-host-commands', () => ({
  forgetHostToken: vi.fn(),
  unregisterRemoteHost: vi.fn(),
}))

import { primitiveConfirm } from '@/components/ui/primitive-dialog/primitive-dialog'
import { revokeHost } from '@/features/hosts/lib/pairing/host-revoke'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import type { Host } from '@/features/hosts/types/host'
import { apiFetch } from '@/lib/api/fetch'
import { forgetHostToken, unregisterRemoteHost } from '@/lib/host/remote/remote-host-commands'
import { ApiError } from '@/lib/errors/problem/api-error'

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

  it.each([
    ['revoke fails and removal is declined', new Error('boom'), false, 2, ['home-lab']],
    ['revoke fails and removal is accepted', new Error('boom'), true, 2, []],
    [
      'host already refuses this client',
      new ApiError('unauthorized', 401, 'unauthorized'),
      true,
      1,
      [],
    ],
  ])('when the %s', async (_name, failure, removalAccepted, confirmations, remaining) => {
    vi.mocked(apiFetch).mockRejectedValueOnce(failure)
    vi.mocked(primitiveConfirm).mockResolvedValueOnce(true).mockResolvedValueOnce(removalAccepted)

    await expect(revokeHost(host)).resolves.toBe(removalAccepted)

    expect(primitiveConfirm).toHaveBeenCalledTimes(confirmations)
    expect(hostIds()).toEqual(remaining)
  })

  it('still removes the host when clearing local state fails', async () => {
    vi.mocked(forgetHostToken).mockRejectedValueOnce(new Error('keychain'))
    vi.spyOn(console, 'error').mockImplementation(() => undefined)

    await expect(revokeHost(host)).resolves.toBe(true)

    expect(hostIds()).toEqual([])
  })
})
