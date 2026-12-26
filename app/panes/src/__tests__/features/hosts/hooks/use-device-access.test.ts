import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/hosts/lib/pairing/device-access', () => ({
  getDeviceAccess: vi.fn(),
  listPairedDevices: vi.fn(),
  mintPairingOffer: vi.fn(),
  revokeDevice: vi.fn(),
  setDeviceAccess: vi.fn(),
}))

import {
  getDeviceAccess,
  listPairedDevices,
  mintPairingOffer,
  revokeDevice,
  setDeviceAccess,
} from '@/features/hosts/lib/pairing/device-access'
import { useDeviceAccess } from '@/features/hosts/hooks/use-device-access'
import { ApiError } from '@/lib/errors/problem/api-error'

const ACCESS = { enabled: true, address: '0.0.0.0:3737', reachable: [], fingerprint: 'fp' }
const DEVICE = { id: 'd1', name: 'Phone', pairedAt: '2030-01-01', lastSeen: '2030-01-02' }

async function mountLoaded() {
  const hook = renderHook(() => useDeviceAccess('h1'))
  await waitFor(() => expect(hook.result.current.load.status).toBe('ready'))
  return hook
}

beforeEach(() => {
  vi.mocked(getDeviceAccess).mockReset().mockResolvedValue(ACCESS)
  vi.mocked(listPairedDevices).mockReset().mockResolvedValue([DEVICE])
  vi.mocked(mintPairingOffer).mockReset()
  vi.mocked(revokeDevice).mockReset().mockResolvedValue(undefined)
  vi.mocked(setDeviceAccess).mockReset()
})

describe('useDeviceAccess', () => {
  it('loads the access state and paired devices of the host', async () => {
    const { result } = await mountLoaded()
    expect(result.current.access).toEqual(ACCESS)
    expect(result.current.devices).toEqual([DEVICE])
  })

  it('starts loading and reports a failure, then retries', async () => {
    vi.mocked(getDeviceAccess).mockRejectedValueOnce(new Error('offline'))
    const { result } = renderHook(() => useDeviceAccess('h1'))
    expect(result.current.load.status).toBe('loading')
    await waitFor(() => expect(result.current.load.status).toBe('failed'))
    act(() => result.current.retry())
    await waitFor(() => expect(result.current.load.status).toBe('ready'))
  })

  it.each([
    ['turned on with an address', true, { enabled: true, address: 'a:1' }],
    ['turned off without one', false, { enabled: false }],
  ])('setEnabled %s sends %j', async (_name, enabled, expected) => {
    vi.mocked(setDeviceAccess).mockResolvedValue({ ...ACCESS, enabled })
    const { result } = await mountLoaded()
    let failure: string | null = 'unset'
    await act(async () => {
      failure = await result.current.setEnabled(enabled, 'a:1')
    })
    expect(failure).toBeNull()
    expect(setDeviceAccess).toHaveBeenCalledWith('h1', expected)
    expect(result.current.access?.enabled).toBe(enabled)
  })

  it.each([
    ['a forbidden change', new ApiError('no', 403), true],
    ['any other failure', new Error('boom'), false],
  ])('setEnabled explains %s', async (_name, error, isOwnerNotice) => {
    vi.mocked(setDeviceAccess).mockRejectedValue(error)
    const { result } = await mountLoaded()
    let failure: string | null = null
    await act(async () => {
      failure = await result.current.setEnabled(true, 'a:1')
    })
    expect(failure).toEqual(expect.any(String))
    expect(String(failure).startsWith('Device connections can only')).toBe(isOwnerNotice)
  })

  it('revoke removes the device on the host and reloads the list', async () => {
    const { result } = await mountLoaded()
    vi.mocked(listPairedDevices).mockResolvedValue([])
    await act(async () => {
      await result.current.revoke('d1')
    })
    expect(revokeDevice).toHaveBeenCalledWith('h1', 'd1')
    expect(result.current.devices).toEqual([])
  })

  it('addDevice mints an offer on the host', async () => {
    vi.mocked(mintPairingOffer).mockResolvedValue({
      code: '123456',
      serverFingerprint: 'fp',
      addresses: [],
      expiresAt: 'later',
    })
    const { result } = await mountLoaded()
    await expect(result.current.addDevice()).resolves.toMatchObject({ code: '123456' })
    expect(mintPairingOffer).toHaveBeenCalledWith('h1')
  })

  it('refreshDevices reports a failure as words', async () => {
    const { result } = await mountLoaded()
    vi.mocked(listPairedDevices).mockRejectedValue(new Error('gone'))
    let failure: string | null = null
    await act(async () => {
      failure = await result.current.refreshDevices()
    })
    expect(failure).toEqual(expect.any(String))
  })
})
