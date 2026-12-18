import { useHostResolved } from '@/lib/host/host-resolve'
import { projectAssetURL, projectBase } from '@/lib/project/project-url'
import { IconPopover } from './edit/icon-popover'
import { ProjectIconMark } from './project-icon-mark'
import type { ProjectIconSize } from './project-icon-size'
import type { ProjectIconSource } from './project-icon-source'

interface EditableProjectIconProps {
  project: ProjectIconSource & { id: string }
  size: ProjectIconSize
}

export function EditableProjectIcon({ project, size }: EditableProjectIconProps) {
  const hostResolved = useHostResolved({ projectId: project.id })
  if (!hostResolved) return <ProjectIconMark project={project} size={size} />
  return (
    <IconPopover
      base={projectBase(project.id)}
      name={project.name}
      emoji={project.avatarEmoji}
      iconUrl={project.avatarUrl ? projectAssetURL(project.id, project.avatarUrl) : undefined}
      fallback={<ProjectIconMark project={project} size={size} />}
      fallbackLarge={<ProjectIconMark project={project} size="xl" />}
      trigger={(version) => <ProjectIconMark project={project} size={size} version={version} />}
    />
  )
}
