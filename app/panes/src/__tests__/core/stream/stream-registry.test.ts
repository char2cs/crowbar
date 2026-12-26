import { describe, expect, it } from 'vitest'
import {
  addScopeKind,
  dropStream,
  heldStream,
  streamOf,
  streamRegistry,
} from '@/core/stream/stream-registry'

const handler = () => ({ frame: () => undefined })

describe('stream registry', () => {
  it('keeps one stream per host until it is dropped', () => {
    const stream = streamOf('registry-host')
    expect(streamOf('registry-host')).toBe(stream)
    dropStream('registry-host')
    expect(heldStream('registry-host')).toBeUndefined()
  })

  it('lets only the handler still registered for a kind remove it', () => {
    const first = handler()
    const second = handler()
    const removeFirst = addScopeKind('registry-kind', first)
    const removeSecond = addScopeKind('registry-kind', second)
    removeFirst()
    expect(streamRegistry.getState().handlers['registry-kind']).toBe(second)
    removeSecond()
    expect(streamRegistry.getState().handlers['registry-kind']).toBeUndefined()
  })
})
