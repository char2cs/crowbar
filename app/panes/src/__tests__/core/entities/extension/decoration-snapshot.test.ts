import { describe, expect, it } from 'vitest'
import { decorationsByTarget } from '@/core/entities/extension/decoration-snapshot'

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

    const drawn = (kind: string) => ({ owner: 'git', surface: 'row.badges', kind, data: undefined })
    expect(byTarget).toEqual({
      file: { 'a.go': [drawn('badge')] },
      thread: { t1: [drawn('subtitle')] },
    })
  })

  it.each(['constructor', 'toString', '__proto__'])(
    'files a file called %s like any other',
    (id) => {
      const { file } = decorationsByTarget({
        revision: 1,
        entries: [entry('file', id, [{ kind: 'badge' }])],
      })

      expect(Object.keys(file ?? {})).toEqual([id])
      expect(file?.[id]).toHaveLength(1)
    },
  )
})
