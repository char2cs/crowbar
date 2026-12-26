import { describe, expect, it } from 'vitest'
import { entityKey, hostScope, splitHostKey } from '@/core/stream/scope/host-scope'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'

describe('host scope', () => {
  it.each([
    [LOCAL_HOST.id, 'abc', 'abc'],
    ['remote', 'abc', 'remote~abc'],
  ])('entityKey(%s, %s)', (hostId, id, expected) => {
    expect(entityKey(hostId, id)).toBe(expected)
    expect(hostScope(hostId, id)).toBe(expected)
  })

  it.each([
    ['abc', LOCAL_HOST.id, 'abc'],
    ['remote~abc', 'remote', 'abc'],
    ['remote~a~b', 'remote', 'a~b'],
  ])('splitHostKey(%s)', (key, hostId, id) => {
    expect(splitHostKey(key)).toEqual({ hostId, id })
  })
})
