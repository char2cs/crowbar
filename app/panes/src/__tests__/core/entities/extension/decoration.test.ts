import { describe, expect, it } from 'vitest'
import { decorationsByTarget, inOwnerOrder } from '@/core/entities/extension/decoration'

const entry = (targetKind: string, targetId: string, items: { kind: string }[] | null) => ({
  owner: 'git',
  targetKind,
  targetId,
  surface: 'row.badges',
  items,
})

describe('decorationsByTarget', () => {
  it('files each item under its target, file targets too, and skips what it cannot draw', () => {
    const byTarget = decorationsByTarget({
      revision: 3,
      entries: [
        entry('file', 'a.go', [{ kind: 'badge' }, { kind: 'sparkle' }]),
        entry('thread', 't1', [{ kind: 'subtitle' }]),
        entry('thread', 't2', [{ kind: 'sparkle' }]),
        entry('folder', 'f1', null),
      ],
    })

    expect(byTarget).toEqual({
      file: { 'a.go': [{ owner: 'git', surface: 'row.badges', kind: 'badge', data: undefined }] },
      thread: {
        t1: [{ owner: 'git', surface: 'row.badges', kind: 'subtitle', data: undefined }],
      },
    })
  })
})

describe('inOwnerOrder', () => {
  const badge = (owner: string, data: number) =>
    ({ owner, surface: 'row.badges', kind: 'badge', data }) as const

  it('draws owners in the given order, never by id, with strangers last', () => {
    const held = [
      badge('yy', 1),
      badge('aa', 2),
      badge('git', 3),
      badge('bb', 4),
      badge('zz', 5),
      badge('git', 6),
    ]

    const { thread } = inOwnerOrder({ thread: { t1: held } }, ['git', 'zz', 'aa'])

    expect(thread?.t1?.map((d) => d.data)).toEqual([3, 6, 5, 2, 1, 4])
  })
})
