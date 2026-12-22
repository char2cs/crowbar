import type { ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { isDesktopApp } from '@/lib/native/tauri-runtime'
import { showNativeContextMenu } from '@/lib/native/native-context-menu'
import { canAskShellMenu, popShellMenu } from '@/sdk/shell/shell-menu'
import type { ShellMenuEntry } from '@/sdk/shell/shell-menu-entry'

export function hasNativeMenu(): boolean {
  return canAskShellMenu() || isDesktopApp()
}

export async function showNativeMenu(
  items: ContextMenuItem[],
  position: { x: number; y: number },
  isCancelled: () => boolean = () => false,
): Promise<void> {
  if (!canAskShellMenu()) return showNativeContextMenu(items, position, isCancelled)
  await Promise.resolve()
  if (isCancelled()) return
  const path = await popShellMenu(toShellEntries(items), position)
  if (!isCancelled()) itemAt(items, path)?.onClick()
}

function toShellEntry(item: ContextMenuItem): ShellMenuEntry {
  if (item.separator) return { kind: 'separator' }
  const enabled = !item.disabled
  if (!item.items?.length) return { kind: 'item', label: item.label, enabled }
  return { kind: 'submenu', label: item.label, enabled, entries: toShellEntries(item.items) }
}

function toShellEntries(items: ContextMenuItem[]): ShellMenuEntry[] {
  return items.map(toShellEntry)
}

function itemAt(items: ContextMenuItem[], path: number[] | null): ContextMenuItem | undefined {
  const [first, ...rest] = path ?? []
  const item = first === undefined ? undefined : items[first]
  if (!item || rest.length === 0) return item?.items?.length ? undefined : item
  return item.items ? itemAt(item.items, rest) : undefined
}
