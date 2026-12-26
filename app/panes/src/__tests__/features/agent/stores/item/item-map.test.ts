import { describe, expect, it } from 'vitest'
import { ItemMap } from '@/features/agent/stores/item/item-map'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'

const item = (id: string) => ({ kind: 'marker', id, seq: 1, at: 'x' }) as unknown as TranscriptItem

describe('ItemMap', () => {
  it.each([
    ['a', true],
    ['b', true],
    ['c', false],
  ])('knows whether it holds %s', (id, held) => {
    expect(ItemMap.of([item('a'), item('b')]).has(id)).toBe(held)
  })

  it('reads back what it was built from', () => {
    const map = ItemMap.of([item('a'), item('b')])
    expect(map.get('a')?.id).toBe('a')
    expect(
      map
        .all()
        .map((entry) => entry.id)
        .sort(),
    ).toEqual(['a', 'b'])
  })

  it('leaves the map it edits untouched and hands back a new one', () => {
    const before = ItemMap.of([item('a')])
    const draft = before.edit()
    draft.set(item('b'))
    draft.delete('a')
    const after = draft.finish()
    expect(before.has('a')).toBe(true)
    expect(before.has('b')).toBe(false)
    expect(after.has('a')).toBe(false)
    expect(after.get('b')?.id).toBe('b')
  })

  it('hands back the same map when nothing changed', () => {
    const before = ItemMap.of([item('a')])
    const draft = before.edit()
    draft.delete('missing')
    expect(draft.finish()).toBe(before)
  })

  it('hands back one result however often a finished edit is finished again', () => {
    const draft = ItemMap.empty.edit()
    draft.set(item('a'))
    expect(draft.finish()).toBe(draft.finish())
  })
})
