import { useMemo } from 'react'
import { useStore } from 'zustand'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { entityStore } from '@/core/entities/entity/entity-store'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { selectAgentChat, selectTrees, useSelect } from '@/core/entities/selection/select'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { spaceRows } from '@/features/window/space-rows/space-rows'
import { isHostResolved } from '@/lib/host/host-resolve'
import { projectAssetURL } from '@/lib/project/project-url'
import { useLocalOperationsStore } from '@/lib/store/local-operations'

const EMPTY_TREE: TreeRow[] = []
const IMAGE = 'image'

function reachableMark(row: SidebarRow, spaceId: string | null): SidebarRow['mark'] {
  if (row.mark?.kind !== IMAGE) return row.mark
  if (!spaceId || !isHostResolved({ projectId: spaceId })) return undefined
  return { kind: IMAGE, value: projectAssetURL(spaceId, row.mark.value) }
}

function useTreeRows(spaceId: string | null, hostId: string): SidebarRow[] {
  const trees = useSelect(selectTrees)
  const tree = (spaceId && trees[spaceId]) || EMPTY_TREE
  const folders = useStore(entityStore, (s) => s.byKind.folder)
  const threads = useStore(entityStore, (s) => s.byKind.thread)
  const decorations = useStore(extensionStore, (s) => s.hosts[hostId]?.spaces[spaceId ?? ''])
  const operations = useLocalOperationsStore((s) => s.ops)
  return useMemo(() => {
    const at = { spaceId: spaceId ?? '', hostId, tree }
    return spaceRows({ ...at, folders, threads, decorations, operations })
  }, [spaceId, hostId, tree, folders, threads, decorations, operations])
}

function useWorkingChatIds(rows: readonly SidebarRow[]): ReadonlySet<string> {
  const key = useSelect((s) =>
    rows.flatMap((row) => (selectAgentChat(s, row.id)?.working ? [row.id] : [])).join('\n'),
  )
  return useMemo(() => new Set(key.split('\n')), [key])
}

interface Marks {
  working: ReadonlySet<string>
  focusedChatId: string | null
}

function marked(row: SidebarRow, { working, focusedChatId }: Marks): SidebarRow {
  return {
    ...row,
    working: row.working || working.has(row.id),
    hasView: row.kind === 'chat' && row.id === focusedChatId,
  }
}

export function useSpaceList(spaceId: string | null, hostId: string): SidebarRow[] {
  const plain = useTreeRows(spaceId, hostId)
  const focusedChatId = useStore(windowPaneStore, (s) => s.panes[s.activePaneId]?.chatId ?? null)
  const working = useWorkingChatIds(plain)
  return useMemo(() => {
    const marks = { working, focusedChatId }
    return plain.map((row) => ({ ...marked(row, marks), mark: reachableMark(row, spaceId) }))
  }, [plain, working, focusedChatId, spaceId])
}
