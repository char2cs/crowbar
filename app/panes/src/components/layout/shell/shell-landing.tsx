import { Navigate, useNavigate } from '@tanstack/react-router'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { selectSpaces, useSelect } from '@/core/entities/selection/select'
import { useStore } from 'zustand'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isChatRecalled } from '@/features/hosts/lib/placement/host-resolve-cached'
import { HostProjectsPending } from '@/features/hosts/components/host-projects-pending'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import type { HostedSpace } from '@/core/entities/wire/space'

const ADD_HOST_ROUTE = '/add-host'
const PROJECT_HOME_ROUTE = '/ide/$projectId/home'

type Landing =
  { to: typeof ADD_HOST_ROUTE } | { to: typeof PROJECT_HOME_ROUTE; params: { projectId: string } }

export function landingFor(projects: HostedSpace[], activeId: string): Landing | null {
  const project = projects.find((p) => p.id === activeId) ?? projects[0]
  if (project) return { to: PROJECT_HOME_ROUTE, params: { projectId: project.id } }
  return useHostConfigStore.getState().hosts.length === 0 ? { to: ADD_HOST_ROUTE } : null
}

export function ShellLanding() {
  const projects = useSelect(selectSpaces)
  const activeId = useProjectStore((s) => s.activeProjectId)
  const chatShown = useStore(windowPaneStore, (s) =>
    Object.values(s.panes).some((p) => p.type === 'group' && p.chatId && isChatRecalled(p.chatId)),
  )
  const navigate = useNavigate()
  const landing = landingFor(projects, activeId)
  if (landing) return <Navigate {...landing} replace />
  if (chatShown) return null
  return (
    <HostProjectsPending
      onProject={(projectId) =>
        void navigate({ to: PROJECT_HOME_ROUTE, params: { projectId }, replace: true })
      }
      onAddHost={() => void navigate({ to: ADD_HOST_ROUTE })}
    />
  )
}
