import { describe, expect, it } from 'vitest'
import { HostNotConfiguredError } from '@/lib/api/host-not-configured-error'

describe('HostNotConfiguredError', () => {
  it('names the host', () => {
    const error = new HostNotConfiguredError('h1')
    expect(error.hostId).toBe('h1')
    expect(error.name).toBe('HostNotConfiguredError')
    expect(error.message).toBe('unknown host "h1"')
  })
})
