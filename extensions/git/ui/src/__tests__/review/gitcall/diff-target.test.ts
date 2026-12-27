import { describe, expect, it } from 'vitest'
import { nameArgs } from '@/review/gitcall/diff-target'

describe('nameArgs', () => {
  it.each([
    { name: 'a file', target: { path: 'a' }, args: { path: 'a' } },
    {
      name: 'a renamed file',
      target: { path: 'a', oldPath: 'b' },
      args: { path: 'a', oldPath: 'b' },
    },
    { name: 'a file that kept its name', target: { path: 'a', oldPath: 'a' }, args: { path: 'a' } },
  ])('names $name', ({ target, args }) => {
    expect(nameArgs(target)).toEqual(args)
  })
})
