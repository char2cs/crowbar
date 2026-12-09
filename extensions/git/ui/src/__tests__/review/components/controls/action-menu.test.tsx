import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ActionMenu } from '@/review/components/controls/action-menu'

function renderMenu() {
  const onEdit = vi.fn()
  const onDelete = vi.fn()
  render(
    <ActionMenu
      label="Comment actions"
      icon={<span>...</span>}
      items={[
        { label: 'Edit', icon: null, onSelect: onEdit },
        { label: 'Delete', icon: null, onSelect: onDelete, destructive: true, separated: true },
      ]}
    />,
  )
  return { onEdit, onDelete }
}

describe('ActionMenu', () => {
  it('lists its items only while open', () => {
    renderMenu()
    expect(screen.queryByRole('menu')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Comment actions' }))

    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual([
      'Edit',
      'Delete',
    ])
  })

  it('runs the selected item and closes', () => {
    const { onEdit, onDelete } = renderMenu()
    fireEvent.click(screen.getByRole('button', { name: 'Comment actions' }))

    fireEvent.click(screen.getByRole('menuitem', { name: 'Edit' }))

    expect(onEdit).toHaveBeenCalledTimes(1)
    expect(onDelete).not.toHaveBeenCalled()
    expect(screen.queryByRole('menu')).toBeNull()
  })

  it('closes on Escape without running anything', () => {
    const { onEdit, onDelete } = renderMenu()
    fireEvent.click(screen.getByRole('button', { name: 'Comment actions' }))

    fireEvent.keyDown(document, { key: 'Escape' })

    expect(screen.queryByRole('menu')).toBeNull()
    expect(onEdit).not.toHaveBeenCalled()
    expect(onDelete).not.toHaveBeenCalled()
  })
})
