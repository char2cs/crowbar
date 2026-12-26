import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { DragGhostRows } from '@/components/layout/drag-ghost/drag-ghost-rows'
import type { GhostRows } from '@/components/layout/drag-ghost/ghost-rows'

function ghost(count: number, nodeCount: number): GhostRows {
  const nodes = Array.from({ length: nodeCount }, (_, i) => {
    const node = document.createElement('div')
    node.textContent = `row ${i}`
    return node
  })
  return { nodes, width: 100, height: 20, count }
}

describe('DragGhostRows', () => {
  it('mounts every cloned row node into the ghost', () => {
    const { container } = render(<DragGhostRows rows={ghost(2, 2)} />)

    expect(container.textContent).toContain('row 0')
    expect(container.textContent).toContain('row 1')
  })

  it.each([
    [1, false],
    [3, true],
  ])('with %i dragged rows, the count badge shown is %s', (count, badge) => {
    const { container } = render(<DragGhostRows rows={ghost(count, 1)} />)

    const root = container.firstElementChild
    expect(root).toHaveAttribute('data-drag-ghost-rows', String(count))
    expect(container.textContent?.includes(String(count))).toBe(badge)
  })

  it('stacks the ghost by a step for each extra cloned row', () => {
    const { container } = render(<DragGhostRows rows={ghost(3, 3)} />)

    expect(container.firstElementChild).toHaveStyle({ width: '108px', height: '28px' })
  })
})
