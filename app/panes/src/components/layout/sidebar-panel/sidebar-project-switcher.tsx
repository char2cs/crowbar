import { memo, useState, type ReactNode } from 'react'
import { Button } from '@/components/ui/button/button'
import { InlineRenameInput } from '@/components/sidebar/row/inline-rename-input'
import { performRenameProject } from '@/components/sidebar/row/row-actions'
import { useRowMetrics, scaledByUiFont } from '@/components/sidebar/row/row-metrics'
import { cn } from '@/lib/styling/class-names'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { EditableProjectIcon } from '../project-icon/editable-project-icon'
import { ProjectIconMark } from '../project-icon/project-icon-mark'

const TITLE_LEADING_PX = 6

const TILE = 'flex size-7 shrink-0 items-center justify-center rounded-[8px]'

const PROJECT_NAME_TEXT =
  'font-heading text-[length:calc(19px*var(--app-ui-scale))] leading-[calc(24px*var(--app-ui-scale))] font-normal tracking-tight'

interface SidebarProjectSwitcherProps {
  projects: HostedSpace[]
  activeProjectId?: string
  onSelectProject: (id: string) => void
}

function useHeaderScale() {
  const metrics = useRowMetrics()
  if (!metrics) return null
  const tile = { width: metrics.projectTile, height: metrics.projectTile }
  const titleLineHeight = scaledByUiFont(metrics.projectTitleSize + TITLE_LEADING_PX)
  return {
    tile,
    bar: { height: metrics.projectHeight },
    name: { fontSize: scaledByUiFont(metrics.projectTitleSize), lineHeight: titleLineHeight },
  }
}

function ProjectMark({
  label,
  onSelect,
  children,
}: {
  label: string
  onSelect: () => void
  children: ReactNode
}) {
  const scale = useHeaderScale()
  return (
    <Button
      style={scale?.tile}
      onClick={onSelect}
      variant="ghost"
      size="icon-sm"
      data-testid="space-mark"
      className={cn(TILE, 'group/mark p-0 hover:bg-sidebar-element-hover')}
      tooltip={label}
      tooltipSide="bottom"
      aria-label={label}
    >
      {children}
    </Button>
  )
}

function MarkIcon({ project }: { project: HostedSpace }) {
  return (
    <span className="flex opacity-80 group-hover/mark:opacity-100">
      <ProjectIconMark project={project} size="lg" />
    </span>
  )
}

function ActiveProject({ project }: { project: HostedSpace }) {
  const [renaming, setRenaming] = useState(false)
  const scale = useHeaderScale()
  const confirmRename = (name: string) => {
    setRenaming(false)
    if (name !== project.name) void performRenameProject(project.id, name)
  }
  return (
    <>
      <span className={cn(TILE, '-ml-1')} style={scale?.tile}>
        <EditableProjectIcon project={project} size={scale ? 'xl' : 'lg'} />
      </span>
      <div className="flex min-w-0 flex-1 flex-col">
        {renaming ? (
          <InlineRenameInput
            defaultValue={project.name}
            className={PROJECT_NAME_TEXT}
            onConfirm={confirmRename}
            onCancel={() => setRenaming(false)}
          />
        ) : (
          <span
            data-testid="active-project-name"
            style={scale?.name}
            className={cn('min-w-0 truncate', PROJECT_NAME_TEXT)}
            onDoubleClick={() => setRenaming(true)}
          >
            {project.name}
          </span>
        )}
      </div>
    </>
  )
}

function OtherProjectMark({
  project,
  onSelect,
}: {
  project: HostedSpace
  onSelect: (id: string) => void
}) {
  return (
    <ProjectMark label={project.name} onSelect={() => onSelect(project.id)}>
      <MarkIcon project={project} />
    </ProjectMark>
  )
}

export const SidebarProjectSwitcher = memo(function SidebarProjectSwitcher({
  projects,
  activeProjectId,
  onSelectProject,
}: SidebarProjectSwitcherProps) {
  const scale = useHeaderScale()
  if (projects.length === 0) return null

  const active = projects.find((p) => p.id === activeProjectId)
  const others = projects.filter((p) => p.id !== activeProjectId)

  return (
    <div
      data-testid="sidebar-project-switcher"
      style={scale?.bar}
      className={cn(
        'group/switcher flex shrink-0 items-center gap-2 overflow-hidden px-3',
        !scale && 'h-11',
      )}
    >
      <div className="flex min-w-0 flex-1 items-center gap-1">
        {active && <ActiveProject project={active} />}
      </div>
      {others.map((project) => (
        <OtherProjectMark key={project.id} project={project} onSelect={onSelectProject} />
      ))}
    </div>
  )
})
