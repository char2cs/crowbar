import { createStore } from 'zustand'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'

const registry = createStore<{ rows: Readonly<Record<string, { row: SidebarRow }>> }>()(() => ({
  rows: {},
}))

export function registerRecentsRow(row: SidebarRow): () => void {
  const entry = { row }
  registry.setState((s) => ({ rows: { ...s.rows, [row.id]: entry } }))
  return () =>
    registry.setState((s) => {
      if (s.rows[row.id] !== entry) return s
      const rows = { ...s.rows }
      delete rows[row.id]
      return { rows }
    })
}

export function recentsRowOf(chatId: string): SidebarRow | undefined {
  return registry.getState().rows[chatId]?.row
}
