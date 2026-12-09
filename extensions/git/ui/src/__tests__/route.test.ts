import { describe, expect, it } from 'vitest'
import { routeFromHash } from '@/route'

describe('routeFromHash', () => {
  it.each([
    ['#changes', 'changes'],
    ['#review', 'review'],
    ['#discard', 'discard'],
    ['#remove-repo', 'remove-repo'],
    ['', 'changes'],
    ['#unknown', 'changes'],
    ['#', 'changes'],
  ])('maps %j to %s', (hash, route) => {
    expect(routeFromHash(hash)).toBe(route)
  })
})
