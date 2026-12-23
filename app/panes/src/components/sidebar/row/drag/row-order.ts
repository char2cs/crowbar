import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import { createdInstant } from '@/lib/store/created-instant'

const KIND_RANK = { folder: 0, chat: 2 } as const

export function compareSidebarRows(a: SidebarRow, b: SidebarRow): number {
  if (a.order !== b.order) return a.order - b.order
  const rank = (a.rank ?? KIND_RANK[a.kind]) - (b.rank ?? KIND_RANK[b.kind])
  if (rank !== 0) return rank
  const created = createdInstant(a.createdAt) - createdInstant(b.createdAt)
  if (created !== 0) return created
  return a.id < b.id ? -1 : a.id > b.id ? 1 : 0
}
