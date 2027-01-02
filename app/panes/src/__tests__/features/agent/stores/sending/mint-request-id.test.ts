import { afterEach, describe, expect, it, vi } from 'vitest'
import { mintRequestId } from '@/features/agent/stores/sending/mint-request-id'

const UUID_V4 = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/

describe('mintRequestId', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('uses the platform uuid when there is one', () => {
    vi.stubGlobal('crypto', { randomUUID: () => 'platform-id' })
    expect(mintRequestId()).toBe('platform-id')
  })

  it('builds a version 4 uuid from random bytes when the platform has none', () => {
    const fill = (bytes: Uint8Array) => bytes.fill(0xff)
    vi.stubGlobal('crypto', { getRandomValues: fill })
    const id = mintRequestId()
    expect(id).toMatch(UUID_V4)
    expect(id).toBe('ffffffff-ffff-4fff-bfff-ffffffffffff')
  })
})
