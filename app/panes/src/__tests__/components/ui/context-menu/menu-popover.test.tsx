import { fireEvent, render, screen } from '@testing-library/react'
import { createRef } from 'react'
import { expect, it, vi } from 'vitest'
import { MenuPopover } from '@/components/ui/context-menu/menu-popover'

function renderPopover(props: Partial<React.ComponentProps<typeof MenuPopover>> = {}) {
  const menuRef = createRef<HTMLDivElement>()
  render(
    <MenuPopover isOpen menuRef={menuRef} animated={false} side="bottom" align="start" {...props}>
      <button type="button">Item</button>
    </MenuPopover>,
  )
  return menuRef
}

it.each([
  [true, true],
  [false, false],
])('with isOpen %s it shows its items: %s', (isOpen, shown) => {
  renderPopover({ isOpen })
  expect(screen.queryByRole('button', { name: 'Item' }) !== null).toBe(shown)
})

it('draws into the document body by default', () => {
  renderPopover()
  expect(screen.getByRole('button', { name: 'Item' }).parentElement?.parentElement).toBe(
    document.body,
  )
})

it('draws into the given portal container', () => {
  const container = document.createElement('div')
  document.body.appendChild(container)
  renderPopover({ portalContainer: container })
  expect(container).toContainElement(screen.getByRole('button', { name: 'Item' }))
})

it('hands its element to the menu ref', () => {
  const menuRef = renderPopover()
  expect(menuRef.current).toContainElement(screen.getByRole('button', { name: 'Item' }))
})

function reachesDocument(type: string, fire: () => void) {
  const seen = vi.fn()
  document.addEventListener(type, seen)
  fire()
  document.removeEventListener(type, seen)
  return seen.mock.calls.length > 0
}

it.each([
  ['mousedown', fireEvent.mouseDown],
  ['pointerdown', fireEvent.pointerDown],
])('keeps a %s inside the menu from reaching outside listeners', (type, fire) => {
  renderPopover()
  const item = screen.getByRole('button', { name: 'Item' })
  expect(reachesDocument(type, () => fire(item))).toBe(false)
})

it.each([
  [40, false],
  [0, true],
])('with wheel movement %i it keeps the wheel inside the menu: %s', (deltaY, reaches) => {
  renderPopover()
  const item = screen.getByRole('button', { name: 'Item' })
  expect(reachesDocument('wheel', () => fireEvent.wheel(item, { deltaY }))).toBe(reaches)
})
