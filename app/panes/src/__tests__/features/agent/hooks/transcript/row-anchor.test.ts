import { afterEach, describe, expect, it, vi } from 'vitest'
import { readRowAnchor, rowDrift } from '@/features/agent/hooks/transcript/row-anchor'

function place(element: Element, top: () => number, height: number) {
  vi.spyOn(element, 'getBoundingClientRect').mockImplementation(
    () => ({ top: top(), bottom: top() + height }) as DOMRect,
  )
}

function transcript() {
  const scroller = document.body.appendChild(document.createElement('div'))
  const row = scroller.appendChild(document.createElement('div'))
  row.dataset.index = '0'
  const above = row.appendChild(document.createElement('p'))
  const atEdge = row.appendChild(document.createElement('p'))
  let shift = 0
  place(scroller, () => 100, 400)
  place(row, () => 40 + shift, 200)
  place(above, () => 40 + shift, 40)
  place(atEdge, () => 90 + shift, 150)
  return { scroller, atEdge, move: (by: number) => (shift = by) }
}

afterEach(() => document.body.replaceChildren())

describe('row anchor', () => {
  it('holds the deepest element crossing the top edge', () => {
    const { scroller, atEdge } = transcript()

    expect(readRowAnchor(scroller)).toEqual({ held: atEdge, offset: -10 })
  })

  it.each([0, 25, -5])('reports that the held element moved by %i', (moved) => {
    const { scroller, move } = transcript()
    const anchor = readRowAnchor(scroller)
    move(moved)

    expect(rowDrift(scroller, anchor)).toBe(moved)
  })

  it('has nothing to report once the held element is gone', () => {
    const { scroller, atEdge } = transcript()
    const anchor = readRowAnchor(scroller)
    atEdge.remove()

    expect(rowDrift(scroller, anchor)).toBeNull()
  })

  it('holds nothing in an empty transcript', () => {
    expect(readRowAnchor(document.body)).toBeNull()
  })
})
