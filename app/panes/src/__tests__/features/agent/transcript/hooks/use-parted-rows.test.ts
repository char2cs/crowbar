import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { ItemMap } from '@/features/agent/stores/item/item-map'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { usePartedRows } from '@/features/agent/transcript/hooks/use-parted-rows'

const LONG = 'A paragraph of some words.\n\n'.repeat(5000)

const ORDER = ['a', 'b', 'c']

const itemsOf = (texts: Record<string, string>) =>
  new Map(
    Object.entries(texts).map(([id, text]) => [
      id,
      { kind: 'text', id, text, settled: true } as TranscriptItem,
    ]),
  ) as unknown as ItemMap

describe('usePartedRows', () => {
  it.each([
    ['hands the order on while no message is long', 'two', 3],
    ['puts the parts of a long message in its place', LONG, 12],
  ])('%s', (_what, text, atLeast) => {
    const items = itemsOf({ a: 'one', b: text, c: 'three' })
    const { result } = renderHook(() => usePartedRows(ORDER, items))
    const { rows, parts } = result.current
    expect(rows.length).toBeGreaterThanOrEqual(atLeast)
    expect([rows[0], rows[1], rows.at(-1)]).toEqual(ORDER)
    const ofLong = rows.slice(1, -1)
    expect([...parts.keys()]).toEqual(text === LONG ? ofLong : [])
  })

  it('keeps rows and parts when only another message changed', () => {
    const order = ['a', 'b']
    const items = itemsOf({ a: 'one', b: LONG })
    const { result, rerender } = renderHook(({ held }) => usePartedRows(order, held), {
      initialProps: { held: items },
    })
    const before = result.current
    const changed = new Map(items as unknown as Map<string, TranscriptItem>)
    changed.set('a', { ...changed.get('a')!, at: 'later' } as TranscriptItem)
    rerender({ held: changed as unknown as ItemMap })
    expect(result.current.rows).toBe(before.rows)
    expect(result.current.parts.get('b')).toBe(before.parts.get('b'))
  })
})
