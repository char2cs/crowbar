import { describe, it, expect } from 'vitest'
import { createSplit } from '@/__tests__/__fixtures__/panes/pane-layout'
import {
  createLeaf,
  splitLayout,
  closeLayout,
  distributeSplit,
  findLeaf,
  findSplit,
  getAllLeafIds,
  normalizeLayout,
  updateSplitSizes,
  getAdjacentLeafId,
} from '@/features/panes/lib/layout/pane-layout'
import type { LayoutNode } from '@/features/panes/types/layout/layout-node'
import type { LayoutSplit } from '@/features/panes/types/layout/layout-split'

const closeTo = (n: number) => expect.closeTo(n)
const leaf = createLeaf
const horizontal = (first: LayoutNode, second: LayoutNode, sizes?: [number, number]) =>
  createSplit('horizontal', first, second, sizes)

function splitAsserted(
  root: LayoutNode,
  paneId: string,
  request: Parameters<typeof splitLayout>[2],
) {
  const result = splitLayout(root, paneId, request)
  if (!result) throw new Error('split failed')
  return { ...result, split: result.layout as LayoutSplit }
}

describe('createLeaf', () => {
  it('creates a leaf with given id', () => {
    expect(createLeaf('abc')).toEqual({ type: 'pane', id: 'abc' })
  })
})

describe('splitLayout', () => {
  it.each([
    ['after by default', { direction: 'horizontal' as const }, false],
    ['after when asked', { direction: 'horizontal' as const, placement: 'after' as const }, false],
    ['before when asked', { direction: 'horizontal' as const, placement: 'before' as const }, true],
  ])('places the new pane %s', (_, request, newFirst) => {
    const { split, newPaneId } = splitAsserted(leaf('root'), 'root', request)
    expect(getAllLeafIds(split)).toEqual(newFirst ? [newPaneId, 'root'] : ['root', newPaneId])
    expect(split.sizes).toEqual([50, 50])
  })

  it('uses the requested leaf id for the new pane', () => {
    const { newPaneId } = splitAsserted(leaf('root'), 'root', {
      direction: 'vertical',
      leafId: 'x',
    })
    expect(newPaneId).toBe('x')
  })

  it('returns null for unknown id', () => {
    expect(splitLayout(leaf('a'), 'z', { direction: 'horizontal' })).toBeNull()
  })
})

describe('findLeaf', () => {
  it.each([
    ['at root', leaf('a'), 'a', 'a'],
    ['nested', horizontal(leaf('a'), leaf('b')), 'b', 'b'],
    ['unknown id', leaf('a'), 'z', null],
  ])('finds leaf %s', (_, tree, id, expected) => {
    expect(findLeaf(tree, id)?.id ?? null).toBe(expected)
  })
})

describe('getAllLeafIds', () => {
  it('returns all leaf ids in order', () => {
    const tree = horizontal(leaf('a'), horizontal(leaf('b'), leaf('c')))
    expect(getAllLeafIds(tree)).toEqual(['a', 'b', 'c'])
  })
})

describe('closeLayout', () => {
  it.each([
    ['only leaf', () => leaf('a'), 'a', []],
    ['one side', () => horizontal(leaf('a'), leaf('b')), 'a', ['b']],
    [
      'nested split',
      () => horizontal(leaf('a'), horizontal(leaf('b'), leaf('c'))),
      'b',
      ['a', 'c'],
    ],
  ])('closing %s leaves the rest', (_, build, closed, remaining) => {
    const result = closeLayout(build(), closed)
    expect(result ? getAllLeafIds(result) : []).toEqual(remaining)
  })
})

describe('split sizes', () => {
  it('clamps sizes below MIN_PANE_SIZE', () => {
    const s = horizontal(leaf('a'), leaf('b'))
    const resized = updateSplitSizes(s, s.id, [2, 98]) as LayoutSplit
    expect(resized.sizes[0]).toBeGreaterThanOrEqual(10)
  })

  it('normalizeLayout repairs unsafe split sizes', () => {
    const normalized = normalizeLayout(
      horizontal(leaf('left'), leaf('right'), [0, 0]),
    ) as LayoutSplit
    expect(normalized.sizes[0] + normalized.sizes[1]).toBe(100)
  })

  it('distributeSplit resets the split to even sizes', () => {
    const nested = horizontal(leaf('middle'), leaf('right'), [75, 25])
    const row = horizontal(leaf('left'), nested, [80, 20])
    expect((distributeSplit(row, row.id) as LayoutSplit).sizes).toEqual([50, 50])
  })

  it.each([
    ['outer', [55, 45], [40, 60]],
    ['inner', [70, 30], [20, 80]],
  ] as const)(
    'resizing only the %s split of a 3-leaf chain leaves the other untouched',
    (which, outerSizes, innerSizes) => {
      const inner = horizontal(leaf('a'), leaf('b'), [40, 60])
      const outer = horizontal(inner, leaf('c'), [70, 30])
      const target = which === 'outer' ? outer : inner

      const result = updateSplitSizes(outer, target.id, which === 'outer' ? [55, 45] : [20, 80])

      expect(findSplit(result, outer.id)?.sizes).toEqual(outerSizes.map(closeTo))
      expect(findSplit(result, inner.id)?.sizes).toEqual(innerSizes.map(closeTo))
    },
  )
})

describe('getAdjacentLeafId', () => {
  const rightColumn = createSplit('vertical', leaf('top-right'), leaf('bottom-right'))
  const grid = horizontal(leaf('left'), rightColumn)
  const pair = horizontal(leaf('a'), leaf('b'))

  it.each([
    ['right sibling', pair, 'a', 'right', 'b'],
    ['left sibling', pair, 'b', 'left', 'a'],
    ['null at boundary', pair, 'a', 'left', null],
    ['left from the top-right pane', grid, 'top-right', 'left', 'left'],
    ['left from the bottom-right pane', grid, 'bottom-right', 'left', 'left'],
    ['right from the left pane', grid, 'left', 'right', 'top-right'],
    ['down from the top-right pane', grid, 'top-right', 'down', 'bottom-right'],
    ['up from the bottom-right pane', grid, 'bottom-right', 'up', 'top-right'],
  ] as const)('%s', (_, tree, from, direction, expected) => {
    expect(getAdjacentLeafId(tree, from, direction)).toBe(expected)
  })
})
