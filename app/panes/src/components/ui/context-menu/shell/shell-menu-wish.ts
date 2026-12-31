import type { MenuWish } from '@/sdk/wish/ask/menu-wish'
import type { WishEntry } from '@/sdk/wish/part/wish-entry'
import type { WishGroup } from '@/sdk/wish/part/wish-group'
import type { ShellMenuItem } from './shell-menu-item'

type Anchor = Pick<DOMRect, 'x' | 'y'> & Partial<Pick<DOMRect, 'width' | 'height'>>

function entryOf({ id, label, disabled }: ShellMenuItem): WishEntry {
  return { id, title: label, role: 'plain', enabled: !disabled }
}

function submenuOf({ label, items = [] }: ShellMenuItem): WishGroup {
  return { title: label, entries: items.map(entryOf) }
}

function withItem(groups: WishGroup[], item: ShellMenuItem): WishGroup[] {
  if (item.separator) return [...groups, { entries: [] }]
  if (item.items?.length) return [...groups, submenuOf(item), { entries: [] }]
  const last = groups[groups.length - 1] ?? { entries: [] }
  return [...groups.slice(0, -1), { ...last, entries: [...last.entries, entryOf(item)] }]
}

export function groupsOf(items: ShellMenuItem[]): WishGroup[] {
  return items.reduce(withItem, []).filter(({ entries }) => entries.length > 0)
}

export function menuWish(groups: WishGroup[], anchor: Anchor): MenuWish {
  const { x, y, width = 0, height = 0 } = anchor
  return { kind: 'menu', anchor: { x, y, width, height }, groups }
}

export function itemWith(items: ShellMenuItem[], id: string): ShellMenuItem | undefined {
  return items.flatMap((item) => [item, ...(item.items ?? [])]).find((item) => item.id === id)
}
