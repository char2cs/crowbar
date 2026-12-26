import { StrictMode, useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, cleanup, fireEvent, render, waitFor } from '@testing-library/react'
import { ContextMenu } from '@/components/ui/context-menu/context-menu'
import { type ContextMenuItem } from '@/lib/interaction/context-menu-item'

const MENU_RID = 7

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

const closeMock = vi.fn().mockResolvedValue(undefined)
const menuNewMock = vi.fn()

vi.mock('@tauri-apps/api/menu', () => ({
  Menu: { new: (...args: unknown[]) => menuNewMock(...args) },
  MenuItem: {
    new: async (options: Record<string, unknown>) => ({ options, close: closeMock }),
  },
  Submenu: { new: async () => ({ close: closeMock }) },
  PredefinedMenuItem: { new: async () => ({ close: closeMock }) },
}))

const invokeMock = vi.fn().mockResolvedValue(undefined)

type TauriWindow = Window & { __TAURI_INTERNALS__?: { invoke: typeof invokeMock } }

beforeEach(() => {
  closeMock.mockClear()
  menuNewMock.mockClear()
  invokeMock.mockClear()
})

afterEach(() => {
  platform.mobile = false
  cleanup()
  delete (window as TauriWindow).__TAURI_INTERNALS__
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

describe('ContextMenu — native path (isTauri() true)', () => {
  beforeEach(() => {
    closeMock.mockClear()
    menuNewMock.mockReset()
    menuNewMock.mockResolvedValue({ rid: MENU_RID, close: closeMock })
    invokeMock.mockClear()
    invokeMock.mockResolvedValue(undefined)
    ;(window as TauriWindow).__TAURI_INTERNALS__ = { invoke: invokeMock }
  })

  it('renders nothing and pops the native menu via popup_native_context_menu', async () => {
    const onClose = vi.fn()
    const onClick = vi.fn()
    const { container } = render(
      <ContextMenu
        isOpen
        position={{ x: 42, y: 7 }}
        items={singleItem(onClick)}
        onClose={onClose}
      />,
    )

    expect(container).toBeEmptyDOMElement()

    await waitFor(() => expect(menuNewMock).toHaveBeenCalledOnce())
    const [{ items: nativeItems }] = menuNewMock.mock.calls[0] as [
      { items: Array<{ options: { action: () => void } }> },
    ]
    nativeItems[0].options.action()
    expect(onClick).toHaveBeenCalledOnce()

    await waitFor(() =>
      expect(invokeMock).toHaveBeenCalledExactlyOnceWith('popup_native_context_menu', {
        rid: MENU_RID,
        x: 42,
        y: 7,
      }),
    )
    await waitFor(() => expect(closeMock).toHaveBeenCalledTimes(2))
    await waitFor(() => expect(onClose).toHaveBeenCalledOnce())
  })

  it('does nothing when isOpen is false', async () => {
    const onClose = vi.fn()
    render(
      <ContextMenu
        isOpen={false}
        position={{ x: 0, y: 0 }}
        items={singleItem()}
        onClose={onClose}
      />,
    )

    await act(async () => {})
    expect(menuNewMock).not.toHaveBeenCalled()
    expect(invokeMock).not.toHaveBeenCalled()
    expect(onClose).not.toHaveBeenCalled()
  })

  it('logs and falls back to the rendered, dismissible popup when popup_native_context_menu rejects', async () => {
    invokeMock.mockRejectedValueOnce(new Error('popup failed'))
    const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    const onClose = vi.fn()

    const { getByText } = render(
      <ContextMenu isOpen position={{ x: 0, y: 0 }} items={singleItem()} onClose={onClose} />,
    )

    await waitFor(() => expect(closeMock).toHaveBeenCalledTimes(2))
    expect(consoleErrorSpy).toHaveBeenCalledWith(
      'Failed to show native context menu:',
      expect.any(Error),
    )

    await waitFor(() => expect(getByText('A')).toBeInTheDocument())

    expect(onClose).not.toHaveBeenCalled()

    fireEvent.keyDown(document, { key: 'Escape' })
    expect(onClose).toHaveBeenCalledOnce()
  })

  it('under StrictMode, only the surviving effect invocation pops up a menu', async () => {
    const onClose = vi.fn()
    render(
      <StrictMode>
        <ContextMenu isOpen position={{ x: 10, y: 20 }} items={singleItem()} onClose={onClose} />
      </StrictMode>,
    )

    await waitFor(() => expect(invokeMock).toHaveBeenCalledOnce())
    await waitFor(() => expect(menuNewMock).toHaveBeenCalledTimes(2))
    await waitFor(() => expect(closeMock).toHaveBeenCalledTimes(2))
    expect(invokeMock).toHaveBeenCalledOnce()
  })
})

describe('ContextMenu — in the phone app', () => {
  it('renders the menu itself and pops no native one', async () => {
    platform.mobile = true
    const onClick = vi.fn()
    const { getByText } = render(
      <ContextMenu
        isOpen
        position={{ x: 4, y: 4 }}
        items={[{ id: 'a', label: 'Rename', onClick }]}
        onClose={vi.fn()}
      />,
    )

    fireEvent.click(getByText('Rename'))
    expect(onClick).toHaveBeenCalledOnce()
    expect(menuNewMock).not.toHaveBeenCalled()
    expect(invokeMock).not.toHaveBeenCalled()
  })
})

describe('ContextMenu — in a page the shell hosts', () => {
  const win = window as unknown as Record<string, unknown>

  beforeEach(() => {
    delete (window as TauriWindow).__TAURI_INTERNALS__
    win.crowbar = { post: vi.fn(), onmessage: null }
    win.__CROWBAR__ = { api: 'crowbar://local', host: 'local' }
  })

  afterEach(() => {
    delete win.crowbar
    delete win.__CROWBAR__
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
})
