import { render, screen } from '@testing-library/react'
import { DndContext } from '@dnd-kit/core'
import { describe, expect, it } from 'vitest'
import { DragContext, DraggableRow } from '@/features/window/row-drag/draggable-row'

type Props = Partial<Parameters<typeof DraggableRow>[0]>

const drawn = (mode: 'before' | 'into' | 'after' | null, props: Props = {}) =>
  render(
    <DndContext>
      <DragContext value={{ hit: mode && { id: 'r', mode }, claimed: false }}>
        <DraggableRow {...props} id="r">
          <span>Alpha</span>
        </DraggableRow>
      </DragContext>
    </DndContext>,
  ).container

describe('DraggableRow', () => {
  it.each(['before', 'into', 'after'] as const)('marks a drop %s the row', (mode) => {
    expect(drawn(mode).querySelector(`[data-drop-indicator="${mode}"]`)).not.toBeNull()
  })

  it('marks nothing while nothing is over it', () => {
    expect(drawn(null).querySelector('[data-drop-indicator]')).toBeNull()
    expect(screen.getByText('Alpha')).toBeInTheDocument()
  })

  it('tells a menu-only row apart, so nothing drops on it', () => {
    expect(drawn(null, { menuOnly: true }).querySelector('[data-menu-only]')).not.toBeNull()
  })
})
