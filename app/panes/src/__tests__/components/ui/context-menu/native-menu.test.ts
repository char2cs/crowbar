import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { hasNativeMenu, showNativeMenu } from '@/components/ui/context-menu/native-menu'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'

const win = window as unknown as Record<string, unknown>
const at = { x: 5, y: 9 }
const clicks = { copy: vi.fn(), rename: vi.fn(), left: vi.fn(), right: vi.fn() }

const items: ContextMenuItem[] = [
  { id: 'copy', label: 'Copy', onClick: clicks.copy },
  { id: 'sep', label: '', separator: true, onClick: () => {} },
  { id: 'rename', label: 'Rename', disabled: true, onClick: clicks.rename },
  {
    id: 'split',
    label: 'Split',
    onClick: () => {},
    items: [
      { id: 'left', label: 'Left', onClick: clicks.left },
      { id: 'right', label: 'Right', onClick: clicks.right },
    ],
  },
]

const splitEntries = [
  { kind: 'item', label: 'Left', enabled: true },
  { kind: 'item', label: 'Right', enabled: true },
]

function hosted() {
  win.crowbar = { post: vi.fn(), onmessage: null }
  win.__CROWBAR__ = { api: 'crowbar://local', host: 'local' }
}

function choosing(path: number[] | null) {
  return vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(JSON.stringify({ path })))
}

afterEach(() => {
  delete win.crowbar
  delete win.__CROWBAR__
  leaveSheetShell()
  vi.restoreAllMocks()
  Object.values(clicks).forEach((click) => click.mockClear())
})

describe('native menu in a pane of the Crowbar shell', () => {
  it('is offered only when the shell hosts the page', () => {
    expect(hasNativeMenu()).toBe(false)
    hosted()
    expect(hasNativeMenu()).toBe(true)
  })

  it('asks the shell with the menu as entries at the pointer', async () => {
    hosted()
    const fetchMock = choosing(null)

    await showNativeMenu(items, at)

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(JSON.parse(init.body as string)).toEqual({
      x: 5,
      y: 9,
      entries: [
        { kind: 'item', label: 'Copy', enabled: true },
        { kind: 'separator' },
        { kind: 'item', label: 'Rename', enabled: false },
        { kind: 'submenu', label: 'Split', enabled: true, entries: splitEntries },
      ],
    })
  })

  it.each([
    ['a top-level row', [0], [clicks.copy]],
    ['a submenu row', [3, 1], [clicks.right]],
    ['the submenu header itself', [3], []],
    ['nothing', null, []],
    ['a row that is not there', [9], []],
  ] as const)('runs only the row the shell chose: %s', async (_name, path, ran) => {
    hosted()
    choosing(path === null ? null : [...path])

    await showNativeMenu(items, at)

    Object.values(clicks).forEach((click) =>
      expect(click).toHaveBeenCalledTimes((ran as readonly unknown[]).includes(click) ? 1 : 0),
    )
  })

  it.each([
    ['before the shell is asked', () => true],
    ['while the shell menu is up', vi.fn().mockReturnValueOnce(false).mockReturnValue(true)],
  ])('does nothing once cancelled %s', async (_name, isCancelled) => {
    hosted()
    choosing([0])

    await showNativeMenu(items, at, isCancelled)

    expect(clicks.copy).not.toHaveBeenCalled()
  })
})

describe('native menu where the shell draws menus as sheets', () => {
  it.each([
    ['copy', [clicks.copy]],
    ['right', [clicks.right]],
    ['gone', []],
  ] as const)('runs only the row that was picked: %s', async (entry, ran) => {
    const shell = enterSheetShell('menu')
    const shown = showNativeMenu(items, at)
    await Promise.resolve()

    await shell.answer({ kind: 'pickEntry', entry })
    await shown

    expect(shell.wishOf('menu').anchor).toEqual({ ...at, width: 0, height: 0 })
    Object.values(clicks).forEach((click) =>
      expect(click).toHaveBeenCalledTimes((ran as readonly unknown[]).includes(click) ? 1 : 0),
    )
  })
})
