import { describe, expect, it } from 'vitest'
import { confirmCopy, MERGE_STRATEGIES } from '@/changes/merge/strategy/merge-strategies'

describe('merge strategies', () => {
  it('offers the three strategies with develop copy', () => {
    expect(MERGE_STRATEGIES.map((copy) => [copy.value, copy.label, copy.confirm])).toEqual([
      ['merge', 'Create a merge commit', 'Create merge commit'],
      ['squash', 'Squash and merge', 'Squash & merge'],
      ['rebase', 'Rebase and merge', 'Rebase & merge'],
    ])
  })

  it.each([
    ['merge', 'Create merge commit'],
    ['squash', 'Squash & merge'],
    ['rebase', 'Rebase & merge'],
  ] as const)('%s confirms with %s', (strategy, label) => {
    expect(confirmCopy(strategy)).toBe(label)
  })
})
