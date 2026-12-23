import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { type Host } from '@/features/hosts/types/host'
import type { HostedSpace } from '@/core/entities/wire/hosted-space'

export function sidebarHostIds(paired: readonly Host[]): string[] {
  return [...(hasLocalDaemon() ? [LOCAL_HOST.id] : []), ...paired.map((h) => h.id)]
}

export function shownHostOf(
  filter: string,
  hostIds: readonly string[],
  projects: readonly HostedSpace[],
  activeProjectId: string | undefined,
): string | undefined {
  if (hostIds.length < 2) return undefined
  const active = projects.find((p) => p.id === activeProjectId)?.hostId
  const activeHost = active !== undefined && hostIds.includes(active) ? active : undefined
  if (!hostIds.includes(filter)) return activeHost ?? hostIds[0]
  const followsActive = activeHost !== undefined && projects.some((p) => p.hostId === filter)
  return followsActive ? activeHost : filter
}

export function projectsOnHost(projects: HostedSpace[], shown: string | undefined): HostedSpace[] {
  return shown === undefined ? projects : projects.filter((p) => p.hostId === shown)
}

export function landingProject(
  projects: readonly HostedSpace[],
  hostId: string,
): HostedSpace | undefined {
  return projects.find((p) => p.hostId === hostId)
}
