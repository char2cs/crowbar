import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { TabDragPreview } from '@/features/tabs/components/item/tab-drag-preview'

vi.mock('@dnd-kit/core', () => ({
  DragOverlay: ({ children }: { children: React.ReactNode }) => (
    <div data-testid="overlay">{children}</div>
  ),
}))

const editor = (isDirty = false) =>
  ({ id: 'a', type: 'editor', name: 'a.ts', isDirty, isVirtual: false }) as PaneContent

describe('TabDragPreview', () => {
  it('shows nothing without a dragged buffer', () => {
    render(<TabDragPreview buffer={null} />)

    expect(screen.getByTestId('overlay').textContent).toBe('')
  })

  it.each([
    [false, 'a.ts'],
    [true, 'a.ts•'],
  ])('with dirty=%s the ghost reads "%s"', (dirty, text) => {
    render(<TabDragPreview buffer={editor(dirty)} />)

    expect(screen.getByTestId('overlay').textContent).toBe(text)
  })
})
