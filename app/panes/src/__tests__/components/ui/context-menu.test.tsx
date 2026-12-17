import { describe, it, expect, vi } from 'vitest'
import { render, fireEvent } from '@testing-library/react'
import { useState } from 'react'
import { ContextMenu } from '@/components/ui/context-menu'
import { type ContextMenuItem } from '@/components/ui/context-menu-item'

describe('ContextMenu keyboard dismiss', () => {
  it.each([
    ['Escape while open', true, 'Escape', 1],
    ['another key while open', true, 'Enter', 0],
    ['Escape while closed', false, 'Escape', 0],
  ])('closes %s: %i time(s)', (_name, isOpen, key, calls) => {
    const onClose = vi.fn()
    render(
      <ContextMenu
        isOpen={isOpen}
        position={{ x: 100, y: 100 }}
        items={[{ id: 'item-1', label: 'Item', onClick: vi.fn() }]}
        onClose={onClose}
      />,
    )

    fireEvent.keyDown(document, { key })

    expect(onClose).toHaveBeenCalledTimes(calls)
  })
})

function OwnedMenu({ items }: { items: ContextMenuItem[] }) {
  const [isOpen, setOpen] = useState(true)
  return (
    <ContextMenu
      isOpen={isOpen}
      position={{ x: 0, y: 0 }}
      items={items}
      onClose={() => setOpen(false)}
    />
  )
}

const turnIntoItem = (onNested: VoidFunction): ContextMenuItem => ({
  id: 'turn-into',
  label: 'Turn into',
  onClick: () => {},
  items: [{ id: 'h1', label: 'Heading 1', onClick: onNested }],
})

describe('ContextMenu submenus', () => {
  it('opens a submenu on hover and fires the nested item onClick', async () => {
    const onNested = vi.fn()
    const { findByText, getByRole } = render(<OwnedMenu items={[turnIntoItem(onNested)]} />)

    const menu = getByRole('menu')
    fireEvent.mouseMove(menu)
    const trigger = (await findByText('Turn into')).closest('[role="menuitem"]')!
    fireEvent.pointerEnter(trigger)
    fireEvent.mouseEnter(trigger)
    const nestedItem = await findByText('Heading 1')
    fireEvent.click(nestedItem)

    expect(onNested).toHaveBeenCalledOnce()
  })
})
