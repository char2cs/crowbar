import type * as TauriMenu from '@tauri-apps/api/menu'

import type { ContextMenuItem } from '@/lib/context-menu-item'
import { tauriInvoke } from '@/lib/tauri-runtime'

type NativeMenuEntry = TauriMenu.MenuItem | TauriMenu.Submenu | TauriMenu.PredefinedMenuItem

interface Closable {
  close(): Promise<void>
}

interface MenuBuild {
  api: typeof TauriMenu
  menuId: number
  owned: Closable[]
  onChosen(): void
}

interface Position {
  x: number
  y: number
}

type ParentItem = ContextMenuItem & { items: ContextMenuItem[] }

function hasChildren(item: ContextMenuItem): item is ParentItem {
  return item.items !== undefined && item.items.length > 0
}

async function toSubmenu(build: MenuBuild, item: ParentItem): Promise<NativeMenuEntry> {
  const items = await toEntries(build, item.items)
  return build.api.Submenu.new({ text: item.label, enabled: !item.disabled, items })
}

function toMenuItem(build: MenuBuild, item: ContextMenuItem): Promise<NativeMenuEntry> {
  const choose = () => {
    item.onClick()
    build.onChosen()
  }
  return build.api.MenuItem.new({
    id: `${build.menuId}:${item.id}`,
    text: item.label,
    enabled: !item.disabled,
    accelerator: item.shortcut,
    action: choose,
  })
}

async function toEntry(build: MenuBuild, item: ContextMenuItem): Promise<NativeMenuEntry> {
  const entry = await createEntry(build, item)
  build.owned.push(entry)
  return entry
}

function createEntry(build: MenuBuild, item: ContextMenuItem): Promise<NativeMenuEntry> {
  if (item.separator) return build.api.PredefinedMenuItem.new({ item: 'Separator' })
  if (hasChildren(item)) return toSubmenu(build, item)
  return toMenuItem(build, item)
}

async function toEntries(build: MenuBuild, items: ContextMenuItem[]): Promise<NativeMenuEntry[]> {
  return items.reduce<Promise<NativeMenuEntry[]>>(
    async (previous, item) => [...(await previous), await toEntry(build, item)],
    Promise.resolve([]),
  )
}

async function closeAll(owned: Closable[]): Promise<void> {
  await Promise.all(owned.map((resource) => resource.close()))
}

class NativeContextMenu {
  private open: Closable[] = []
  private seq = 0
  private menuApi: Promise<typeof TauriMenu> | null = null

  async show(
    items: ContextMenuItem[],
    position: Position,
    isCancelled?: () => boolean,
  ): Promise<void> {
    await this.release(this.open)
    const api = await this.loadApi()
    const owned: Closable[] = []
    const onChosen = () => void this.release(owned)
    const entries = await toEntries({ api, menuId: this.seq++, owned, onChosen }, items)
    const menu = await api.Menu.new({ items: entries })
    owned.push(menu)
    if (isCancelled?.()) return this.release(owned)
    this.open = owned
    await this.popup(menu.rid, position, owned)
  }

  private async popup(rid: number, position: Position, owned: Closable[]): Promise<void> {
    try {
      await tauriInvoke('popup_native_context_menu', { rid, x: position.x, y: position.y })
    } catch (error) {
      await this.release(owned)
      throw error
    }
  }

  private loadApi(): Promise<typeof TauriMenu> {
    this.menuApi ??= import('@tauri-apps/api/menu')
    return this.menuApi
  }

  private async release(owned: Closable[]): Promise<void> {
    if (this.open === owned) this.open = []
    await closeAll(owned)
  }
}

const nativeContextMenu = new NativeContextMenu()

export function showNativeContextMenu(
  items: ContextMenuItem[],
  position: Position,
  isCancelled?: () => boolean,
): Promise<void> {
  return nativeContextMenu.show(items, position, isCancelled)
}
