import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/hosts/hooks/use-device-access', () => ({ useDeviceAccess: vi.fn() }))
vi.mock('@/components/ui/primitive-dialog/primitive-dialog', () => ({ primitiveConfirm: vi.fn() }))

import { primitiveConfirm } from '@/components/ui/primitive-dialog/primitive-dialog'
import { useDeviceAccess } from '@/features/hosts/hooks/use-device-access'
import { useDeviceConnections } from '@/features/settings/hooks/device/use-device-connections'

function viewWith(patch: Record<string, unknown> = {}) {
  const view = {
    load: { status: 'ready' },
    access: { enabled: false, address: 'lab:7777' },
    devices: [],
    setEnabled: vi.fn().mockResolvedValue(null),
    addDevice: vi.fn().mockResolvedValue({ code: '123' }),
    revoke: vi.fn().mockResolvedValue(null),
    refreshDevices: vi.fn().mockResolvedValue(null),
    retry: vi.fn(),
    ...patch,
  }
  vi.mocked(useDeviceAccess).mockReturnValue(view as never)
  return view
}

beforeEach(() => {
  vi.mocked(primitiveConfirm).mockReset().mockResolvedValue(true)
})

describe('useDeviceConnections', () => {
  it('switches access on with the trimmed address', async () => {
    const view = viewWith()
    const { result } = renderHook(() => useDeviceConnections('h1'))
    act(() => result.current.setDraft('  other:1  '))

    await act(() => result.current.switchAccess('on'))

    expect(view.setEnabled).toHaveBeenCalledWith(true, 'other:1')
    expect(result.current.busy).toBe(false)
    expect(result.current.address).toBe('lab:7777')
  })

  it('keeps the draft and exposes the failure when switching fails', async () => {
    viewWith({ setEnabled: vi.fn().mockResolvedValue('not the owner') })
    const { result } = renderHook(() => useDeviceConnections('h1'))
    act(() => result.current.setDraft('other:1'))

    await act(() => result.current.switchAccess('off'))

    expect(result.current.error).toBe('not the owner')
    expect(result.current.address).toBe('other:1')
  })

  it.each([
    ['confirmed', true, 1],
    ['declined', false, 0],
  ])('revokes a device only when %s', async (_name, confirmed, calls) => {
    vi.mocked(primitiveConfirm).mockResolvedValue(confirmed)
    const view = viewWith()
    const { result } = renderHook(() => useDeviceConnections('h1'))

    await act(() => result.current.revoke({ id: 'd1', name: 'Phone' } as never))

    expect(view.revoke).toHaveBeenCalledTimes(calls)
  })

  it('mints a code and clears it when closed', async () => {
    const view = viewWith()
    const { result } = renderHook(() => useDeviceConnections('h1'))

    act(() => result.current.newCode())
    expect(result.current.minted).toEqual({ state: 'minting' })
    await waitFor(() => expect(result.current.minted?.state).toBe('ready'))
    await act(() => result.current.closeOffer())

    expect(result.current.minted).toBeNull()
    expect(view.refreshDevices).toHaveBeenCalled()
  })

  it('marks the offer failed when minting fails', async () => {
    viewWith({ addDevice: vi.fn().mockRejectedValue(new Error('down')) })
    const { result } = renderHook(() => useDeviceConnections('h1'))

    act(() => result.current.newCode())

    await waitFor(() => expect(result.current.minted).toEqual({ state: 'failed' }))
  })
})
