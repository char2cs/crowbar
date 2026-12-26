import { describe, expect, it } from 'vitest'
import { payloadCache as cache } from '@/features/agent/transcript/lib/payload/payload-cache'

const SOURCE = 'source'
const THREE_MILLION = 3_000_000

describe('payloadCache', () => {
  it.each([
    ['a text it was given', 'text', 'text'],
    ['an unavailable payload as null', null, null],
  ])('returns %s', (_, held, expected) => {
    cache.hold(SOURCE, held)
    expect(cache.get(SOURCE)).toBe(expected)
  })

  it('knows nothing of a source it never held', () => {
    expect(cache.get('missing')).toBeUndefined()
  })

  it('replaces what it held for a source', () => {
    cache.hold(SOURCE, 'old')
    cache.hold(SOURCE, 'new')
    expect(cache.get(SOURCE)).toBe('new')
  })

  it('lets go of the oldest payloads once it holds too much', () => {
    cache.hold('oldest', 'x'.repeat(THREE_MILLION))
    cache.hold('newest', 'y'.repeat(THREE_MILLION))
    expect(cache.get('oldest')).toBeUndefined()
    expect(cache.get('newest')).toHaveLength(THREE_MILLION)
  })
})
