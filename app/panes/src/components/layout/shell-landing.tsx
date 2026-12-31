import { Navigate, useNavigate } from '@tanstack/react-router'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { selectSpaces, selectSpacesSynced, useSelect } from '@/core/entities/selection/select'
import { useStore } from 'zustand'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isChatRecalled } from '@/features/hosts/lib/placement/host-resolve-cached'
import { HostProjectsPending } from '@/features/hosts/components/host-projects-pending'
import { FirstSpace } from './first-space'
import type { SelectState } from '@/core/entities/selection/select-state'

const SPACE_ROUTE = '/ide/$spaceId'

type Landing = { to: typeof SPACE_ROUTE; params: { spaceId: string } }

export function landingFor(
  { spaces }: Pick<SelectState, 'spaces'>,
  activeId: string,
): Landing | null {
  const project = spaces.find((p) => p.id === activeId) ?? spaces[0]
  return project ? { to: SPACE_ROUTE, params: { spaceId: project.id } } : null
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
  if (synced) return <FirstSpace />
  return (
    <HostProjectsPending
      onProject={(projectId) =>
        void navigate({ to: SPACE_ROUTE, params: { spaceId: projectId }, replace: true })
      }
    />
  )
}
