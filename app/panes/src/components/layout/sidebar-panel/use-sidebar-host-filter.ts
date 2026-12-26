import { useCallback, useMemo } from 'react'
import {
  landingProject,
  projectsOnHost,
  shownHostOf,
  sidebarHostIds,
} from '@/features/hosts/lib/placement/host-filter'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { useSidebarUiStore } from '@/features/window/stores/sidebar-ui-store'
import type { HostedSpace } from '@/core/entities/hosted-space'

export function useSidebarHostFilter(
  projects: HostedSpace[],
  activeProjectId: string | undefined,
  onSelectProject: (id: string) => void,
) {
  const filter = useSidebarUiStore((s) => s.hostFilter)
  const paired = useHostConfigStore((s) => s.hosts)
  const hostIds = useMemo(() => sidebarHostIds(paired), [paired])
  const shown = shownHostOf(filter, hostIds, projects, activeProjectId)
  const shownProjects = useMemo(() => projectsOnHost(projects, shown), [projects, shown])

  const selectHost = useCallback(
    (hostId: string) => {
      useSidebarUiStore.getState().setHostFilter(hostId)
      if (projects.find((p) => p.id === activeProjectId)?.hostId === hostId) return
      const lastId = useSidebarUiStore.getState().lastProjectByHost[hostId]
      const last = projects.find((p) => p.id === lastId && p.hostId === hostId)
      const landing = last ?? landingProject(projects, hostId)
      if (landing) onSelectProject(landing.id)
    },
    [projects, activeProjectId, onSelectProject],
  )

  return { hostIds, shown, shownProjects, selectHost }
}
