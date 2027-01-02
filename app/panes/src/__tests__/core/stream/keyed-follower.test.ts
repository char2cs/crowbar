import { describe, expect, it } from 'vitest'
import { KeyedFollower } from '@/core/stream/keyed-follower'

describe('KeyedFollower', () => {
  it('follows each key once and lets go of the ones no longer named', () => {
    const told: string[] = []
    const follower = new KeyedFollower(
      (key) => {
        told.push(`follow ${key}`)
        return () => told.push(`release ${key}`)
      },
      (key) => told.push(`forget ${key}`),
    )

    follower.set(['a', 'b'])
    follower.set(['b', 'c'])
    expect(told).toEqual(['follow a', 'follow b', 'release a', 'forget a', 'follow c'])

    follower.stop()
    expect(told.slice(-2)).toEqual(['release b', 'release c'])
  })
})
