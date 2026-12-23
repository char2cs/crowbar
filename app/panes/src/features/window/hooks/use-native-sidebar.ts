import { useEffect, useEffectEvent, useMemo, useState } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { useStore } from 'zustand'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { treeDropTargets, type RowDrop } from '@/components/sidebar/drop/tree-drop-targets'
import { useNativeReadout } from '@/components/layout/readout/use-readout-lines'
import { hostNetStateOf } from '@/components/layout/readout/face/build-readout-lines'
import { handleCreateHomeThread } from '@/components/layout/action/home-actions'
import { openHomeChat } from '@/components/layout/action/open-actions'
import { useSidebarHostFilter } from '@/components/layout/sidebar-panel/use-sidebar-host-filter'
import { selectAgentChat, selectTrees, useSelect } from '@/core/entities/selection/select'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import { extensionStore } from '@/core/entities/extension/extension-store'
import type { ActiveSession } from '@/core/entities/selection/active-session'
import { hostStatusOf, subscribeHostStatusOf } from '@/features/hosts/lib/probe/host-status'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { type HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import { type Host } from '@/features/hosts/types/host'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isImageUrl, projectIconUrl } from '@/features/window/lib/project-icon-url'
import { runRowIntent, treeLocks, type RowContext } from '@/features/window/row-commands/row-intents'
import { rowMenu } from '@/features/window/space-rows/row-menu'
import { spaceRows, type SpaceRows } from '@/features/window/space-rows/space-rows'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import {
  onNativeChromeIntent,
  setNativeSidebar,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'
import { useActiveSessionList } from '@/core/entities/selection/active-sessions'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { useIconDataUris } from '@/lib/shell/icon-data-uri'
import { projectAssetURL } from '@/lib/project/project-url'
import { isHostResolved } from '@/lib/host/host-resolve'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'

interface NativeSidebarProps {
  activeProjectId: string | undefined
  projects: HostedSpace[]
  onSelectProject: (projectId: string) => void
}

const EMPTY: NativeSidebar = {
  focusedChatId: null,
  activeProjectId: null,
  projects: [],
  hosts: [],
  rows: [],
  active: [],
  collapsed: [],
  actions: {},
  drop: null,
  readout: null,
}

const ADD_HOST_ROUTE = '/add-host'

const closeChatList = () => useMobileScreenStore.getState().setChatListOpen(false)

const EMPTY_TREE: TreeRow[] = []
const NO_EXTENSIONS: readonly ExtensionContribution[] = []

function useIconsAsData(
  spaceId: string | null,
  rows: readonly SidebarRow[],
  projects: readonly HostedSpace[],
) {
  const reachable = spaceId && isHostResolved({ projectId: spaceId }) ? spaceId : null
  const markUrl = (row: SidebarRow) =>
    reachable && row.mark?.kind === 'image' ? projectAssetURL(reachable, row.mark.value) : null
  const rowUrls = rows.flatMap((row) => markUrl(row) ?? [])
  const projectUrls = projects.flatMap((p) => {
    const url = projectIconUrl(p)
    return isImageUrl(url) ? [url] : []
  })
  const icons = useIconDataUris([...rowUrls, ...projectUrls])
  return {
    row: (row: SidebarRow): SidebarRow => {
      if (row.mark?.kind !== 'image') return row
      const url = markUrl(row)
      const value = url ? icons.get(url) : null
      return { ...row, mark: value ? { kind: 'image', value } : undefined }
    },
    project: (project: HostedSpace): HostedSpace => {
      const url = projectIconUrl(project)
      return url ? { ...project, avatarUrl: icons.get(url) ?? undefined } : project
    },
  }
}

function useHostStatusVersion(hostIds: readonly string[]): number {
  const [version, setVersion] = useState(0)
  const hostKey = hostIds.join('\n')
  useEffect(() => {
    const bump = () => setVersion((v) => v + 1)
    const stops = hostKey
      .split('\n')
      .filter(Boolean)
      .map((id) => subscribeHostStatusOf(id, bump))
    return () => stops.forEach((stop) => stop())
  }, [hostKey])
  return version
}

function useChatIdsWhere(
  chatIds: readonly string[],
  field: 'working' | 'pendingMove',
): ReadonlySet<string> {
  const key = useSelect((s) => chatIds.filter((id) => selectAgentChat(s, id)?.[field]).join('\n'))
  return useMemo(() => new Set(key.split('\n')), [key])
}

function useFolds() {
  const [collapsed, setCollapsed] = useState<ReadonlySet<string>>(new Set())
  const toggle = (id: string) =>
    setCollapsed((current) => {
      const next = new Set(current)
      if (!next.delete(id)) next.add(id)
      return next
    })
  return { collapsed, toggle }
}

type Navigate = ReturnType<typeof useNavigate>
type HostStreams = ReturnType<typeof useConnectionStore.getState>['hostStreams']

function hostDotState(id: string, hostStreams: HostStreams): HostDotState {
  const status = hostStatusOf(id)
  return status === 'up' && hostStreams[id] === 'disconnected' ? 'no-live-stream' : status
}

function hostEntries(
  hostIds: readonly string[],
  hostConfigs: readonly Host[],
  hostStreams: HostStreams,
): NativeSidebar['hosts'] {
  const nameOf = (id: string) =>
    id === LOCAL_HOST.id ? LOCAL_HOST.name : (hostConfigs.find((h) => h.id === id)?.name ?? id)
  return hostIds.map((id) => ({ id, name: nameOf(id), state: hostDotState(id, hostStreams) }))
}

interface SnapshotInput {
  focusedChatId: string | null
  projectId: string | null
  shownProjects: HostedSpace[]
  toProject: (project: HostedSpace) => HostedSpace
  hostIds: readonly string[]
  hostConfigs: readonly Host[]
  hostStreams: HostStreams
  rows: SidebarRow[]
  actions: NativeSidebar['actions']
  drop: RowDrop | null
  runningIds: ReadonlySet<string>
  collapsed: ReadonlySet<string>
  readout: ReturnType<typeof useNativeReadout>
}

function readoutWithHosts(
  readout: SnapshotInput['readout'],
  hostConfigs: readonly Host[],
  hostStreams: HostStreams,
): NativeSidebar['readout'] {
  if (!readout) return readout
  const hosts = hostConfigs.map((h) => ({
    name: h.name,
    net: hostNetStateOf(hostDotState(h.id, hostStreams)),
  }))
  return { ...readout, hosts }
}

function nativeSidebarSnapshot(input: SnapshotInput): NativeSidebar {
  const { rows, runningIds, hostConfigs, hostStreams } = input
  const running = rows.filter((r) => r.kind === 'chat' && runningIds.has(r.id))
  return {
    focusedChatId: input.focusedChatId,
    activeProjectId: input.projectId,
    projects: input.shownProjects.map(input.toProject),
    hosts: hostEntries(input.hostIds, hostConfigs, hostStreams),
    rows,
    actions: input.actions,
    drop: input.drop,
    active: running.map((r) => ({ id: r.id })),
    collapsed: [...input.collapsed],
    readout: readoutWithHosts(input.readout, hostConfigs, hostStreams),
  }
}

function selectHomeRow(spaceId: string | null, rowId: string, navigate: Navigate): void {
  if (!spaceId) return
  closeChatList()
  void openHomeChat(spaceId, spaceId, rowId, navigate)
}

function newHomeThread(spaceId: string | null, navigate: Navigate): void {
  if (!spaceId) return
  void handleCreateHomeThread(spaceId, spaceId, navigate)
}

function addHost(navigate: Navigate): void {
  useUIState.getState().setIsHostPickerOpen(false)
  useUIState.getState().setIsSettingsDialogVisible(false)
  void navigate({ to: ADD_HOST_ROUTE })
}

function openHostPicker(): void {
  closeChatList()
  useUIState.getState().setIsHostPickerOpen(true)
}

function openSettings(): void {
  closeChatList()
  useUIState.getState().openSettingsDialog()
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

function useSidebarRows(spaceId: string | null, hostId: string) {
  const { rows: plain, facts } = useTreeRows(spaceId, hostId)
  const focusedChatId = useStore(windowPaneStore, (s) => s.panes[s.activePaneId]?.chatId ?? null)
  const working = useChatIdsWhere(
    plain.map((row) => row.id),
    'working',
  )
  const rows = useMemo(
    () =>
      plain.map((row) => ({
        ...row,
        working: row.working || working.has(row.id),
        hasView: row.kind === 'chat' && row.id === focusedChatId,
      })),
    [plain, working, focusedChatId],
  )
  return { rows, facts, focusedChatId }
}

function useRunningSessions(): ReadonlyMap<string, ActiveSession> {
  const sessions = useActiveSessionList()
  return useMemo(() => new Map(sessions.map((s) => [s.chatId, s])), [sessions])
}

function useRowMenus(rows: readonly SidebarRow[], facts: SpaceRows['facts'], hostId: string) {
  const contributions =
    useStore(extensionStore, (s) => s.hosts[hostId]?.contributions) ?? NO_EXTENSIONS
  const running = useRunningSessions()
  const moving = useChatIdsWhere(
    rows.map((row) => row.id),
    'pendingMove',
  )
  const menus = useMemo(() => {
    const menuOf = (row: SidebarRow) => {
      const held = facts.get(row.id)
      const at = { contributions, moving: moving.has(row.id), running: running.get(row.id) }
      return held ? [[row.id, rowMenu(row, held, at)] as const] : []
    }
    return Object.fromEntries(rows.flatMap(menuOf))
  }, [rows, facts, contributions, moving, running])
  return { menus, contributions, running }
}

function useRowDrag(rows: readonly SidebarRow[], facts: SpaceRows['facts']) {
  const [subjectId, setSubjectId] = useState<string | null>(null)
  const drop = useMemo(
    () => (subjectId ? treeDropTargets(rows, subjectId, treeLocks(rows, facts)) : null),
    [rows, facts, subjectId],
  )
  return { drop, setSubjectId }
}

function useHostInputs() {
  const hostConfigs = useHostConfigStore((s) => s.hosts)
  return {
    hostConfigs,
    hostStreams: useConnectionStore((s) => s.hostStreams),
    readout: useNativeReadout(),
    hostVersion: useHostStatusVersion(hostConfigs.map((h) => h.id)),
  }
}

function usePushSnapshot(input: SnapshotInput, shown: string | undefined, hostVersion: number) {
  const push = useEffectEvent(() => {
    setNativeSidebar(nativeSidebarSnapshot(input))
  })
  const { focusedChatId, projectId, shownProjects, toProject, hostIds } = input
  const { hostConfigs, hostStreams, rows, actions, drop, runningIds, collapsed, readout } = input
  useEffect(
    () => push(),
    [
      readout,
      rows,
      actions,
      drop,
      collapsed,
      focusedChatId,
      projectId,
      shownProjects,
      hostIds,
      shown,
      hostConfigs,
      hostStreams,
      hostVersion,
      runningIds,
      toProject,
    ],
  )
}

export function useNativeSidebar({
  activeProjectId,
  projects,
  onSelectProject,
}: NativeSidebarProps) {
  const navigate = useNavigate()
  const projectId = activeProjectId ?? null
  const hostId = projects.find((p) => p.id === projectId)?.hostId ?? LOCAL_HOST_ID
  const filter = useSidebarHostFilter(projects, activeProjectId, onSelectProject)
  const { rows, facts, focusedChatId } = useSidebarRows(projectId, hostId)
  const { menus, contributions, running } = useRowMenus(rows, facts, hostId)
  const { drop, setSubjectId } = useRowDrag(rows, facts)
  const { collapsed, toggle } = useFolds()
  const runningIds = useMemo(() => new Set(running.keys()), [running])
  const icons = useIconsAsData(projectId, rows, projects)
  const { hostVersion, ...host } = useHostInputs()
  const { hostIds, shown, shownProjects, selectHost } = filter
  const input = {
    focusedChatId,
    projectId,
    shownProjects,
    toProject: icons.project,
    hostIds,
    rows: rows.map(icons.row),
    actions: menus,
    drop,
    runningIds,
    collapsed,
  }
  usePushSnapshot({ ...input, ...host }, shown, hostVersion)

  useEffect(() => () => setNativeSidebar(EMPTY), [])

  const rowContext = (spaceId: string): RowContext => ({
    space: { spaceId, hostId },
    rows,
    facts,
    menus,
    contributions,
    running,
    openThread: (chatId) => openHomeChat(spaceId, spaceId, chatId, navigate),
    closeList: closeChatList,
  })

  const onIntent = useEffectEvent((intent: NativeChromeIntent) => {
    switch (intent.type) {
      case 'rowAction':
      case 'moveRow':
        setSubjectId(null)
        return projectId ? runRowIntent(rowContext(projectId), intent) : undefined
      case 'dragRow':
        return setSubjectId(intent.rowId)
      case 'selectRow':
        return selectHomeRow(projectId, intent.id, navigate)
      case 'newThread':
        return newHomeThread(projectId, navigate)
      case 'selectProject':
        return onSelectProject(intent.id)
      case 'selectHost':
        return selectHost(intent.id)
      case 'toggleFold':
        return toggle(intent.id)
      case 'openHostPicker':
        return openHostPicker()
      case 'addHost':
        return addHost(navigate)
      case 'openSettings':
        return openSettings()
    }
  })
  useEffect(() => onNativeChromeIntent(onIntent), [])

  return { shownHost: shown ?? null }
}
