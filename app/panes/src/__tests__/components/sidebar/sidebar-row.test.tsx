import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'

const baseRow: SidebarRowType = {
  id: 'row-1',
  kind: 'chat',
  parentId: null,
  order: 0,
  label: 'Fix the thing',
  ownsWorktree: false,
  workspaceId: null,
  working: false,
  hasView: false,
}

describe('SidebarRow', () => {
  it('renders the label as a tab', () => {
    render(<SidebarRow row={baseRow} onOpen={vi.fn()} tab="tab" />)
    expect(screen.getByRole('tab', { name: 'Fix the thing' })).toBeInTheDocument()
  })

  it.each([
    ['a row with a view', { hasView: true }, false],
    ['a row without a view', { hasView: false }, true],
  ])('marks %s selected only when it has no view', (_, over, selected) => {
    render(<SidebarRow row={{ ...baseRow, ...over }} onOpen={vi.fn()} tab="tab" />)
    expect(screen.getByRole('tab')).toHaveAttribute('aria-selected', String(selected))
  })

  it.each([
    ['click', (el: HTMLElement) => fireEvent.click(el)],
    ['Enter', (el: HTMLElement) => fireEvent.keyDown(el, { key: 'Enter' })],
    ['Space', (el: HTMLElement) => fireEvent.keyDown(el, { key: ' ' })],
  ])('opens the row on %s', (_, act) => {
    const onOpen = vi.fn()
    render(<SidebarRow row={baseRow} onOpen={onOpen} tab="tab" />)
    act(screen.getByRole('tab'))
    expect(onOpen).toHaveBeenCalledExactlyOnceWith('row-1')
  })

  it('draws a tab member without a glyph unless it is working', () => {
    const { container, rerender } = render(
      <SidebarRow row={baseRow} onOpen={vi.fn()} tab="tab-member" />,
    )
    expect(container.querySelector('svg')).toBeNull()
    rerender(<SidebarRow row={{ ...baseRow, working: true }} onOpen={vi.fn()} tab="tab-member" />)
    expect(container.querySelector('svg, [class*="spinner"]')).not.toBeNull()
  })

  it('forwards the drag pointer-down', () => {
    const onPointerDownDrag = vi.fn()
    render(
      <SidebarRow row={baseRow} onOpen={vi.fn()} tab="tab" onPointerDownDrag={onPointerDownDrag} />,
    )
    fireEvent.pointerDown(screen.getByRole('tab'))
    expect(onPointerDownDrag).toHaveBeenCalledOnce()
  })
})
