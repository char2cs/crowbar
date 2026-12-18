import type { HostUnavailable } from '@/lib/host/availability/host-unavailable'

export class HostNotResolvedError extends Error {
  constructor(
    readonly entity: 'project' | 'workspace' | 'chat',
    readonly id: string,
    readonly reason: string,
    readonly projectId?: string,
    readonly unavailable: HostUnavailable | null = null,
  ) {
    const owner = projectId === undefined ? '' : ` (project ${projectId})`
    super(`no host resolved for ${entity} ${id}${owner}: ${reason}`)
    this.name = 'HostNotResolvedError'
  }
}
