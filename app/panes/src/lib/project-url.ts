import { apiUrl } from '@/lib/api/fetch'
import { qualify } from '@/lib/host-path'
import { hostIdForProject } from '@/lib/host-resolve'

export function projectBase(projectId: string): string {
  return qualify(hostIdForProject(projectId), `/v1/spaces/${encodeURIComponent(projectId)}`)
}

export function homeBase(projectId: string): string {
  return qualify(hostIdForProject(projectId), `/v0/projects/${encodeURIComponent(projectId)}/home`)
}

export function repoBase(projectId: string, repoId: string): string {
  const path = `/v0/projects/${encodeURIComponent(projectId)}/repos/${encodeURIComponent(repoId)}`
  return qualify(hostIdForProject(projectId), path)
}

export function projectAssetURL(projectId: string, path: string): string {
  return apiUrl(qualify(hostIdForProject(projectId), path))
}
