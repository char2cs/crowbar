import { describe, expect, it } from 'vitest'
import { inOwnerOrder } from '@/core/entities/extension/space-decorations'

const badge = (owner: string, data: number) =>
  ({ owner, surface: 'row.badges', kind: 'badge', data }) as const

const HELD = [
  badge('yy', 1),
  badge('aa', 2),
  badge('git', 3),
  badge('bb', 4),
  badge('zz', 5),
  badge('git', 6),
]

describe('inOwnerOrder', () => {
  it('draws owners in the given order, never by id, with strangers last', () => {
    const { thread } = inOwnerOrder({ thread: { t1: HELD } }, ['git', 'zz', 'aa'])

    expect(thread?.t1?.map((d) => d.data)).toEqual([3, 6, 5, 2, 1, 4])
  })

  it('has nothing for a row it was told nothing about, whatever the row is called', () => {
    const { file } = inOwnerOrder({ file: { 'a.go': HELD } }, [])

    expect(file?.constructor).toBeUndefined()
  })
})
