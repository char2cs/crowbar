import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { MenuItemsList } from '@/components/ui/context-menu/menu-items-list'
import type { MenuItem } from '@/components/ui/context-menu/menu-item'

function item(id: string, extra: Partial<MenuItem> = {}): MenuItem {
  return { id, label: id, onClick: vi.fn(), ...extra }
}

describe('MenuItemsList', () => {
  it('runs the item and tells the owner it was selected', () => {
    const first = item('Open')
    const onItemSelect = vi.fn()
    render(<MenuItemsList items={[first]} onItemSelect={onItemSelect} />)

    fireEvent.click(screen.getByRole('menuitem', { name: 'Open' }))

    expect(first.onClick).toHaveBeenCalledOnce()
    expect(onItemSelect).toHaveBeenCalledOnce()
  })

  it('ignores clicks on a disabled item', () => {
    const disabled = item('Locked', { disabled: true })
    render(<MenuItemsList items={[disabled]} />)

    fireEvent.click(screen.getByRole('menuitem', { name: 'Locked' }))

    expect(disabled.onClick).not.toHaveBeenCalled()
  })

  it.each([
    ['a separator', [item('a'), item('s', { separator: true }), item('b')], 2],
    ['plain items', [item('a'), item('b'), item('c')], 3],
  ])('renders %s as a list of menu items', (_name, items, count) => {
    render(<MenuItemsList items={items} />)

    expect(screen.getAllByRole('menuitem')).toHaveLength(count)
  })

  it('shows the keybinding next to the label', () => {
    render(<MenuItemsList items={[item('Save', { keybinding: '⌘S' })]} />)

    expect(screen.getByText('⌘S')).toBeInTheDocument()
  })
})
