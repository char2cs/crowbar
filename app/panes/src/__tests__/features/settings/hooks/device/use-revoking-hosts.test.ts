import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/hosts/lib/pairing/host-revoke', () => ({ revokeHost: vi.fn() }))

import { revokeHost } from '@/features/hosts/lib/pairing/host-revoke'
import type { Host } from '@/features/hosts/types/host'
import { useRevokingHosts } from '@/features/settings/hooks/device/use-revoking-hosts'

const host = { id: 'h1', name: 'homelab' } as Host

beforeEach(() => {
  vi.mocked(revokeHost).mockReset()
})

describe('useRevokingHosts', () => {
  it.each([
    ['removed', true, 1],
    ['kept', false, 0],
  ])(
    'when the host is %s it notifies %s times and clears the pending state',
    async (_name, removed, notified) => {
      vi.mocked(revokeHost).mockResolvedValue(removed)
      const onRemoved = vi.fn()
      const { result } = renderHook(() => useRevokingHosts(onRemoved))

      act(() => result.current.revoke(host))

      await waitFor(() => expect(result.current.revoking.size).toBe(0))
      expect(onRemoved).toHaveBeenCalledTimes(notified)
    },
  )

  it('marks the host as revoking and ignores a second request meanwhile', () => {
    vi.mocked(revokeHost).mockReturnValue(new Promise(() => {}))
    const { result } = renderHook(() => useRevokingHosts(vi.fn()))

    act(() => result.current.revoke(host))
    act(() => result.current.revoke(host))

    expect(result.current.revoking.has('h1')).toBe(true)
    expect(revokeHost).toHaveBeenCalledTimes(1)
  })
})
