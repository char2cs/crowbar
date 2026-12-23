import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import type { HostedSpace } from '@/core/entities/hosted-space'
import {
  markProjectsSynced,
  resetEntities,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

export function greetRemoteHost(hostId = 'host-1'): void {
  getOrCreateHostRuntime(hostId).getState().setStatus('up')
}

export function resetHostWorld(): void {
  useHostConfigStore.setState({ hosts: [], remoteEverPaired: false })
  resetEntities()
}

export function pairRemoteHost(hostId = 'host-1', name = hostId): void {
  useHostConfigStore.getState().addHost({
    id: hostId,
    name,
    endpoint: `${hostId}.example:3737`,
    pairedFingerprint: 'SHA256:aaaa',
    clientId: `client-${hostId}`,
  })
}

export function projectOn(id: string, hostId: string): HostedSpace {
  return { id, name: id, root: `/work/${id}`, order: 0, hostId }
}

export function loadProjects(...projects: HostedSpace[]): void {
  seedProjects(projects)
  markProjectsSynced()
  for (const hostId of new Set(projects.map((p) => p.hostId))) markProjectsSynced(hostId)
}
