import { isHostResolved } from '@/lib/host/host-resolve'
import { projectAssetURL } from '@/lib/project/project-url'
import type { HostedSpace } from '@/core/entities/wire/hosted-space'

export const isImageUrl = (url: string | undefined): url is string =>
  !!url && !url.startsWith('emoji:')

export function projectIconUrl(project: Pick<HostedSpace, 'id' | 'avatarUrl'>): string | undefined {
  if (!project.avatarUrl || !isHostResolved({ projectId: project.id })) return undefined
  return projectAssetURL(project.id, project.avatarUrl)
}
