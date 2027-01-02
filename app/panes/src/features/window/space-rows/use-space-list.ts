import { useMemo, useState } from 'react'
import { useStore } from 'zustand'
import { treeDropTargets } from '@/components/sidebar/drop/tree-drop-targets'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import { extensionStore } from '@/core/entities/extension/extension-store'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { useActiveSessionList } from '@/core/entities/selection/active-sessions'
import { selectAgentChat, selectTrees, useSelect } from '@/core/entities/selection/select'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isImageUrl, projectIconUrl } from '@/features/window/lib/project-icon-url'
import { treeLocks } from '@/features/window/row-commands/row-intents'
import { levelsOf } from '@/features/window/space-rows/removal/levels'
import { threadRemoval } from '@/features/window/space-rows/removal/swept-rows'
import { rowMenu } from '@/features/window/space-rows/row-menu'
import { spaceRows, type SpaceRows } from '@/features/window/space-rows/space-rows'
import { isHostResolved } from '@/lib/host/host-resolve'
import { projectAssetURL } from '@/lib/project/project-url'
import { useIconDataUris } from '@/lib/shell/icon-data-uri'
import { useLocalOperationsStore } from '@/lib/store/local-operations'

const EMPTY_TREE: TreeRow[] = []
const NO_EXTENSIONS: readonly ExtensionContribution[] = []
const IMAGE = 'image'

function markUrlOf(spaceId: string | null) {
  const reachable = spaceId && isHostResolved({ projectId: spaceId }) ? spaceId : null
  return (row: SidebarRow) =>
    reachable && row.mark?.kind === IMAGE ? projectAssetURL(reachable, row.mark.value) : null
}

function withMarkData(row: SidebarRow, data: string | null | undefined): SidebarRow {
  if (row.mark?.kind !== IMAGE) return row
  return { ...row, mark: data ? { kind: IMAGE, value: data } : undefined }
}

function useIconsAsData(
  spaceId: string | null,
  rows: readonly SidebarRow[],
  projects: readonly HostedSpace[],
) {
  const markUrl = markUrlOf(spaceId)
  const rowUrls = rows.flatMap((row) => markUrl(row) ?? [])
  const projectUrls = projects.flatMap((p) => {
    const url = projectIconUrl(p)
    return isImageUrl(url) ? [url] : []
  })
  const icons = useIconDataUris([...rowUrls, ...projectUrls])
  const project = (held: HostedSpace): HostedSpace => {
    const url = projectIconUrl(held)
    return url ? { ...held, avatarUrl: icons.get(url) ?? undefined } : held
  }
  return {
    rows: rows.map((row) => withMarkData(row, icons.get(markUrl(row) ?? ''))),
    project,
  }
}

function useTreeRows(spaceId: string | null, hostId: string): SpaceRows {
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

function useChatIdsWhere(
  rows: readonly SidebarRow[],
  field: 'working' | 'pendingMove',
): ReadonlySet<string> {
  const key = useSelect((s) =>
    rows.flatMap((row) => (selectAgentChat(s, row.id)?.[field] ? [row.id] : [])).join('\n'),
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

function useMarkedRows(spaceId: string | null, hostId: string) {
  const { rows: plain, facts } = useTreeRows(spaceId, hostId)
  const focusedChatId = useStore(windowPaneStore, (s) => s.panes[s.activePaneId]?.chatId ?? null)
  const working = useChatIdsWhere(plain, 'working')
  const rows = useMemo(() => {
    const marks = { working, focusedChatId }
    return plain.map((row) => marked(row, marks))
  }, [plain, working, focusedChatId])
  return { rows, facts, focusedChatId }
}

interface MenuSources {
  contributions: readonly ExtensionContribution[]
  moving: ReadonlySet<string>
  running: ReturnType<typeof runningByChat>
}

function runningByChat(sessions: ReturnType<typeof useActiveSessionList>) {
  return new Map(sessions.map((session) => [session.chatId, session]))
}

function menusOf({ rows, facts }: SpaceRows, { contributions, moving, running }: MenuSources) {
  const levels = levelsOf(rows)
  const menuOf = (row: SidebarRow) => {
    const held = facts.get(row.id)
    const waiting = moving.has(row.id) || Boolean(held?.thread?.pendingMove)
    const removal = threadRemoval(levels, facts, row.id)
    const at = { contributions, moving: waiting, running: running.get(row.id), removal }
    return held ? [[row.id, rowMenu(row, held, at)] as const] : []
  }
  return Object.fromEntries(rows.flatMap(menuOf))
}

function useRowMenus({ rows, facts }: SpaceRows, hostId: string) {
  const contributions =
    useStore(extensionStore, (s) => s.hosts[hostId]?.contributions) ?? NO_EXTENSIONS
  const sessions = useActiveSessionList()
  const running = useMemo(() => runningByChat(sessions), [sessions])
  const moving = useChatIdsWhere(rows, 'pendingMove')
  const menus = useMemo(
    () => menusOf({ rows, facts }, { contributions, moving, running }),
    [rows, facts, contributions, moving, running],
  )
  return { menus, contributions, running }
}

function useRowDrop({ rows, facts }: SpaceRows) {
  const [subjectId, setDragged] = useState<string | null>(null)
  const drop = useMemo(
    () => (subjectId ? treeDropTargets(rows, subjectId, treeLocks({ rows, facts })) : null),
    [rows, facts, subjectId],
  )
  return { drop, setDragged }
}

export function useSpaceList(
  spaceId: string | null,
  hostId: string,
  projects: readonly HostedSpace[],
) {
  const list = useMarkedRows(spaceId, hostId)
  const menus = useRowMenus(list, hostId)
  const icons = useIconsAsData(spaceId, list.rows, projects)
  const drag = useRowDrop(list)
  const snapshot = {
    focusedChatId: list.focusedChatId,
    rows: icons.rows,
    actions: menus.menus,
    drop: drag.drop,
    toProject: icons.project,
  }
  return { ...list, ...menus, snapshot, setDragged: drag.setDragged }
}
