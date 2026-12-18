import { describe, expect, it } from 'vitest'
import { positioned } from '@/features/agent/composer/handle/positioned'

describe('positioned', () => {
  it('pairs each item with its place in the list', () => {
    expect(positioned(['a', 'b'])).toEqual([
      { position: 0, item: 'a' },
      { position: 1, item: 'b' },
    ])
  })

  it('is empty for an empty list', () => {
    expect(positioned([])).toEqual([])
  })
})
