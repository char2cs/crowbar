import { StrictMode, useState } from 'react'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, waitFor } from '@testing-library/react'
import { ContextMenu } from '@/components/ui/context-menu/context-menu'
import { type ContextMenuItem } from '@/lib/interaction/context-menu-item'

afterEach(() => {
  cleanup()
  leaveShell()
  vi.restoreAllMocks()
})

const SHELL_MENU_URL = 'crowbar://local/__crowbar/menu'

const shellMenuItems = (center: VoidFunction): ContextMenuItem[] => [
  { id: 'delete', label: 'Delete', onClick: vi.fn() },
  { id: 'sep', label: '', separator: true, onClick: vi.fn() },
  {
    id: 'align',
    label: 'Align',
    onClick: vi.fn(),
    items: [
      { id: 'left', label: 'Left', onClick: vi.fn(), disabled: true },
      { id: 'center', label: 'Center', onClick: center },
    ],
  },
]

const SHELL_MENU_BODY = {
  x: 12,
  y: 34,
  entries: [
    { kind: 'item', label: 'Delete', enabled: true },
    { kind: 'separator' },
    {
      kind: 'submenu',
      label: 'Align',
      enabled: true,
      entries: [
        { kind: 'item', label: 'Left', enabled: false },
        { kind: 'item', label: 'Center', enabled: true },
      ],
    },
  ],
}

const singleItem = (onClick: VoidFunction = vi.fn()): ContextMenuItem[] => [
  { id: 'a', label: 'A', onClick },
]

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

describe('ContextMenu — in a page the shell hosts', () => {
  beforeEach(() => {
    enterShell()
  })

  it('asks the shell for its native menu and runs the entry it answers', async () => {
    const fetchMock = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValue(new Response(JSON.stringify({ path: [2, 1] })))
    const onClose = vi.fn()
    const center = vi.fn()
    const { container } = render(
      <StrictMode>
        <ContextMenu
          isOpen
          position={{ x: 12, y: 34 }}
          items={shellMenuItems(center)}
          onClose={onClose}
        />
      </StrictMode>,
    )

    expect(container).toBeEmptyDOMElement()
    await waitFor(() => expect(onClose).toHaveBeenCalledOnce())
    expect(center).toHaveBeenCalledOnce()
    expect(fetchMock).toHaveBeenCalledOnce()
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe(SHELL_MENU_URL)
    expect(JSON.parse(init.body as string)).toEqual(SHELL_MENU_BODY)
  })

  it('runs nothing when the menu is dismissed', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(JSON.stringify({ path: null })))
    const onClose = vi.fn()
    const onClick = vi.fn()
    render(
      <ContextMenu
        isOpen
        position={{ x: 1, y: 2 }}
        items={singleItem(onClick)}
        onClose={onClose}
      />,
    )
    await waitFor(() => expect(onClose).toHaveBeenCalledOnce())
    expect(onClick).not.toHaveBeenCalled()
  })

  it('draws its own menu when the shell can not show one', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(null, { status: 500 }))
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const onClose = vi.fn()
    const { findByText } = render(
      <ContextMenu isOpen position={{ x: 0, y: 0 }} items={singleItem()} onClose={onClose} />,
    )

    expect(await findByText('A')).toBeInTheDocument()
    expect(onClose).not.toHaveBeenCalled()

    fireEvent.keyDown(document, { key: 'Escape' })
    expect(onClose).toHaveBeenCalledOnce()
  })
})
