import { apiUrl } from '@/lib/api/fetch'
import { qualify } from '@/lib/host/host-path'
import { hostIdForProject } from '@/lib/host/host-resolve'

export function projectBase(projectId: string): string {
  return qualify(hostIdForProject(projectId), `/v1/spaces/${encodeURIComponent(projectId)}`)
}

export function projectAssetURL(projectId: string, path: string): string {
  return apiUrl(qualify(hostIdForProject(projectId), path))
}
