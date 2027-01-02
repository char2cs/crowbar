import { afterEach, describe, expect, it, vi } from 'vitest'
import { HostNotResolvedError } from '@/lib/host/host-not-resolved-error'
import * as hosts from '@/lib/host/host-resolve'
import { reportChannelClosed, reportChannelOpened } from '@/lib/ws/connection/connection-store'
import { canLeave, hasNotLeft, onWayOut } from '@/features/agent/stores/sending/unanswered/leaving'

const STREAM = '/v1/stream'

afterEach(() => {
  reportChannelOpened(STREAM, 'local')
  vi.restoreAllMocks()
})

describe('leaving', () => {
  it('waits for a thread whose computer is not known, or whose link is down', () => {
    const host = vi.spyOn(hosts, 'chatHostOf').mockReturnValue(null)
    expect(canLeave('c1')).toBe(false)
    host.mockReturnValue('local')
    expect(canLeave('c1')).toBe(true)
    reportChannelClosed(STREAM, 'local')
    expect(canLeave('c1')).toBe(false)
  })

  it('tells when the link is back, until nobody listens', () => {
    reportChannelClosed(STREAM, 'local')
    const told = vi.fn()
    const stop = onWayOut(told)
    reportChannelOpened(STREAM, 'local')
    expect(told).toHaveBeenCalled()
    stop()
    told.mockClear()
    reportChannelClosed(STREAM, 'local')
    expect(told).not.toHaveBeenCalled()
  })

  it.each([
    {
      name: 'no computer was known',
      error: new HostNotResolvedError('chat', 'c1', 'not listed'),
      stayed: true,
    },
    { name: 'the link broke', error: new TypeError('Failed to fetch'), stayed: false },
  ])('knows if anything was sent: $name', ({ error, stayed }) => {
    expect(hasNotLeft(error)).toBe(stayed)
  })
})
