import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import SortableEditorTab from '@/features/tabs/components/item/sortable-editor-tab'

const sortable = vi.hoisted(() => ({ isDragging: false, setNodeRef: vi.fn() }))

vi.mock('@dnd-kit/sortable', () => ({
  useSortable: () => ({
    attributes: { 'data-sortable': 'yes' },
    listeners: {},
    transform: null,
    transition: undefined,
    ...sortable,
  }),
}))

describe('SortableEditorTab', () => {
  it('hands its element to both the sortable and the caller', () => {
    const tabRef = vi.fn()

    render(
      <SortableEditorTab id="a" tabRef={tabRef}>
        <span>tab</span>
      </SortableEditorTab>,
    )

    const element = screen.getByText('tab').parentElement
    expect(sortable.setNodeRef).toHaveBeenCalledWith(element)
    expect(tabRef).toHaveBeenCalledWith(element)
    expect(element?.getAttribute('data-sortable')).toBe('yes')
  })
})
