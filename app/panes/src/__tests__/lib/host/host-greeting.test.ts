import { afterEach, describe, expect, it } from 'vitest'
import { destroyHostRuntime, getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import type { HostStatus } from '@/features/hosts/types/runtime/host-status'
import { pendingGreeting, HOST_OUTDATED_MESSAGE, refuseOutdated } from '@/lib/host/host-greeting'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

const setStatus = (status: HostStatus) => getOrCreateHostRuntime('box').getState().setStatus(status)

afterEach(() => {
  destroyHostRuntime('box')
  resetHostWorld()
})

describe('pendingGreeting', () => {
  it.each(['up', 'down', 'needs-repair', 'update-required'] as const)(
    'does not hold a call to a host that answered %s',
    (status) => {
      pairRemoteHost('box')
      setStatus(status)
      expect(pendingGreeting('box')).toBeNull()
    },
  )

  it.each(['local', 'never-paired'])('does not hold a call to %s', (hostId) => {
    expect(pendingGreeting(hostId)).toBeNull()
  })

  it('holds a call until the greeting is answered', async () => {
    pairRemoteHost('box')
    let answered = false
    const greeting = pendingGreeting('box')
    expect(greeting).not.toBeNull()
    const held = Promise.resolve(greeting).then(() => (answered = true))
    setStatus('probing')
    expect(answered).toBe(false)
    setStatus('up')
    await expect(held).resolves.toBe(true)
  })

  it('lets go of a call whose host is removed while it waits', async () => {
    pairRemoteHost('box')
    const held = pendingGreeting('box')
    resetHostWorld()
    await expect(held).resolves.toBeUndefined()
  })

  it('gives up at once for a caller that cancelled before asking', async () => {
    pairRemoteHost('box')
    const gone = AbortSignal.abort(new Error('already cancelled'))
    await expect(pendingGreeting('box', gone)).rejects.toThrow('already cancelled')
  })

  it('gives up with the abort reason when the caller cancels', async () => {
    pairRemoteHost('box')
    const caller = new AbortController()
    const held = pendingGreeting('box', caller.signal)
    caller.abort(new Error('cancelled'))
    await expect(held).rejects.toThrow('cancelled')
  })
})

describe('refuseOutdated', () => {
  it('refuses only a host that needs an update', () => {
    pairRemoteHost('box')
    setStatus('up')
    expect(() => refuseOutdated('box')).not.toThrow()
    setStatus('update-required')
    expect(() => refuseOutdated('box')).toThrow(HOST_OUTDATED_MESSAGE)
  })
})
