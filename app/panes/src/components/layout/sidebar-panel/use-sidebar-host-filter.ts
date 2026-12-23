import { useCallback, useMemo, useState } from 'react'
import {
  landingProject,
  projectsOnHost,
  shownHostOf,
  sidebarHostIds,
} from '@/features/hosts/lib/placement/host-filter'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import type { HostedSpace } from '@/core/entities/wire/hosted-space'

export function useSidebarHostFilter(
  projects: HostedSpace[],
  activeProjectId: string | undefined,
  onSelectProject: (id: string) => void,
) {
  const [filter, setFilter] = useState('')
  const paired = useHostConfigStore((s) => s.hosts)
  const hostIds = useMemo(() => sidebarHostIds(paired), [paired])
  const shown = shownHostOf(filter, hostIds, projects, activeProjectId)
  const shownProjects = useMemo(() => projectsOnHost(projects, shown), [projects, shown])

  const selectHost = useCallback(
    (hostId: string) => {
      setFilter(hostId)
      if (projects.find((p) => p.id === activeProjectId)?.hostId === hostId) return
      const landing = landingProject(projects, hostId)
      if (landing) onSelectProject(landing.id)
    },
    [projects, activeProjectId, onSelectProject],
  )

  return { hostIds, shown, shownProjects, selectHost }
}
