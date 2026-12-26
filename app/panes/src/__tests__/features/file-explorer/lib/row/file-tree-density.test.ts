import { describe, expect, it } from 'vitest'
import {
  FILE_TREE_DENSITY_CONFIG,
  normalizeFileTreeDensity,
} from '@/features/file-explorer/lib/row/file-tree-density'

describe('normalizeFileTreeDensity', () => {
  it.each([
    { value: 'compact', expected: 'compact' },
    { value: 'default', expected: 'default' },
    { value: 'comfortable', expected: 'comfortable' },
    { value: 'huge', expected: 'default' },
    { value: '', expected: 'default' },
  ])('maps $value to $expected', ({ value, expected }) => {
    expect(normalizeFileTreeDensity(value)).toBe(expected)
  })

  it('gives every density a row height, tightest first', () => {
    expect(FILE_TREE_DENSITY_CONFIG.compact.rowHeight).toBeLessThan(
      FILE_TREE_DENSITY_CONFIG.default.rowHeight,
    )
    expect(FILE_TREE_DENSITY_CONFIG.default.rowHeight).toBeLessThan(
      FILE_TREE_DENSITY_CONFIG.comfortable.rowHeight,
    )
  })
})
