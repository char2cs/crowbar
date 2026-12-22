import { useEffect, useEffectEvent, useMemo, useState } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { useStore } from 'zustand'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import { useNativeReadout } from '@/components/layout/readout/use-readout-lines'
import { hostNetStateOf } from '@/components/layout/readout/build-readout-lines'
import { handleCreateHomeThread } from '@/components/layout/action/home-actions'
import { openHomeChat } from '@/components/layout/action/open-actions'
import { useSidebarHostFilter } from '@/components/layout/sidebar-panel/use-sidebar-host-filter'
import { selectAgentChat, selectHomeTrees, useSelect } from '@/core/entities/selection/select'
import { EMPTY_HOME_TREE, type HomeTree } from '@/core/entities/sidebar/home-tree'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat/chat-label'
import { hostStatusOf, subscribeHostStatusOf } from '@/features/hosts/lib/probe/host-status'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { type HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import { type Host } from '@/features/hosts/types/host'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isImageUrl, projectIconUrl } from '@/features/window/lib/project-icon-url'
import { useMobileScreenStore } from '@/features/window/stores/layout/mobile-screen-store'
import { toast } from '@/features/window/stores/notice/toast-store'
import { useUIState } from '@/features/window/stores/ui/ui-state-store'
import { useHomeWorkspaceState } from '@/features/workspace/lib/home-workspace-resolver'
import {
  onNativeChromeIntent,
  setNativeSidebar,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/types/screen/native-sidebar'
import { useActiveSessionList } from '@/core/entities/selection/active-sessions'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import type { HostedSpace } from '@/core/entities/wire/space'
import { useIconDataUris } from '@/lib/shell/icon-data-uri'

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
  readout: null,
}

const ADD_HOST_ROUTE = '/add-host'

const closeChatList = () => useMobileScreenStore.getState().setChatListOpen(false)

function homeRows(
  tree: HomeTree,
  workspaceId: string | null,
  working: ReadonlySet<string>,
  focusedChatId: string | null,
): SidebarRow[] {
  const folders = tree.folders.map((folder): SidebarRow => ({
    id: folder.id,
    kind: 'folder',
    parentId: folder.parentId || null,
    order: folder.order,
    createdAt: folder.createdAt,
    label: folder.name,
    workspaceId,
    working: false,
    hasView: false,
  }))
  const chats = tree.chats.map((chat): SidebarRow => ({
    id: chat.id,
    kind: 'chat',
    parentId: chat.parentId || null,
    order: chat.order,
    createdAt: chat.createdAt,
    label: chat.title || UNTITLED_CHAT_LABEL,
    labelProvisional: !chat.title,
    workspaceId: chat.workspaceId ?? workspaceId,
    working: working.has(chat.id),
    hasView: chat.id === focusedChatId,
  }))
  return [...folders, ...chats]
}

function useProjectIconsAsData(projects: readonly HostedSpace[]) {
  const urls = projects.flatMap((p) => {
    const url = projectIconUrl(p)
    return isImageUrl(url) ? [url] : []
  })
  const icons = useIconDataUris(urls)
  return (project: HostedSpace): HostedSpace => {
    const url = projectIconUrl(project)
    return url ? { ...project, avatarUrl: icons.get(url) ?? undefined } : project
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

function useWorkingChatIds(chatIds: readonly string[]): ReadonlySet<string> {
  const key = useSelect((s) => chatIds.filter((id) => selectAgentChat(s, id)?.working).join('\n'))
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

interface HomeScope {
  projectId: string | null
  homeWsId: string | null
}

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
    active: running.map((r) => ({ id: r.id })),
    collapsed: [...input.collapsed],
    readout: readoutWithHosts(input.readout, hostConfigs, hostStreams),
  }
}

function selectHomeRow(scope: HomeScope, rowId: string, navigate: Navigate): void {
  if (!scope.projectId || !scope.homeWsId) return
  closeChatList()
  void openHomeChat(scope.projectId, scope.homeWsId, rowId, navigate)
}

function newHomeThread(scope: HomeScope, navigate: Navigate): void {
  if (!scope.projectId || !scope.homeWsId) {
    toast.error("Can't start a new thread yet")
    return
  }
  void handleCreateHomeThread(scope.projectId, scope.homeWsId, navigate)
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

function useSidebarRows(projectId: string | null) {
  const homeTrees = useSelect(selectHomeTrees)
  const tree = (projectId && homeTrees[projectId]) || EMPTY_HOME_TREE
  const homeWsId = useHomeWorkspaceState(projectId).wsId
  const focusedChatId = useStore(windowPaneStore, (s) => s.panes[s.activePaneId]?.chatId ?? null)
  const working = useWorkingChatIds(tree.chats.map((c) => c.id))
  const rows = useMemo(
    () => homeRows(tree, homeWsId, working, focusedChatId),
    [tree, homeWsId, working, focusedChatId],
  )
  return { rows, homeWsId, focusedChatId }
}

function useRunningChatIds(): ReadonlySet<string> {
  const sessions = useActiveSessionList()
  return useMemo(() => new Set(sessions.map((s) => s.chatId)), [sessions])
}

function useHostInputs(projects: readonly HostedSpace[]) {
  const hostConfigs = useHostConfigStore((s) => s.hosts)
  return {
    hostConfigs,
    hostStreams: useConnectionStore((s) => s.hostStreams),
    toProject: useProjectIconsAsData(projects),
    readout: useNativeReadout(),
    hostVersion: useHostStatusVersion(hostConfigs.map((h) => h.id)),
  }
}

function usePushSnapshot(input: SnapshotInput, shown: string | undefined, hostVersion: number) {
  const push = useEffectEvent(() => {
    setNativeSidebar(nativeSidebarSnapshot(input))
  })
  const { focusedChatId, projectId, shownProjects, toProject, hostIds } = input
  const { hostConfigs, hostStreams, rows, runningIds, collapsed, readout } = input
  useEffect(
    () => push(),
    [
      readout,
      rows,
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
  const filter = useSidebarHostFilter(projects, activeProjectId, onSelectProject)
  const { rows, homeWsId, focusedChatId } = useSidebarRows(projectId)
  const { collapsed, toggle } = useFolds()
  const runningIds = useRunningChatIds()
  const { hostVersion, ...host } = useHostInputs(projects)
  const { hostIds, shown, shownProjects, selectHost } = filter
  const input = { focusedChatId, projectId, shownProjects, hostIds, rows, runningIds, collapsed }
  usePushSnapshot({ ...input, ...host }, shown, hostVersion)

  useEffect(() => () => setNativeSidebar(EMPTY), [])

  const onIntent = useEffectEvent((intent: NativeChromeIntent) => {
    const scope = { projectId, homeWsId }
    switch (intent.type) {
      case 'selectRow':
        return selectHomeRow(scope, intent.id, navigate)
      case 'newThread':
        return newHomeThread(scope, navigate)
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
