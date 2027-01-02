import { describe, expect, it, vi } from 'vitest'
import type { Range } from '@tanstack/react-virtual'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { reachRange, rowHeightsMemo } from '@/features/agent/transcript/lib/layout/row-reach'

const item = (fields: object) => fields as TranscriptItem

const estimateRowHeight = rowHeightsMemo()

describe('the height of a row before it was drawn', () => {
  it.each([
    ['a work group', 'g:1', undefined, undefined, 30],
    ['a tool row', 't:1', item({ kind: 'tool' }), undefined, 30],
    ['a row it knows nothing of', 'x', undefined, undefined, 96],
    ['a one-line reply', 'm:1', item({ kind: 'text', text: 'hi' }), undefined, 20 + 24],
    ['a one-line prompt', 'p:1', item({ kind: 'user', text: 'hi' }), undefined, 28 + 24],
    ['a blank line in a reply', 'm:2', item({ kind: 'text', text: '\n' }), undefined, 20 + 14 + 14],
    [
      'a fenced block in a reply',
      'm:3',
      item({ kind: 'text', text: '```\ncode\n```' }),
      undefined,
      20 + 12 + 19 + 12,
    ],
    [
      'a reply that wraps in a narrow box',
      'm:4',
      item({ kind: 'text', text: 'a'.repeat(100) }),
      200,
      20 + 24 * 5,
    ],
  ])('sizes %s', (_, id, row, box, height) => {
    expect(estimateRowHeight(id, row, box)).toBe(height)
  })
})

describe('rowHeightsMemo', () => {
  it('reads the text of a row once for each width', () => {
    const long = item({ kind: 'text', text: 'a'.repeat(100) })
    const text = vi.fn(() => 'a'.repeat(100))
    Object.defineProperty(long, 'text', { get: text })
    const heightOf = rowHeightsMemo()
    expect([heightOf('m:1', long, 200), heightOf('m:1', long, 200)]).toEqual([140, 140])
    const readsOnce = text.mock.calls.length
    heightOf('m:1', long, 200)
    expect(text).toHaveBeenCalledTimes(readsOnce)
    expect(heightOf('m:1', long)).toBe(68)
  })
})

describe('reachRange', () => {
  const range = (fields: Partial<Range>): Range => ({
    startIndex: 5,
    endIndex: 6,
    overscan: 0,
    count: 20,
    ...fields,
  })

  it.each([
    ['the overscan alone when rows are tall', 1000, 1, 4, 7],
    ['no more rows than are soon scrolled to when they are very tall', 3000, 4, 3, 8],
    ['the rows needed to reach past the viewport when rows are short', 100, 0, 0, 14],
  ])('draws %s', (_, size, overscan, first, last) => {
    const drawn = reachRange(() => size, overscan)(range({}))
    expect([drawn[0], drawn.at(-1)]).toEqual([first, last])
  })

  it('never reaches outside the rows it has', () => {
    const drawn = reachRange(() => 1, 100)(range({ startIndex: 0, endIndex: 19 }))
    expect([drawn[0], drawn.at(-1)]).toEqual([0, 19])
  })
})
