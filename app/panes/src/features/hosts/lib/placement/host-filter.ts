import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { type Host } from '@/features/hosts/types/host'
import type { Project } from '@/lib/project/project'

export function sidebarHostIds(paired: readonly Host[]): string[] {
  return [...(hasLocalDaemon() ? [LOCAL_HOST.id] : []), ...paired.map((h) => h.id)]
}

export function shownHostOf(
  filter: string,
  hostIds: readonly string[],
  projects: readonly Project[],
  activeProjectId: string | undefined,
): string | undefined {
  if (hostIds.length < 2) return undefined
  const active = projects.find((p) => p.id === activeProjectId)?.hostId
  const activeHost = active !== undefined && hostIds.includes(active) ? active : undefined
  if (!hostIds.includes(filter)) return activeHost ?? hostIds[0]
  const followsActive = activeHost !== undefined && projects.some((p) => p.hostId === filter)
  return followsActive ? activeHost : filter
}

export function projectsOnHost(projects: Project[], shown: string | undefined): Project[] {
  return shown === undefined ? projects : projects.filter((p) => p.hostId === shown)
}

export function landingProject(projects: readonly Project[], hostId: string): Project | undefined {
  const time = (p: Project) => new Date(p.lastActivity).getTime() || 0
  return projects
    .filter((p) => p.hostId === hostId)
    .reduce<Project | undefined>((best, p) => (best && time(best) >= time(p) ? best : p), undefined)
}
