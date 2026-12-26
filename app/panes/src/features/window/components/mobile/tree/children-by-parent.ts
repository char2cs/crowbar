import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { compareSidebarRows } from '@/components/sidebar/row/drag/row-order'

export function childrenByParent(rows: readonly SidebarRow[]) {
  const ids = new Set(rows.map((r) => r.id))
  const byParent = new Map<string | null, SidebarRow[]>()
  for (const row of rows) {
    const parentId = row.parentId !== null && ids.has(row.parentId) ? row.parentId : null
    byParent.set(parentId, [...(byParent.get(parentId) ?? []), row])
  }
  for (const siblings of byParent.values()) siblings.sort(compareSidebarRows)
  return byParent
}
