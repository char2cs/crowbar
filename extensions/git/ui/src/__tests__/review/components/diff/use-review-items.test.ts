import type { FileDiffMetadata } from '@pierre/diffs'
import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useReviewItems } from '@/review/components/diff/use-review-items'

function placeholder(unifiedLineCount: number): FileDiffMetadata {
  return { unifiedLineCount } as FileDiffMetadata
}

describe('useReviewItems', () => {
  it('turns the placeholders into diff items, collapsing the viewed ones', () => {
    const placeholders = new Map([
      ['a.ts', placeholder(10)],
      ['b.ts', placeholder(20)],
    ])

    const { result } = renderHook(() => useReviewItems(placeholders, new Map(), new Set(['b.ts'])))

    expect(result.current.items.map((item) => [item.id, item.type, item.collapsed])).toEqual([
      ['a.ts', 'diff', false],
      ['b.ts', 'diff', true],
    ])
    expect(result.current.paths).toEqual(['a.ts', 'b.ts'])
    expect(result.current.lineCounts).toEqual({ 'a.ts': 10, 'b.ts': 20 })
  })

  it('changes the signature only when the set of files changes', () => {
    const one = new Map([['a.ts', placeholder(1)]])
    const grown = new Map([...one, ['b.ts', placeholder(1)]])
    const { result, rerender } = renderHook(
      ({ placeholders }) => useReviewItems(placeholders, new Map(), new Set()),
      { initialProps: { placeholders: one } },
    )
    const before = result.current.signature

    rerender({ placeholders: new Map([['a.ts', placeholder(5)]]) })
    const resized = result.current.signature
    rerender({ placeholders: grown })

    expect(resized).toBe(before)
    expect(result.current.signature).not.toBe(before)
  })
})
