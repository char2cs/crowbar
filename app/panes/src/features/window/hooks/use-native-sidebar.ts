import { useEffect, useEffectEvent, useMemo, useState } from 'react'
import { useNavigate } from '@tanstack/react-router'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { useNativeReadout } from '@/components/layout/readout/use-readout-lines'
import { hostNetStateOf } from '@/components/layout/readout/face/build-readout-lines'
import { handleCreateHomeThread, openDraftThread } from '@/components/layout/action/home-actions'
import { openHomeChat } from '@/components/layout/action/open-actions'
import { useSidebarHostFilter } from '@/components/layout/sidebar-panel/use-sidebar-host-filter'
import { performRenameProject } from '@/components/sidebar/row/row-actions'
import { hostStatusOf, subscribeHostStatusOf } from '@/features/hosts/lib/probe/host-status'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { type HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import { type Host } from '@/features/hosts/types/host'
import { runRowIntent } from '@/features/window/row-commands/row-intents'
import { useSpaceList } from '@/features/window/space-rows/use-space-list'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import {
  onNativeChromeIntent,
  setNativeSidebar,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import type { HostedSpace } from '@/core/entities/hosted-space'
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
  drop: NativeSidebar['drop']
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

type SpaceList = ReturnType<typeof useSpaceList>
type RowContext = Parameters<typeof runRowIntent>[0]

interface Listening {
  projectId: string | null
  hostId: string
  list: SpaceList
  toggle: (id: string) => void
  selectHost: (id: string) => void
  onSelectProject: (projectId: string) => void
}

function rowContext(spaceId: string, { hostId, list }: Listening, navigate: Navigate): RowContext {
  return {
    ...list,
    space: { id: spaceId, hostId },
    openDraft: (target) => void openDraftThread(target, navigate),
    closeList: closeChatList,
  }
}

function useSidebarIntents(listening: Listening): void {
  const navigate = useNavigate()
  const onIntent = useEffectEvent((intent: NativeChromeIntent) => {
    const { projectId, list, toggle, selectHost, onSelectProject } = listening
    switch (intent.type) {
      case 'rowAction':
      case 'moveRow':
        list.setDragged(null)
        if (!projectId) return
        return runRowIntent(rowContext(projectId, listening, navigate), intent)
      case 'dragRow':
        return list.setDragged(intent.rowId)
      case 'selectRow':
        return selectHomeRow(projectId, intent.id, navigate)
      case 'newThread':
        return newHomeThread(projectId, navigate)
      case 'selectProject':
        return onSelectProject(intent.id)
      case 'renameProject':
        return void performRenameProject(intent.id, intent.name)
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
}

export function useNativeSidebar({
  activeProjectId,
  projects,
  onSelectProject,
}: NativeSidebarProps) {
  const projectId = activeProjectId ?? null
  const hostId = projects.find((p) => p.id === projectId)?.hostId ?? LOCAL_HOST_ID
  const filter = useSidebarHostFilter(projects, activeProjectId, onSelectProject)
  const list = useSpaceList(projectId, hostId, projects)
  const { collapsed, toggle } = useFolds()
  const runningIds = useMemo(() => new Set(list.running.keys()), [list.running])
  const { hostVersion, ...host } = useHostInputs()
  const { hostIds, shown, shownProjects, selectHost } = filter
  const input = { ...list.snapshot, projectId, shownProjects, hostIds, runningIds, collapsed }
  usePushSnapshot({ ...input, ...host }, shown, hostVersion)

  useEffect(() => () => setNativeSidebar(EMPTY), [])

  useSidebarIntents({ projectId, hostId, list, toggle, selectHost, onSelectProject })

  return { shownHost: shown ?? null }
}
