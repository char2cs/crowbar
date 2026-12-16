import { useEffect, useEffectEvent, useMemo, useState } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { useStore } from 'zustand'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import { useNativeReadout } from '@/components/layout/use-readout-lines'
import { hostNetStateOf } from '@/components/layout/build-readout-lines'
import { handleCreateHomeThread } from '@/components/layout/home-actions'
import { openHomeChat } from '@/components/layout/open-actions'
import { useSidebarHostFilter } from '@/components/layout/use-sidebar-host-filter'
import { selectAgentChat, selectHomeTrees, useSelect } from '@/core/entities/select'
import { EMPTY_HOME_TREE, type HomeTree } from '@/core/entities/views-from-entities'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat-label'
import { hostStatusOf, subscribeHostStatusOf } from '@/features/hosts/lib/host-status'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { LOCAL_HOST, type HostDotState } from '@/features/hosts/types'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useMobileScreenStore } from '@/features/window/stores/mobile-screen-store'
import { toast } from '@/features/window/stores/toast-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { useHomeWorkspaceState } from '@/features/workspace/lib/home-workspace-resolver'
import {
  onNativeChromeIntent,
  setNativeSidebar,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/native-chrome-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/types/native-sidebar'
import { useActiveSessionList } from '@/core/entities/active-sessions'
import { useConnectionStore } from '@/lib/ws/connection-store'
import type { Project } from '@/lib/types'
import { isHostResolved } from '@/lib/host-resolve'
import { useIconDataUris } from '@/lib/icon-data-uri'
import { projectAssetURL } from '@/lib/project-url'

interface NativeSidebarProps {
  activeProjectId: string | undefined
  projects: Project[]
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

const isImageUrl = (url: string | undefined): url is string => !!url && !url.startsWith('emoji:')

function projectIconUrl(project: Pick<Project, 'id' | 'avatarUrl'>): string | undefined {
  if (!project.avatarUrl || !isHostResolved({ projectId: project.id })) return undefined
  return projectAssetURL(project.id, project.avatarUrl)
}

function useProjectIconsAsData(projects: readonly Project[]) {
  const urls = projects.flatMap((p) => {
    const url = projectIconUrl(p)
    return isImageUrl(url) ? [url] : []
  })
  const icons = useIconDataUris(urls)
  return (project: Project): Project => {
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

export function useNativeSidebar({
  activeProjectId,
  projects,
  onSelectProject,
}: NativeSidebarProps) {
  const navigate = useNavigate()
  const projectId = activeProjectId ?? null
  const { hostIds, shown, shownProjects, selectHost } = useSidebarHostFilter(
    projects,
    activeProjectId,
    onSelectProject,
  )
  const homeTrees = useSelect(selectHomeTrees)
  const tree = (projectId && homeTrees[projectId]) || EMPTY_HOME_TREE
  const homeWsId = useHomeWorkspaceState(projectId).wsId
  const focusedChatId = useStore(windowPaneStore, (s) => s.panes[s.activePaneId]?.chatId ?? null)
  const working = useWorkingChatIds(tree.chats.map((c) => c.id))
  const rows = useMemo(
    () => homeRows(tree, homeWsId, working, focusedChatId),
    [tree, homeWsId, working, focusedChatId],
  )
  const { collapsed, toggle } = useFolds()
  const sessions = useActiveSessionList()
  const runningIds = useMemo(() => new Set(sessions.map((s) => s.chatId)), [sessions])
  const hostConfigs = useHostConfigStore((s) => s.hosts)
  const hostStreams = useConnectionStore((s) => s.hostStreams)
  const toProjectWithIcon = useProjectIconsAsData(projects)
  const readout = useNativeReadout()
  const hostVersion = useHostStatusVersion(hostConfigs.map((h) => h.id))

  useEffect(() => {
    const hostState = (id: string): HostDotState => {
      const status = hostStatusOf(id)
      return status === 'up' && hostStreams[id] === 'disconnected' ? 'no-live-stream' : status
    }
    setNativeSidebar({
      focusedChatId,
      activeProjectId: projectId,
      projects: shownProjects.map(toProjectWithIcon),
      hosts: hostIds.map((id) => ({
        id,
        name:
          id === LOCAL_HOST.id
            ? LOCAL_HOST.name
            : (hostConfigs.find((h) => h.id === id)?.name ?? id),
        state: hostState(id),
      })),
      rows,
      active: rows
        .filter((r) => r.kind === 'chat' && runningIds.has(r.id))
        .map((r) => ({ id: r.id })),
      collapsed: [...collapsed],
      readout: readout && {
        ...readout,
        hosts: hostConfigs.map((h) => ({ name: h.name, net: hostNetStateOf(hostState(h.id)) })),
      },
    })
  }, [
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
    toProjectWithIcon,
  ])

  useEffect(() => () => setNativeSidebar(EMPTY), [])

  const onIntent = useEffectEvent((intent: NativeChromeIntent) => {
    switch (intent.type) {
      case 'selectRow':
        if (!projectId || !homeWsId) return
        closeChatList()
        void openHomeChat(projectId, homeWsId, intent.id, navigate)
        return
      case 'newThread':
        if (!projectId || !homeWsId) {
          toast.error("Can't start a new thread yet")
          return
        }
        void handleCreateHomeThread(projectId, homeWsId, navigate)
        return
      case 'selectProject':
        onSelectProject(intent.id)
        return
      case 'selectHost':
        selectHost(intent.id)
        return
      case 'toggleFold':
        toggle(intent.id)
        return
      case 'openHostPicker':
        closeChatList()
        useUIState.getState().setIsHostPickerOpen(true)
        return
      case 'addHost':
        useUIState.getState().setIsHostPickerOpen(false)
        useUIState.getState().setIsSettingsDialogVisible(false)
        void navigate({ to: '/add-host' })
        return
      case 'openSettings':
        closeChatList()
        useUIState.getState().openSettingsDialog()
        return
    }
  })
  useEffect(() => onNativeChromeIntent(onIntent), [])

  return { shownHost: shown ?? null }
}
