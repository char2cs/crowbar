import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { phoneRows } from '@/changes/phone/list/phone-rows'

const CHANGED = [listed('a.ts'), listed('b.ts')]

describe('phoneRows', () => {
  it.each([
    ['nothing to pick', [], ['a.ts', 'b.ts']],
    ['a changed file not committed', [listed('b.ts')], ['a.ts', 'b.ts']],
    ['a file only the commit knows', [listed('b.ts'), listed('c.ts')], ['a.ts', 'b.ts', 'c.ts']],
  ])('with %s lists every file once', (_name, uncommitted, paths) => {
    expect(phoneRows(CHANGED, uncommitted).map((file) => file.path)).toEqual(paths)
  })
})
