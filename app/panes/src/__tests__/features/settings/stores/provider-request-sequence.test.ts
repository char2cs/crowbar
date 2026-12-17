import { describe, expect, it } from 'vitest'
import { ProviderRequestSequence } from '@/features/settings/stores/provider-request-sequence'

describe('ProviderRequestSequence', () => {
  it.each([
    [
      'load',
      (s: ProviderRequestSequence) => s.beginLoad(),
      (s: ProviderRequestSequence, n: number) => s.isLatestLoad(n),
    ],
    [
      'write',
      (s: ProviderRequestSequence) => s.beginWrite(),
      (s: ProviderRequestSequence, n: number) => s.isLatestWrite(n),
    ],
  ])('only the latest %s is current', (_name, begin, isLatest) => {
    const sequence = new ProviderRequestSequence()
    const first = begin(sequence)
    const second = begin(sequence)

    expect(isLatest(sequence, first)).toBe(false)
    expect(isLatest(sequence, second)).toBe(true)
  })

  it('tracks loads and writes independently', () => {
    const sequence = new ProviderRequestSequence()
    sequence.beginLoad()

    expect(sequence.currentWrite()).toBe(0)
    expect(sequence.beginWrite()).toBe(1)
    expect(sequence.currentWrite()).toBe(1)
  })
})
