import type { ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { canAskShellMenu, popShellMenu } from '@/sdk/shell/shell-menu'
import type { ShellMenuEntry } from '@/sdk/shell/shell-menu-entry'
import { askShell, shellDraws } from '@/lib/shell/sheet/shell-sheets'
import { groupsOf, itemWith, menuWish } from './shell/shell-menu-wish'

export function hasNativeMenu(): boolean {
  return canAskShellMenu()
}

async function askSheetMenu(
  items: ContextMenuItem[],
  position: { x: number; y: number },
): Promise<Pick<ContextMenuItem, 'onClick'> | undefined> {
  const answer = await askShell(menuWish(groupsOf(items), position))
  return answer.kind === 'pickEntry' ? itemWith(items, answer.entry) : undefined
}

async function askPopupMenu(
  items: ContextMenuItem[],
  position: { x: number; y: number },
): Promise<Pick<ContextMenuItem, 'onClick'> | undefined> {
  return itemAt(items, await popShellMenu(toShellEntries(items), position))
}

export async function showNativeMenu(
  items: ContextMenuItem[],
  position: { x: number; y: number },
  isCancelled: () => boolean = () => false,
): Promise<void> {
  await Promise.resolve()
  if (isCancelled()) return
  const askMenu = shellDraws('menu') ? askSheetMenu : askPopupMenu
  const chosen = await askMenu(items, position)
  if (!isCancelled()) chosen?.onClick()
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
