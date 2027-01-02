import { expect, it } from 'vitest'
import { levelsOf } from '@/features/window/space-rows/removal/levels'

const row = (id: string, parentId: string | null) => ({ id, parentId })

it.each([
  ['the top', null, ['a', 'c']],
  ['a row', 'a', ['b', 'd']],
  ['a row with nothing below', 'b', undefined],
])('gives the rows right below %s in their order', (_, parentId, below) => {
  const rows = [row('a', null), row('b', 'a'), row('c', null), row('d', 'a')]
  expect(
    levelsOf(rows)
      .get(parentId)
      ?.map((held) => held.id),
  ).toEqual(below)
})
