import { describe, expect, it } from 'vitest'
import { hostPlace } from '@/features/hosts/lib/placement/host-place'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'

describe('hostPlace', () => {
  it.each([
    ['the local host', LOCAL_HOST.id, 'local'],
    ['a paired host', 'homelab-1', 'remote'],
  ])('puts %s as %s', (_name, hostId, expected) => {
    expect(hostPlace(hostId)).toBe(expected)
  })
})
