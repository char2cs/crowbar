import { isHostResolved } from '@/lib/host/host-resolve'
import { projectAssetURL } from '@/lib/project/project-url'
import type { Project } from '@/lib/project/project'

export const isImageUrl = (url: string | undefined): url is string =>
  !!url && !url.startsWith('emoji:')

export function projectIconUrl(project: Pick<Project, 'id' | 'avatarUrl'>): string | undefined {
  if (!project.avatarUrl || !isHostResolved({ projectId: project.id })) return undefined
  return projectAssetURL(project.id, project.avatarUrl)
}
