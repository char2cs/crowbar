import { describe, expect, it } from 'vitest'
import { DIFF_VIEW, diffArgs } from '@/listing/diff-args'

describe('diffArgs', () => {
  it.each([
    { name: 'a branch', scope: { wsId: 'w' }, args: { workspace: 'w' } },
    {
      name: 'one commit',
      scope: { wsId: 'w', commit: 'c1' },
      args: { workspace: 'w', commit: 'c1' },
    },
    {
      name: 'uncommitted work',
      scope: { wsId: 'w', uncommitted: true },
      args: { workspace: 'w', uncommitted: true },
    },
  ])('names $name, the view and what else is asked', ({ scope, args }) => {
    expect(diffArgs(scope, DIFF_VIEW.file, { path: 'a' })).toEqual({
      ...args,
      view: 'file',
      path: 'a',
    })
  })
})
