import { describe, expect, it } from 'vitest'
import { VERB_ROTATION_MS, verbAt } from '@/features/agent/activity/lib/verbs'

describe('verbAt', () => {
  it.each([
    { tick: 0, same: 0 },
    { tick: 1.9, same: 1 },
    { tick: -3, same: 3 },
  ])('treats tick $tick as tick $same', ({ tick, same }) => {
    expect(verbAt(tick)).toBe(verbAt(same))
  })

  it('wraps around once every verb has been shown', () => {
    const verbs = new Set(Array.from({ length: 400 }, (_, tick) => verbAt(tick)))
    expect(verbs.size).toBeGreaterThan(100)
    expect(verbAt(0)).toBe('Accomplishing')
    const cycle = verbs.size
    expect(verbAt(cycle)).toBe(verbAt(0))
  })

  it('rotates on a steady beat', () => {
    expect(VERB_ROTATION_MS).toBeGreaterThan(0)
  })
})
