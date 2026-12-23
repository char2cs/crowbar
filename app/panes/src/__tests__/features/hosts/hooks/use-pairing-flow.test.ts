import { act, renderHook, waitFor } from '@testing-library/react'
import { useState } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/host/remote/remote-host-commands', () => ({
  probeRemoteFingerprint: vi.fn(),
  pairRemoteHost: vi.fn(),
  greetRemoteHost: vi.fn(),
}))
vi.mock('@/features/hosts/lib/pairing/device-access', () => ({
  localDaemonFingerprint: vi.fn(),
}))

import {
  greetRemoteHost,
  pairRemoteHost,
  probeRemoteFingerprint,
} from '@/lib/host/remote/remote-host-commands'
import { localDaemonFingerprint } from '@/features/hosts/lib/pairing/device-access'
import { CODE_SHAPE_NOTICE, usePairingFlow } from '@/features/hosts/hooks/use-pairing-flow'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import type { PairingPending } from '@/features/hosts/types/pairing/pairing-pending'
import {
  pairRemoteHost as seedPairedHost,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

const ADDRESS_STEP = { name: 'Homelab', address: 'homelab.lan' }

function mount() {
  const onPaired = vi.fn()
  const hook = renderHook(() => {
    const [pending, setPending] = useState<PairingPending>(null)
    return usePairingFlow({ onPaired, pending, onPendingChange: setPending })
  })
  return { ...hook, onPaired }
}

async function reachCodeStage(hook: ReturnType<typeof mount>) {
  await act(async () => {
    await hook.result.current.submitAddress(ADDRESS_STEP)
  })
  act(() => hook.result.current.confirmFingerprint())
}

beforeEach(() => {
  resetHostWorld()
  vi.mocked(probeRemoteFingerprint).mockReset().mockResolvedValue('SHA256:remote')
  vi.mocked(pairRemoteHost).mockReset().mockResolvedValue('client-1')
  vi.mocked(greetRemoteHost).mockReset().mockResolvedValue(undefined)
  vi.mocked(localDaemonFingerprint).mockReset().mockResolvedValue('SHA256:local')
})

describe('usePairingFlow', () => {
  it('starts on the address step with nothing entered', () => {
    const { result } = mount()
    expect(result.current).toMatchObject({ stage: 'address', name: '', address: '', error: null })
  })

  it('dials the typed address and moves on to confirming its fingerprint', async () => {
    const hook = mount()
    await act(async () => {
      await hook.result.current.submitAddress(ADDRESS_STEP)
    })
    expect(probeRemoteFingerprint).toHaveBeenCalledWith('homelab.lan:3737')
    expect(hook.result.current).toMatchObject({
      stage: 'fingerprint',
      fingerprint: 'SHA256:remote',
    })
  })

  it.each([
    ['a missing name', { name: ' ', address: 'homelab.lan' }],
    ['a missing address', { name: 'Homelab', address: ' ' }],
  ])('does not dial with %s', async (_name, fields) => {
    const hook = mount()
    await act(async () => {
      await hook.result.current.submitAddress(fields)
    })
    expect(probeRemoteFingerprint).not.toHaveBeenCalled()
    expect(hook.result.current.stage).toBe('address')
  })

  it('explains an address that cannot be dialled', async () => {
    const hook = mount()
    await act(async () => {
      await hook.result.current.submitAddress({ name: 'Homelab', address: 'bad address' })
    })
    expect(probeRemoteFingerprint).not.toHaveBeenCalled()
    expect(hook.result.current.error).toContain('Enter a host name')
  })

  it('asks a confirmed host for its hello and says it needs an update before a code is typed', async () => {
    vi.mocked(greetRemoteHost).mockRejectedValue(new Error('Update Crowbar on this host'))
    const hook = mount()
    await reachCodeStage(hook)
    expect(greetRemoteHost).toHaveBeenCalledWith('homelab.lan:3737', 'SHA256:remote')
    await waitFor(() => expect(hook.result.current.error).toBe('Update Crowbar on this host'))
    expect(hook.result.current.stage).toBe('code')
    expect(pairRemoteHost).not.toHaveBeenCalled()
  })

  it('drops a hello that fails after the person went back to the address', async () => {
    let refuse: (why: Error) => void = () => {}
    vi.mocked(greetRemoteHost).mockReturnValue(
      new Promise((_, reject) => {
        refuse = reject
      }),
    )
    const hook = mount()
    await reachCodeStage(hook)
    act(() => hook.result.current.back())
    act(() => hook.result.current.back())
    await act(async () => refuse(new Error('Update Crowbar on this host')))
    expect(hook.result.current).toMatchObject({ stage: 'address', error: null })
  })

  it('keeps what the code was answered when the hello fails after it', async () => {
    let refuse: (why: Error) => void = () => {}
    vi.mocked(greetRemoteHost).mockReturnValue(
      new Promise((_, reject) => {
        refuse = reject
      }),
    )
    vi.mocked(pairRemoteHost).mockRejectedValue(
      new Error('the host refused pairing (401 Unauthorized): no'),
    )
    const hook = mount()
    await reachCodeStage(hook)
    await act(async () => {
      await hook.result.current.submitCode('123456')
    })
    await act(async () => refuse(new Error('cannot reach homelab.lan:3737')))
    expect(hook.result.current.error).toContain('That code didn’t work')
  })

  it('explains a failed probe and stays on the address step', async () => {
    vi.mocked(probeRemoteFingerprint).mockRejectedValue(new Error('cannot reach homelab.lan'))
    const hook = mount()
    await act(async () => {
      await hook.result.current.submitAddress(ADDRESS_STEP)
    })
    expect(hook.result.current.stage).toBe('address')
    expect(hook.result.current.error).toContain('Can’t reach')
    expect(hook.result.current.pending).toBeNull()
  })

  it('refuses a host that is already paired', async () => {
    seedPairedHost('h1', 'Existing')
    const hook = mount()
    await act(async () => {
      await hook.result.current.submitAddress({ name: 'Again', address: 'h1.example:3737' })
    })
    expect(hook.result.current.stage).toBe('address')
    expect(hook.result.current.error).toContain('already paired as Existing')
  })

  it.each([
    [1, 'fingerprint'],
    [2, 'address'],
  ])('going back %s time(s) from the code step reaches the %s step', async (backs, expected) => {
    const hook = mount()
    await reachCodeStage(hook)
    for (let press = 0; press < backs; press += 1) act(() => hook.result.current.back())
    expect(hook.result.current.stage).toBe(expected)
  })

  it.each([
    ['a six digit code', '123456', 'paired'],
    ['a short code', '123', 'invalid'],
  ])('submitting %s is %s', async (_name, code, expected) => {
    const hook = mount()
    await reachCodeStage(hook)
    let outcome = ''
    await act(async () => {
      outcome = await hook.result.current.submitCode(code)
    })
    expect(outcome).toBe(expected)
    expect(hook.onPaired).toHaveBeenCalledTimes(expected === 'paired' ? 1 : 0)
  })

  it('saves the host it paired with', async () => {
    const hook = mount()
    await reachCodeStage(hook)
    await act(async () => {
      await hook.result.current.submitCode('123456')
    })
    expect(useHostConfigStore.getState().hosts).toEqual([
      expect.objectContaining({
        name: 'Homelab',
        endpoint: 'homelab.lan:3737',
        pairedFingerprint: 'SHA256:remote',
        clientId: 'client-1',
      }),
    ])
  })

  it('reports a failed pairing and keeps the code step', async () => {
    vi.mocked(pairRemoteHost).mockRejectedValue(new Error('the host refused pairing (401): no'))
    const hook = mount()
    await reachCodeStage(hook)
    let outcome = ''
    await act(async () => {
      outcome = await hook.result.current.submitCode('123456')
    })
    expect(outcome).toBe('failed')
    expect(hook.result.current).toMatchObject({
      stage: 'code',
      error: expect.stringContaining('code'),
    })
  })

  it('refuses a code from the wrong step', async () => {
    const hook = mount()
    let outcome = ''
    await act(async () => {
      outcome = await hook.result.current.submitCode('123456')
    })
    expect(outcome).toBe('invalid')
  })

  it('turns an overlong code away with the notice, and typing clears it', () => {
    const { result } = mount()
    act(() => result.current.refuseCode('1234567'))
    expect(result.current).toMatchObject({ code: '1234567', turnedAway: true })
    act(() => result.current.setCode('12'))
    expect(result.current).toMatchObject({ code: '12', turnedAway: false })
    expect(CODE_SHAPE_NOTICE).toContain('6 digits')
  })
})
