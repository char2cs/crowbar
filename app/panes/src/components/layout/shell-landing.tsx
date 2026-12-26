import { Navigate, useNavigate } from '@tanstack/react-router'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { selectSpaces, selectSpacesSynced, useSelect } from '@/core/entities/selection/select'
import { useStore } from 'zustand'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isChatRecalled } from '@/features/hosts/lib/placement/host-resolve-cached'
import { HostProjectsPending } from '@/features/hosts/components/host-projects-pending'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'
import { FirstSpace } from './first-space'
import type { SelectState } from '@/core/entities/selection/select-state'

const ADD_HOST_ROUTE = '/add-host'
const SPACE_ROUTE = '/ide/$spaceId'

type Landing =
  { to: typeof ADD_HOST_ROUTE } | { to: typeof SPACE_ROUTE; params: { spaceId: string } }

export function landingFor(
  { spaces }: Pick<SelectState, 'spaces'>,
  activeId: string,
): Landing | null {
  const project = spaces.find((p) => p.id === activeId) ?? spaces[0]
  if (project) return { to: SPACE_ROUTE, params: { spaceId: project.id } }
  if (hasLocalDaemon()) return null
  return useHostConfigStore.getState().hosts.length === 0 ? { to: ADD_HOST_ROUTE } : null
}

export function ShellLanding() {
  const projects = useSelect(selectSpaces)
  const activeId = useProjectStore((s) => s.activeProjectId)
  const synced = useSelect(selectSpacesSynced)
  const chatShown = useStore(windowPaneStore, (s) =>
    Object.values(s.panes).some((p) => p.type === 'group' && p.chatId && isChatRecalled(p.chatId)),
  )
  const navigate = useNavigate()
  const landing = landingFor({ spaces: projects }, activeId)
  if (landing) return <Navigate {...landing} replace />
  if (chatShown) return null
  const hasNoHost = useHostConfigStore.getState().hosts.length === 0
  const awaitsFirstSpace = hasLocalDaemon() && synced && hasNoHost
  if (awaitsFirstSpace) return <FirstSpace />
  return (
    <HostProjectsPending
      onProject={(projectId) =>
        void navigate({ to: SPACE_ROUTE, params: { spaceId: projectId }, replace: true })
      }
      onAddHost={() => void navigate({ to: ADD_HOST_ROUTE })}
    />
  )
}
